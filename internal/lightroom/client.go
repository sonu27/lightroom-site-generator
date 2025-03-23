package lightroom

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
	"golang.org/x/time/rate"
)

const (
	baseURL              = "https://lr.adobe.io/v2"
	tokenEndpoint        = "https://ims-na1.adobelogin.com/ims/token"
	authEndpoint         = "https://ims-na1.adobelogin.com/ims/authorize"
	defaultScope         = "openid,lr_partner_apis,AdobeID,offline_access"
	tokenExpiryThreshold = 5 * time.Minute // Refresh token if it expires within 5 minutes
)

type Config struct {
	BaseURL   string
	CatalogID string

	ClientID     string
	ClientSecret string
	BearerToken  string
	RefreshToken string
	TokenExpiry  time.Time
}

type Client struct {
	hc      *http.Client
	config  Config
	limiter *rate.Limiter
}

func NewClient(hc *http.Client, config Config) *Client {
	if config.BaseURL == "" {
		config.BaseURL = baseURL
	}

	return &Client{
		hc:      hc,
		config:  config,
		limiter: rate.NewLimiter(rate.Limit(100), 3),
	}
}

// Get performs a GET request to the given URL with the required headers
func (c *Client) Get(url string) ([]byte, error) {
	return c.getWithRetry(url, true)
}

func (c *Client) GetImage(catalogID string, assetURL string, w io.Writer) error {
	if err := c.limiter.Wait(context.Background()); err != nil {
		return fmt.Errorf("rate limiter wait: %w", err)
	}

	url := fmt.Sprintf("%s/catalogs/%s/%s", c.config.BaseURL, catalogID, assetURL)

	log.Debug().Str("url", url).Msg("Downloading image")

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("creating download request: %w", err)
	}

	req.Header.Set("X-API-Key", c.config.ClientID)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.config.BearerToken))

	resp, err := c.hc.Do(req)
	if err != nil {
		return fmt.Errorf("executing download request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	_, err = io.Copy(w, resp.Body)
	if err != nil {
		return fmt.Errorf("copying response body: %w", err)
	}

	return nil
}

// GetWithRetry performs a GET request with optional token refresh and retry
func (c *Client) getWithRetry(url string, allowRetry bool) ([]byte, error) {
	if err := c.limiter.Wait(context.Background()); err != nil {
		return nil, fmt.Errorf("rate limiter wait: %w", err)
	}

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	// Add required headers
	req.Header.Set("X-API-Key", c.config.ClientID)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.config.BearerToken))

	resp, err := c.hc.Do(req)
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
		return c.getWithRetry(url, false)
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
