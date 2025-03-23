package api

import (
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

const (
	baseURL              = "https://lr.adobe.io/v2"
	tokenEndpoint        = "https://ims-na1.adobelogin.com/ims/token"
	authEndpoint         = "https://ims-na1.adobelogin.com/ims/authorize"
	defaultScope         = "openid,lr_partner_apis,AdobeID,offline_access"
	tokenExpiryThreshold = 5 * time.Minute // Refresh token if it expires within 5 minutes
)

// TokenResponse represents the OAuth2 token response from Adobe
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"` // In seconds
	TokenType    string `json:"token_type"`
}

// Client handles API requests to Lightroom
type Client struct {
	config     config.Config
	httpClient *http.Client
}

// NewClient creates a new Lightroom API client
func NewClient(cfg config.Config) *Client {
	return &Client{
		config:     cfg,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// ensureValidToken checks if the current token is about to expire and refreshes it if needed
func (c *Client) ensureValidToken() error {
	// If token is not expired and not about to expire, no action needed
	if time.Now().Add(tokenExpiryThreshold).Before(c.config.TokenExpiry) {
		return nil
	}

	// Token is expired or about to expire, so refresh it
	return c.refreshToken()
}

// refreshToken gets a new access token using the refresh token
func (c *Client) refreshToken() error {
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
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("executing token refresh request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("token refresh failed with status code: %d, body: %s", resp.StatusCode, body)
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

// Get performs a GET request to the given URL with the required headers
func (c *Client) Get(url string) ([]byte, error) {
	return c.GetWithRetry(url, true)
}

// GetWithRetry performs a GET request with optional token refresh and retry
func (c *Client) GetWithRetry(url string, allowRetry bool) ([]byte, error) {
	// Check if token needs to be refreshed
	if err := c.ensureValidToken(); err != nil {
		// Continue with current token if refresh fails
		// We'll try again on 401 response
		fmt.Printf("Warning: token refresh check failed: %v\n", err)
	}

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	// Add required headers
	req.Header.Set("X-API-Key", c.config.ClientID)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.config.BearerToken))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	// If we get a 401 Unauthorized and retries are allowed,
	// try to refresh the token and retry the request once
	if resp.StatusCode == http.StatusUnauthorized && allowRetry {
		fmt.Println("Received 401 Unauthorized response, attempting token refresh")

		if err := c.refreshToken(); err != nil {
			return nil, fmt.Errorf("token refresh after 401 failed: %w", err)
		}

		// Retry the request with the new token (without allowing further retries)
		return c.GetWithRetry(url, false)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}

	// Remove the first line (while (1) {}) that breaks JSON parsing
	bodyStr := string(body)
	lines := strings.SplitN(bodyStr, "\n", 2)
	if len(lines) < 2 {
		return body, nil
	}

	return []byte(lines[1]), nil
}

// GetCatalogID retrieves the catalog ID from the Lightroom API
func (c *Client) GetCatalogID() (string, error) {
	if c.config.CatalogID != "" {
		return c.config.CatalogID, nil
	}

	// Get catalog ID
	catalogURL := fmt.Sprintf("%s/catalog", baseURL)
	catalogResp, err := c.Get(catalogURL)
	if err != nil {
		return "", fmt.Errorf("getting catalog: %w", err)
	}

	var catalog Catalog
	if err := json.Unmarshal(catalogResp, &catalog); err != nil {
		return "", fmt.Errorf("parsing catalog response: %w", err)
	}

	return catalog.ID, nil
}

// GetAlbums retrieves all albums from the Lightroom API
func (c *Client) GetAlbums(catalogID string) (AlbumsResponse, error) {
	albumsURL := fmt.Sprintf("%s/catalogs/%s/albums?limit=100", baseURL, catalogID)
	albumsResp, err := c.Get(albumsURL)
	if err != nil {
		return AlbumsResponse{}, fmt.Errorf("getting albums: %w", err)
	}

	var albumsResponse AlbumsResponse
	if err := json.Unmarshal(albumsResp, &albumsResponse); err != nil {
		return AlbumsResponse{}, fmt.Errorf("parsing albums response: %w", err)
	}

	return albumsResponse, nil
}

// GetAssets retrieves all assets for an album from the Lightroom API
func (c *Client) GetAssets(catalogID, albumID string) (AssetsResponse, error) {
	assetsURL := fmt.Sprintf("%s/catalogs/%s/albums/%s/assets?embed=asset", baseURL, catalogID, albumID)
	assetsResp, err := c.Get(assetsURL)
	if err != nil {
		return AssetsResponse{}, fmt.Errorf("getting assets for album %s: %w", albumID, err)
	}

	var assetsResponse AssetsResponse
	if err := json.Unmarshal(assetsResp, &assetsResponse); err != nil {
		return AssetsResponse{}, fmt.Errorf("parsing assets response for album %s: %w", albumID, err)
	}

	return assetsResponse, nil
}

// DownloadImage downloads an image from the given URL and saves it to the specified path
// Returns true if a new download was performed, false if skipped (file already exists)
func (c *Client) DownloadImage(url, destPath string) (bool, error) {
	// Check if file already exists and we're not forcing redownload
	if !c.config.ForceRedownload {
		if _, err := os.Stat(destPath); err == nil {
			// File exists, skip download
			return false, nil
		}
	}

	// Ensure valid token before download
	if err := c.ensureValidToken(); err != nil {
		fmt.Printf("Warning: token refresh check failed before image download: %v\n", err)
	}

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return false, fmt.Errorf("creating download request: %w", err)
	}

	// Add required headers
	req.Header.Set("X-API-Key", c.config.ClientID)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.config.BearerToken))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("executing download request: %w", err)
	}
	defer resp.Body.Close()

	// If we get a 401 Unauthorized, try to refresh the token and retry
	if resp.StatusCode == http.StatusUnauthorized {
		fmt.Println("Received 401 Unauthorized response during image download, attempting token refresh")

		if err := c.refreshToken(); err != nil {
			return false, fmt.Errorf("token refresh for download failed: %w", err)
		}

		// Create a new request with the fresh token
		req, err = http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			return false, fmt.Errorf("creating retry download request: %w", err)
		}

		req.Header.Set("X-API-Key", c.config.ClientID)
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.config.BearerToken))

		resp, err = c.httpClient.Do(req)
		if err != nil {
			return false, fmt.Errorf("executing retry download request: %w", err)
		}
		defer resp.Body.Close()
	}

	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("image download failed with status code: %d", resp.StatusCode)
	}

	// Create the directory if it doesn't exist
	dir := filepath.Dir(destPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return false, fmt.Errorf("creating directory: %w", err)
	}

	// Create the file
	out, err := os.Create(destPath)
	if err != nil {
		return false, fmt.Errorf("creating file: %w", err)
	}
	defer out.Close()

	// Write the image data to the file
	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return false, fmt.Errorf("writing image data: %w", err)
	}

	return true, nil
}
