package main

import (
	"flag"
	"log"

	"lightroom-site/internal/api"
	"lightroom-site/internal/config"
	"lightroom-site/internal/generator"
)

func main() {
	// Parse command-line flags
	apiKey := flag.String("api-key", "", "Lightroom API key")
	bearerToken := flag.String("token", "", "Bearer token for authorization")
	outputDir := flag.String("output-dir", "site", "Output directory for the static site")
	catalogID := flag.String("catalog-id", "", "Lightroom catalog ID (optional)")
	siteTitle := flag.String("title", "Photography Portfolio", "Title of the website")
	forceRedownload := flag.Bool("force-redownload", false, "Force redownload all images even if they already exist")

	flag.Parse()

	if *apiKey == "" {
		log.Fatal("API key is required. Use -api-key flag.")
	}

	if *bearerToken == "" {
		log.Fatal("Bearer token is required. Use -token flag.")
	}

	// Create config
	cfg := config.Config{
		APIKey:          *apiKey,
		BearerToken:     *bearerToken,
		OutputDir:       *outputDir,
		CatalogID:       *catalogID,
		SiteTitle:       *siteTitle,
		ForceRedownload: *forceRedownload,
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
