package generator

import (
	"lightroom-site/internal/lightroom"
)

type SiteData struct {
	Title  string
	Albums []AlbumData
}

type AlbumData struct {
	ID                    string
	Name                  string
	URL                   string
	CoverImageURL         string
	DownloadCoverImageURL string
	CoverWidth            float64
	CoverHeight           float64
	Photos                []Photo
}

type Photo struct {
	ID           string
	Title        string
	CaptureDate  string
	Location     *lightroom.Location
	ImageURL     string
	ThumbnailURL string
	Camera       string
	Lens         string
	ISO          int
	Aperture     string
	ShutterSpeed string
	FocalLength  string
	Copyright    string
	Width        float64
	Height       float64

	DownloadImageURL     string
	DownloadThumbnailURL string
}
