package generator

import "lightroom-site/internal/api"

// Photo represents a photo in the website template
type Photo struct {
	ID           string
	Title        string
	CaptureDate  string
	Location     *api.Location
	ImageURL     string
	ThumbnailURL string
	Camera       string
	Lens         string
	ISO          int
	Aperture     string
	ShutterSpeed string
	FocalLength  string
	Copyright    string
}

// AlbumData represents an album in the website template
type AlbumData struct {
	ID            string
	Name          string
	CoverImageURL string
	Photos        []Photo
}

// SiteData represents the site data for the website template
type SiteData struct {
	Title  string
	Albums []AlbumData
}
