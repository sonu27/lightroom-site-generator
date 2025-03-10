package main

import (
	"flag"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/joho/godotenv"

	"lightroom-site/internal/api"
	"lightroom-site/internal/config"
	"lightroom-site/internal/generator"
)

// Environment variable names
const (
	EnvBearerToken   = "LIGHTROOM_BEARER_TOKEN"
	EnvRefreshToken  = "LIGHTROOM_REFRESH_TOKEN"
	EnvClientID      = "LIGHTROOM_CLIENT_ID"
	EnvClientSecret  = "LIGHTROOM_CLIENT_SECRET"
	EnvTokenExpiry   = "LIGHTROOM_TOKEN_EXPIRY"
	EnvOutputDir     = "LIGHTROOM_OUTPUT_DIR"
	EnvCatalogID     = "LIGHTROOM_CATALOG_ID"
	EnvSiteTitle     = "LIGHTROOM_SITE_TITLE"
	EnvForceDownload = "LIGHTROOM_FORCE_REDOWNLOAD"
)

// getEnv returns the environment variable value or the provided default
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func main() {
	// Load .env file if it exists (before flag parsing)
	if err := godotenv.Load(); err != nil {
		// This is not a fatal error - .env file might not exist
		log.Println("No .env file found or error loading it (continuing with environment variables and flags)")
	} else {
		log.Println("Loaded configuration from .env file")
	}

	// Define command-line flags with defaults from environment variables
	bearerToken := flag.String("token", getEnv(EnvBearerToken, ""),
		"Bearer token for authorization (env: "+EnvBearerToken+")")

	refreshToken := flag.String("refresh-token", getEnv(EnvRefreshToken, ""),
		"OAuth2 refresh token (env: "+EnvRefreshToken+")")

	clientID := flag.String("client-id", getEnv(EnvClientID, ""),
		"OAuth2 client ID (env: "+EnvClientID+")")

	clientSecret := flag.String("client-secret", getEnv(EnvClientSecret, ""),
		"OAuth2 client secret (env: "+EnvClientSecret+")")

	tokenExpiry := flag.String("token-expiry", getEnv(EnvTokenExpiry, ""),
		"Token expiry time in RFC3339 format (env: "+EnvTokenExpiry+")")

	outputDir := flag.String("output-dir", getEnv(EnvOutputDir, "site"),
		"Output directory for the static site (env: "+EnvOutputDir+")")

	catalogID := flag.String("catalog-id", getEnv(EnvCatalogID, ""),
		"Lightroom catalog ID (optional) (env: "+EnvCatalogID+")")

	siteTitle := flag.String("title", getEnv(EnvSiteTitle, "Photography Portfolio"),
		"Title of the website (env: "+EnvSiteTitle+")")

	// Handle boolean flag separately since env var needs to be parsed
	defaultForceRedownload := false
	if os.Getenv(EnvForceDownload) == "true" || os.Getenv(EnvForceDownload) == "1" {
		defaultForceRedownload = true
	}
	forceRedownload := flag.Bool("force-redownload", defaultForceRedownload,
		"Force redownload all images even if they already exist (env: "+EnvForceDownload+")")

	flag.Parse()

	// Validate required parameters
	if *bearerToken == "" && (*refreshToken == "" || *clientID == "" || *clientSecret == "") {
		log.Fatal("Either bearer token or a complete set of OAuth2 credentials (refresh token, client ID, and client secret) is required.")
	}

	// Parse token expiry time if provided
	var expiryTime time.Time
	if *tokenExpiry != "" {
		var err error
		expiryTime, err = time.Parse(time.RFC3339, *tokenExpiry)
		if err != nil {
			log.Fatalf("Invalid token expiry time format: %v", err)
		}
	} else {
		// Default to a short expiry time to trigger a refresh on first use if not provided
		expiryTime = time.Now().Add(time.Minute)
	}

	// Print configuration summary
	log.Println("Configuration:")
	if *bearerToken != "" {
		log.Println("- Using bearer token:", maskString(*bearerToken))
	}
	if *refreshToken != "" {
		log.Println("- Using OAuth2 refresh flow")
		log.Println("- Client ID:", maskString(*clientID))
		log.Println("- Refresh Token:", maskString(*refreshToken))
	}
	log.Println("- Output Directory:", *outputDir)
	log.Println("- Site Title:", *siteTitle)
	log.Println("- Force Redownload:", *forceRedownload)

	// Create config
	cfg := config.Config{
		BearerToken:     *bearerToken,
		RefreshToken:    *refreshToken,
		ClientID:        *clientID,
		ClientSecret:    *clientSecret,
		TokenExpiry:     expiryTime,
		OutputDir:       *outputDir,
		CatalogID:       *catalogID,
		SiteTitle:       *siteTitle,
		ForceRedownload: *forceRedownload,
	}

	// Try to load saved token information if using OAuth
	if cfg.RefreshToken != "" {
		tokenPath := filepath.Join(cfg.OutputDir, ".token.json")
		tokenInfo, err := api.LoadTokenInfo(tokenPath)
		if err == nil {
			log.Println("Loaded saved token information")

			// Only update if saved token is more recent or has a different refresh token
			if tokenInfo.ExpiresAt.After(cfg.TokenExpiry) ||
				(tokenInfo.RefreshToken != "" && tokenInfo.RefreshToken != cfg.RefreshToken) {
				api.UpdateConfigWithToken(tokenInfo, &cfg)
				log.Printf("Using saved token (expires: %s)", cfg.TokenExpiry.Format(time.RFC3339))
			}
		} else {
			log.Printf("No saved token found or error loading token: %v", err)
		}
	}

	// Create API client
	client := api.NewClient(cfg)

	// Create generator
	gen := generator.NewGenerator(client, cfg)

	// Generate static site
	if err := gen.Generate(); err != nil {
		log.Fatalf("Error generating static site: %v", err)
	}
}

// maskString masks a string for logging by showing only the first 4 and last 4 characters
func maskString(s string) string {
	if len(s) < 8 {
		return "****"
	}
	return s[:4] + "..." + s[len(s)-4:]
}
