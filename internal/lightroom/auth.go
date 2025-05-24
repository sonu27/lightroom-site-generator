package lightroom

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"lightroom-site/internal/config"
)

// TokenResponse represents the OAuth2 token response from Adobe
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"` // In milliseconds
	TokenType    string `json:"token_type"`
}

// TokenInfo stores token information to be persisted
type TokenInfo struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
}

// LoadTokenInfo loads token information from a JSON file
func LoadTokenInfo(tokenPath string) (TokenInfo, error) {
	var tokenInfo TokenInfo

	// Check if file exists
	if _, err := os.Stat(tokenPath); os.IsNotExist(err) {
		return tokenInfo, fmt.Errorf("token file not found")
	}

	// Read file
	data, err := os.ReadFile(tokenPath)
	if err != nil {
		return tokenInfo, fmt.Errorf("reading token file: %w", err)
	}

	// Unmarshal JSON
	if err := json.Unmarshal(data, &tokenInfo); err != nil {
		return tokenInfo, fmt.Errorf("parsing token file: %w", err)
	}

	return tokenInfo, nil
}

// SaveTokenInfo saves the current token information to a JSON file
func SaveTokenInfo(cfg Config, tokenPath string) error {
	// Create directory if it doesn't exist
	dir := filepath.Dir(tokenPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("creating token directory: %w", err)
	}

	// Prepare token info
	tokenInfo := TokenInfo{
		AccessToken:  cfg.BearerToken,
		RefreshToken: cfg.RefreshToken,
		ExpiresAt:    cfg.TokenExpiry,
	}

	// Marshal to JSON
	data, err := json.MarshalIndent(tokenInfo, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling token info: %w", err)
	}

	// Write to file
	if err := os.WriteFile(tokenPath, data, 0600); err != nil {
		return fmt.Errorf("writing token file: %w", err)
	}

	return nil
}

// UpdateConfigWithToken updates the config with token information
func UpdateConfigWithToken(tokenInfo TokenInfo, cfg *config.Config) {
	cfg.BearerToken = tokenInfo.AccessToken
	cfg.RefreshToken = tokenInfo.RefreshToken
	cfg.TokenExpiry = tokenInfo.ExpiresAt
}

// UpdateClientWithRefreshedToken updates the client's config after a token refresh and saves the new token
func (c *Client) UpdateClientWithRefreshedToken(tokenResp TokenResponse) {
	// Update config with new token information
	c.config.BearerToken = tokenResp.AccessToken
	if tokenResp.RefreshToken != "" {
		c.config.RefreshToken = tokenResp.RefreshToken
	}
	c.config.TokenExpiry = time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Millisecond)

	// Save the updated token info
	c.SaveTokenAfterRefresh()
}

// SaveTokenAfterRefresh saves the token info after a refresh
func (c *Client) SaveTokenAfterRefresh() {
	tokenPath := filepath.Join(".token.json")

	// Only save if we have a refresh token (meaning we're using OAuth)
	if c.config.RefreshToken != "" {
		if err := SaveTokenInfo(c.config, tokenPath); err != nil {
			log.Printf("Warning: failed to save token info: %v", err)
		} else {
			log.Println("Token information saved successfully")
		}
	}
}

// GenerateRandomState generates a random state string for CSRF protection
func GenerateRandomState() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// GetAuthorizationURL generates the URL for the OAuth2 authorization flow
func (c *Client) GetAuthorizationURL(redirectURI, state string) string {
	params := url.Values{}
	params.Set("client_id", c.config.ClientID)
	params.Set("redirect_uri", redirectURI)
	params.Set("response_type", "code")
	params.Set("scope", defaultScope)
	params.Set("state", state)

	return fmt.Sprintf("%s?%s", authEndpoint, params.Encode())
}

// ExchangeCodeForToken exchanges an authorization code for access and refresh tokens
func (c *Client) ExchangeCodeForToken(code, redirectURI string) error {
	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("code", code)
	data.Set("client_id", c.config.ClientID)
	data.Set("client_secret", c.config.ClientSecret)
	data.Set("redirect_uri", redirectURI)

	req, err := http.NewRequest(http.MethodPost, tokenEndpoint, strings.NewReader(data.Encode()))
	if err != nil {
		return fmt.Errorf("creating token exchange request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.hc.Do(req)
	if err != nil {
		return fmt.Errorf("executing token exchange request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("token exchange failed with status code: %d, body: %s", resp.StatusCode, body)
	}

	var tokenResp TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return fmt.Errorf("parsing token response: %w", err)
	}

	c.UpdateClientWithRefreshedToken(tokenResp)

	log.Printf("Successfully obtained new access and refresh tokens. Valid until: %s", c.config.TokenExpiry.Format(time.RFC3339))

	return nil
}

// RefreshToken gets a new access token using the refresh token
func (c *Client) RefreshToken() error {
	if c.config.RefreshToken == "" || c.config.ClientID == "" || c.config.ClientSecret == "" {
		return fmt.Errorf("missing OAuth credentials (refresh_token, client_id, or client_secret)")
	}

	// Prepare the request body
	data := url.Values{}
	data.Set("grant_type", "refresh_token")
	data.Set("refresh_token", c.config.RefreshToken)
	data.Set("client_id", c.config.ClientID)
	data.Set("client_secret", c.config.ClientSecret)
	data.Set("scope", defaultScope)

	// Create request
	req, err := http.NewRequest(http.MethodPost, tokenEndpoint, strings.NewReader(data.Encode()))
	if err != nil {
		return fmt.Errorf("creating token refresh request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// Execute request
	resp, err := c.hc.Do(req)
	if err != nil {
		return fmt.Errorf("executing token refresh request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		errorMsg := fmt.Sprintf("token refresh failed with status code: %d, body: %s", resp.StatusCode, body)

		// Check if it's an access_denied error, which indicates the refresh token is invalid
		if resp.StatusCode == http.StatusBadRequest && strings.Contains(string(body), "access_denied") {
			errorMsg += "\n\nYour refresh token appears to be invalid or expired. Please re-authenticate using the OAuth login flow."
		}

		return fmt.Errorf(errorMsg)
	}

	// Parse response
	var tokenResp TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return fmt.Errorf("parsing token response: %w", err)
	}

	// Update client with the new token info
	c.UpdateClientWithRefreshedToken(tokenResp)

	// Log token refresh success
	log.Printf("Successfully refreshed access token. Valid until: %s", c.config.TokenExpiry.Format(time.RFC3339))

	return nil
}
