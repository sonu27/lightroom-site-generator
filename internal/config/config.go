package config

// Config holds application configuration
type Config struct {
	APIKey          string
	BearerToken     string
	OutputDir       string
	CatalogID       string
	SiteTitle       string
	ForceRedownload bool
}
