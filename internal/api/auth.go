package api

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"lightroom-site/internal/config"
)

// TokenInfo stores token information to be persisted
type TokenInfo struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
}

// SaveTokenInfo saves the current token information to a JSON file
func SaveTokenInfo(cfg config.Config, tokenPath string) error {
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

// UpdateConfigWithToken updates the config with token information
func UpdateConfigWithToken(tokenInfo TokenInfo, cfg *config.Config) {
	cfg.BearerToken = tokenInfo.AccessToken
	cfg.RefreshToken = tokenInfo.RefreshToken
	cfg.TokenExpiry = tokenInfo.ExpiresAt
}

// SaveTokenAfterRefresh saves the token info after a refresh
func (c *Client) SaveTokenAfterRefresh() {
	tokenPath := filepath.Join(c.config.OutputDir, ".token.json")

	// Only save if we have a refresh token (meaning we're using OAuth)
	if c.config.RefreshToken != "" {
		if err := SaveTokenInfo(c.config, tokenPath); err != nil {
			log.Printf("Warning: failed to save token info: %v", err)
		} else {
			log.Println("Token information saved successfully")
		}
	}
}

// UpdateClientWithRefreshedToken updates the client's config after a token refresh and saves the new token
func (c *Client) UpdateClientWithRefreshedToken(tokenResp TokenResponse) {
	// Update config with new token information
	c.config.BearerToken = tokenResp.AccessToken
	if tokenResp.RefreshToken != "" {
		c.config.RefreshToken = tokenResp.RefreshToken
	}
	c.config.TokenExpiry = time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second)

	// Save the updated token info
	c.SaveTokenAfterRefresh()
}
