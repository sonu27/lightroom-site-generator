package generator

import "lightroom-site/internal/api"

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

type AlbumData struct {
	ID            string
	Name          string
	URL           string
	CoverImageURL string
	Photos        []Photo
}

type SiteData struct {
	Title  string
	Albums []AlbumData
}
