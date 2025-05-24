package main

import (
	"encoding/json"
	"flag"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"lightroom-site/internal/config"
	"lightroom-site/internal/fetcher"
	"lightroom-site/internal/generator"
	"lightroom-site/internal/lightroom"

	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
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
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	// Load the .env file if it exists
	if err := godotenv.Load(); err != nil {
		log.Debug().Msg("No .env file found or error loading it (continuing with environment variables and flags)")
	} else {
		log.Debug().Msg("Loaded configuration from .env file")
	}

	// Define environment variables
	bearerToken := getEnv(EnvBearerToken, "")
	refreshToken := getEnv(EnvRefreshToken, "")
	clientID := getEnv(EnvClientID, "")
	clientSecret := getEnv(EnvClientSecret, "")
	tokenExpiry := getEnv(EnvTokenExpiry, "")
	outputDir := getEnv(EnvOutputDir, "site")
	catalogID := getEnv(EnvCatalogID, "")
	siteTitle := getEnv(EnvSiteTitle, "Photography Portfolio")

	// Flags
	defaultForceRedownload := false
	if os.Getenv(EnvForceDownload) == "true" || os.Getenv(EnvForceDownload) == "1" {
		defaultForceRedownload = true
	}
	forceRedownload := flag.Bool("force-redownload", defaultForceRedownload,
		"Force redownload all images even if they already exist (env: "+EnvForceDownload+")")

	flag.Parse()

	// Validate required parameters
	if bearerToken == "" && (refreshToken == "" || clientID == "" || clientSecret == "") {
		log.Fatal().Msg("Either bearer token or a complete set of OAuth2 credentials (refresh token, client ID, and client secret) is required.")
	}

	// Parse token expiry time if provided
	var expiryTime time.Time
	if tokenExpiry != "" {
		var err error
		expiryTime, err = time.Parse(time.RFC3339, tokenExpiry)
		if err != nil {
			log.Fatal().Msgf("Invalid token expiry time format: %v", err)
		}
	} else {
		// Default to a short expiry time to trigger a refresh on first use if not provided
		expiryTime = time.Now().Add(time.Minute)
	}

	// Print configuration summary
	log.Debug().Msg("Configuration:")
	if bearerToken != "" {
		log.Debug().Msgf("- Using bearer token: %s", maskString(bearerToken))
	}
	if refreshToken != "" {
		log.Debug().Msg("- Using OAuth2 refresh flow")
		log.Debug().Msgf("- Client ID: %s", maskString(clientID))
		log.Debug().Msgf("- Refresh Token: %s", maskString(refreshToken))
	}
	log.Debug().Msgf("- Output Directory: %s", outputDir)
	log.Debug().Msgf("- Site Title: %s", siteTitle)
	log.Debug().Msgf("- Force Redownload: %v", *forceRedownload)

	// Create config
	cfg := config.Config{
		BearerToken:     bearerToken,
		RefreshToken:    refreshToken,
		ClientID:        clientID,
		ClientSecret:    clientSecret,
		TokenExpiry:     expiryTime,
		OutputDir:       outputDir,
		CatalogID:       catalogID,
		SiteTitle:       siteTitle,
		ForceRedownload: *forceRedownload,
	}

	// Try to load saved token information if using OAuth
	if cfg.RefreshToken != "" {
		tokenPath := filepath.Join(".token.json")
		tokenInfo, err := lightroom.LoadTokenInfo(tokenPath)
		if err != nil {
			log.Printf("No saved token found or error loading token: %v", err)
		} else {
			log.Debug().Msg("Loaded saved token information")

			// Only update if the saved token is more recent or has a different refresh token
			if tokenInfo.ExpiresAt.After(cfg.TokenExpiry) ||
				(tokenInfo.RefreshToken != "" && tokenInfo.RefreshToken != cfg.RefreshToken) {
				lightroom.UpdateConfigWithToken(tokenInfo, &cfg)
				log.Printf("Using saved token (expires: %s)", cfg.TokenExpiry.Format(time.RFC3339))
			}
		}
	}

	// Create API client
	hc := &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 20,
			IdleConnTimeout:     90 * time.Second,
			TLSHandshakeTimeout: 10 * time.Second,
			DisableCompression:  false,
		},
	}
	lightroomConfig := lightroom.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RefreshToken: cfg.RefreshToken,
		BearerToken:  cfg.BearerToken,
		TokenExpiry:  cfg.TokenExpiry,
	}
	client := lightroom.NewClient(hc, lightroomConfig)
	if err := client.RefreshToken(); err != nil {
		log.Fatal().Msgf("Error refreshing token: %v\n\nIf your refresh token is invalid or expired, please run the login command to re-authenticate:\n\n  go run ./cmd/login\n", err)
	}

	// Create an output file for the fetched data
	outputFile, err := os.Create(filepath.Join("api-resp.json"))
	if err != nil {
		log.Fatal().Msgf("Error creating output file: %v", err)
	}
	defer outputFile.Close()

	// Fetch data and write to the file
	if err := fetcher.GetData(client, outputFile); err != nil {
		log.Fatal().Msgf("Error fetching data: %v", err)
	}

	// Create generator
	gen := generator.NewGenerator(client, cfg)

	b, err := os.ReadFile("api-resp.json")
	if err != nil {
		log.Fatal().Msgf("Error reading fetched data: %v", err)
	}

	// Read the fetched data
	var data fetcher.Data
	if err := json.Unmarshal(b, &data); err != nil {
		log.Fatal().Msgf("Error decoding fetched data: %v", err)
	}

	// Generate static site
	if err := gen.Generate(data); err != nil {
		log.Fatal().Msgf("Error generating static site: %v", err)
	}
}

// maskString masks a string for logging by showing only the first 4 and last 4 characters
func maskString(s string) string {
	if len(s) < 8 {
		return "****"
	}
	return s[:4] + "..." + s[len(s)-4:]
}
