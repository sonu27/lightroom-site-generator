package generator

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"lightroom-site/internal/api"
	"lightroom-site/internal/config"
)

// Generator handles the static site generation process
type Generator struct {
	client    *api.Client
	config    config.Config
	outputDir string
	imagesDir string
	staticDir string
}

// NewGenerator creates a new site generator
func NewGenerator(client *api.Client, cfg config.Config) *Generator {
	outputDir := cfg.OutputDir
	imagesDir := filepath.Join(outputDir, "images")
	staticDir := filepath.Join(outputDir, "static")

	return &Generator{
		client:    client,
		config:    cfg,
		outputDir: outputDir,
		imagesDir: imagesDir,
		staticDir: staticDir,
	}
}

// Generate performs the complete site generation process
func (g *Generator) Generate() error {
	// Create output directories
	for _, dir := range []string{g.outputDir, g.imagesDir, g.staticDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("creating directory %s: %w", dir, err)
		}
	}

	// Fetch all the data from Lightroom API
	siteData, err := g.fetchAllData()
	if err != nil {
		return err
	}

	// Post-process site data
	for i, album := range siteData.Albums {
		// Generate album URL
		albumData := &siteData.Albums[i]
		albumData.URL = fmt.Sprintf("%s", FormatAlbumName(album.Name))
	}

	// Generate HTML, CSS, and JavaScript files
	if err := GenerateHTML(g.outputDir, siteData); err != nil {
		return fmt.Errorf("generating HTML: %w", err)
	}

	log.Println("✅ Static site generated successfully in:", g.outputDir)
	return nil
}

// fetchAllData fetches all required data from the Lightroom API
func (g *Generator) fetchAllData() (SiteData, error) {
	// Create site data for template
	siteData := SiteData{
		Title:  g.config.SiteTitle,
		Albums: []AlbumData{},
	}

	// Get catalog ID
	catalogID, err := g.client.GetCatalogID()
	if err != nil {
		return siteData, fmt.Errorf("getting catalog ID: %w", err)
	}
	log.Printf("Using catalog ID: %s", catalogID)

	// Get albums
	albumsResponse, err := g.client.GetAlbums(catalogID)
	if err != nil {
		return siteData, fmt.Errorf("getting albums: %w", err)
	}
	log.Printf("Found %d resources in the albums response", len(albumsResponse.Resources))

	// Process each album
	for _, album := range albumsResponse.Resources {
		// Skip any non-collection subtypes
		if album.Subtype != "collection" {
			continue
		}

		albumData, err := g.processAlbum(catalogID, album, albumsResponse.Base)
		if err != nil {
			log.Printf("Error processing album %s: %v", album.ID, err)
			continue
		}

		// Only add album if it has photos
		if len(albumData.Photos) > 0 {
			siteData.Albums = append(siteData.Albums, albumData)
		}
	}

	return siteData, nil
}

// processAlbum processes a single album and all its assets
func (g *Generator) processAlbum(catalogID string, album api.Album, albumsBase string) (AlbumData, error) {
	log.Printf("Processing album: %s (%s)", album.Payload.Name, album.ID)

	albumData := AlbumData{
		ID:     album.ID,
		Name:   album.Payload.Name,
		Photos: []Photo{},
	}

	// Create an album directory
	albumDir := filepath.Join(g.imagesDir, album.ID)
	if err := os.MkdirAll(albumDir, 0755); err != nil {
		return albumData, fmt.Errorf("creating album directory: %w", err)
	}

	// Get album assets
	assetsResponse, err := g.client.GetAssets(catalogID, album.ID)
	if err != nil {
		return albumData, fmt.Errorf("getting assets: %w", err)
	}
	log.Printf("Found %d assets in album %s", len(assetsResponse.Resources), album.ID)

	// Skip albums with no images
	if len(assetsResponse.Resources) == 0 {
		log.Printf("Skipping album %s because it has no images", album.ID)
		return albumData, nil
	}

	// Process all assets in the album
	var firstImageURL string
	for i, albumAsset := range assetsResponse.Resources {
		photo, processed := g.processAsset(albumAsset, assetsResponse.Base, albumDir, album.ID, i, len(assetsResponse.Resources))
		if !processed {
			continue
		}

		// Store the first valid image URL for potential cover usage
		if i == 0 {
			firstImageURL = photo.ImageURL
		}

		albumData.Photos = append(albumData.Photos, photo)
	}

	// If we have images, handle the cover image
	if len(albumData.Photos) > 0 {
		albumData.CoverImageURL = g.processCoverImage(album, albumsBase, firstImageURL)
	}

	return albumData, nil
}

// processAsset processes a single asset in an album
func (g *Generator) processAsset(albumAsset api.AlbumAsset, assetsBase, albumDir, albumID string, index, totalAssets int) (Photo, bool) {
	asset := albumAsset.Asset

	// Only process image assets
	if asset.Subtype != "image" {
		return Photo{}, false
	}

	// Check if we have a 1280 rendition link
	renderLink, hasRendition := asset.Links["/rels/rendition_type/1280"]
	if !hasRendition {
		log.Printf("Asset %s doesn't have a 1280 rendition", asset.ID)
		return Photo{}, false
	}

	// Format EXIF data for display
	var aperture, shutterSpeed, focalLength string

	if asset.Payload.XMP.EXIF.FNumber != [2]int{} {
		if formatted, err := FormatExifValue(asset.Payload.XMP.EXIF.FNumber); err == nil {
			aperture = fmt.Sprintf("f/%s", formatted)
		}
	}

	if asset.Payload.XMP.EXIF.ExposureTime != [2]int{} {
		num := asset.Payload.XMP.EXIF.ExposureTime[0]
		denom := asset.Payload.XMP.EXIF.ExposureTime[1]
		shutterSpeed = fmt.Sprintf("%d/%d s", num, denom)
	}

	if asset.Payload.XMP.EXIF.FocalLength != [2]int{} {
		if formatted, err := FormatExifValue(asset.Payload.XMP.EXIF.FocalLength); err == nil {
			focalLength = fmt.Sprintf("%s mm", formatted)
		}
	}

	camera := fmt.Sprintf("%s %s", asset.Payload.XMP.TIFF.Make, asset.Payload.XMP.TIFF.Model)
	if strings.HasPrefix(asset.Payload.XMP.TIFF.Model, asset.Payload.XMP.TIFF.Make) {
		camera = asset.Payload.XMP.TIFF.Model
	}

	// Create photo data
	photo := Photo{
		ID:           asset.ID,
		Title:        asset.Payload.XMP.DC.Title,
		CaptureDate:  FormatCaptureDate(asset.Payload.CaptureDate),
		Location:     asset.Payload.Location,
		Camera:       camera,
		Lens:         asset.Payload.XMP.Aux.Lens,
		ISO:          asset.Payload.XMP.EXIF.ISOSpeedRatings,
		Aperture:     aperture,
		ShutterSpeed: shutterSpeed,
		FocalLength:  focalLength,
		Copyright:    asset.Payload.XMP.DC.Rights,
	}

	// Download image rendition
	imageURL := fmt.Sprintf("%s%s", assetsBase, renderLink.Href)
	imagePath := filepath.Join(albumDir, fmt.Sprintf("%s.jpg", asset.ID))

	log.Printf("Processing image %d/%d for album %s", index+1, totalAssets, albumID)
	downloaded, err := g.client.DownloadImage(imageURL, imagePath)
	if err != nil {
		log.Printf("Failed to download image: %v", err)
		return Photo{}, false
	}

	if downloaded {
		log.Printf("Downloaded new image: %s", imagePath)
	} else {
		log.Printf("Using existing image: %s", imagePath)
	}

	photo.ImageURL = fmt.Sprintf("images/%s/%s.jpg", albumID, asset.ID)

	// Download thumbnail
	thumbLink, hasThumb := asset.Links["/rels/rendition_type/640"]
	if hasThumb {
		thumbURL := fmt.Sprintf("%s%s", assetsBase, thumbLink.Href)
		thumbPath := filepath.Join(albumDir, fmt.Sprintf("thumb_%s.jpg", asset.ID))

		downloaded, err := g.client.DownloadImage(thumbURL, thumbPath)
		if err != nil {
			log.Printf("Failed to download thumbnail: %v", err)
			photo.ThumbnailURL = photo.ImageURL
		} else {
			if downloaded {
				log.Printf("Downloaded new thumbnail: %s", thumbPath)
			} else {
				log.Printf("Using existing thumbnail: %s", thumbPath)
			}
			photo.ThumbnailURL = fmt.Sprintf("images/%s/thumb_%s.jpg", albumID, asset.ID)
		}
	} else {
		photo.ThumbnailURL = photo.ImageURL
	}

	return photo, true
}

// processCoverImage downloads or gets the URL for the album cover image
func (g *Generator) processCoverImage(album api.Album, albumsBase, firstImageURL string) string {
	// Download the cover image if available
	coverLink, hasCover := album.Links["/rels/rendition_type/640"]
	if album.Payload.Cover != nil && hasCover {
		coverURL := fmt.Sprintf("%s%s", albumsBase, coverLink.Href)
		coverPath := filepath.Join(g.imagesDir, fmt.Sprintf("cover_%s.jpg", album.ID))

		log.Printf("Downloading cover image for album %s", album.ID)
		if _, err := g.client.DownloadImage(coverURL, coverPath); err != nil {
			log.Printf("Failed to download cover image, using first image instead: %v", err)
			return firstImageURL
		}
		return fmt.Sprintf("images/cover_%s.jpg", album.ID)
	}

	// No cover image, use the first image
	log.Printf("No cover image for album %s, using first image instead", album.ID)
	return firstImageURL
}
