package config

import "time"

// Config holds application configuration
type Config struct {
	BearerToken     string
	TokenExpiry     time.Time // When the token expires
	RefreshToken    string    // OAuth2 refresh token
	ClientID        string    // OAuth2 client ID
	ClientSecret    string    // OAuth2 client secret
	OutputDir       string
	CatalogID       string
	SiteTitle       string
	ForceRedownload bool
}
