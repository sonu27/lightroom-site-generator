package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"lightroom-site/internal/config"
)

const (
	baseURL = "https://lr.adobe.io/v2"
)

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

// Get performs a GET request to the given URL with the required headers
func (c *Client) Get(url string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	// Add required headers
	req.Header.Set("X-API-Key", c.config.APIKey)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.config.BearerToken))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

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

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return false, fmt.Errorf("creating download request: %w", err)
	}

	// Add required headers
	req.Header.Set("X-API-Key", c.config.APIKey)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.config.BearerToken))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("executing download request: %w", err)
	}
	defer resp.Body.Close()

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
