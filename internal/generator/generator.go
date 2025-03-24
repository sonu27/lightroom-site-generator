package generator

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/rs/zerolog/log"

	"lightroom-site/internal/config"
	"lightroom-site/internal/fetcher"
	"lightroom-site/internal/lightroom"

	"golang.org/x/sync/errgroup"
)

type Getter interface {
	GetImage(catalogID string, assetURL string, w io.Writer) error
}

// Generator handles the static site generation process
type Generator struct {
	client    Getter
	config    config.Config
	outputDir string
	imagesDir string
	staticDir string
}

// NewGenerator creates a new site generator
func NewGenerator(client Getter, cfg config.Config) *Generator {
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
func (g *Generator) Generate(data fetcher.Data) error {
	siteData, err := g.fetchAllData(data)
	if err != nil {
		return err
	}

	// Post-process site data
	for i, album := range siteData.Albums {
		// Generate album URL
		albumData := &siteData.Albums[i]
		albumData.URL = fmt.Sprintf("%s", FormatAlbumName(album.Name))
	}

	// Create output directories
	for _, dir := range []string{g.outputDir, g.imagesDir, g.staticDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("creating directory %s: %w", dir, err)
		}
	}

	if err := g.downloadAssets(siteData); err != nil {
		return fmt.Errorf("downloading assets: %w", err)
	}

	// Generate HTML, CSS, and JavaScript files
	if err := GenerateHTML(g.outputDir, siteData); err != nil {
		return fmt.Errorf("generating HTML: %w", err)
	}

	log.Info().Msgf("✅ Static site generated successfully in: %s", g.outputDir)

	b, err := json.MarshalIndent(siteData, "", "  ")
	if err != nil {
		return fmt.Errorf("marshalling site data: %w", err)
	}

	outputFile, err := os.Create(filepath.Join("site-data.json"))
	if err != nil {
		log.Fatal().Msgf("Error creating output file: %v", err)
	}
	defer outputFile.Close()

	_, err = outputFile.Write(b)
	if err != nil {
		log.Fatal().Msgf("Error writing site data to file: %v", err)
	}

	return nil
}

// fetchAllData fetches all required data from the Lightroom API
func (g *Generator) fetchAllData(data fetcher.Data) (SiteData, error) {
	g.config.CatalogID = data.CatalogID

	// Create site data for template
	siteData := SiteData{
		Title:  g.config.SiteTitle,
		Albums: []AlbumData{},
	}

	// Process each album
	for _, album := range data.Albums {
		if album.Subtype != "collection" || len(album.Assets) == 0 {
			continue
		}

		albumData, err := g.processAlbum(data, album)
		if err != nil {
			log.Printf("Error processing album %s: %v", album.ID, err)
			continue
		}

		// Only add an album if it has photos
		if len(albumData.Photos) > 0 {
			siteData.Albums = append(siteData.Albums, albumData)
		}
	}

	return siteData, nil
}

func (g *Generator) processAlbum(data fetcher.Data, album fetcher.Album) (AlbumData, error) {
	log.Printf("Processing album: %s (%s)", album.Name, album.ID)

	albumData := AlbumData{
		ID:     album.ID,
		Name:   album.Name,
		Photos: make([]Photo, 0, len(album.Assets)),
	}

	var firstAsset *lightroom.AlbumAsset
	for _, albumAsset := range album.Assets {
		photo, processed := g.processAsset(albumAsset, album.ID)
		if !processed {
			continue
		}

		// Store the first valid image URL for potential cover usage
		if firstAsset == nil {
			firstAsset = &albumAsset
		}

		albumData.Photos = append(albumData.Photos, photo)
	}

	// todo: clean up logic for cover image selection
	if ca, ok := data.Assets[album.CoverID]; ok {
		// Normalize dimensions
		albumData.CoverWidth, albumData.CoverHeight = normalizeDimensions(ca.Asset.Payload.Develop["croppedWidth"].(float64), ca.Asset.Payload.Develop["croppedHeight"].(float64))
	} else if firstAsset != nil {
		if ca, ok := data.Assets[firstAsset.ID]; ok {
			fmt.Println(ca.Asset.Payload.Develop)
			// Normalize dimensions
			albumData.CoverWidth, albumData.CoverHeight = normalizeDimensions(ca.Asset.Payload.Develop["croppedWidth"].(float64), ca.Asset.Payload.Develop["croppedHeight"].(float64))
		}
	} else {
		log.Printf("Cover asset not found in album %s: %s", album.ID, album.CoverID)
	}

	// Download the cover image if available
	coverLink, hasCover := album.Links["/rels/rendition_type/640"]
	if hasCover {
		albumData.CoverImageURL = fmt.Sprintf("images/cover_%s.jpg", album.ID)
		albumData.DownloadCoverImageURL = coverLink.Href
	} else {
		// No cover image, use the first image instead
		log.Printf("No cover image for album %s, using first image instead", album.ID)

		// Make sure we have at least one asset before using it as fallback
		if firstAsset != nil {
			// Check if the first asset has a 640 rendition
			thumbLink, hasThumb := firstAsset.Asset.Links["/rels/rendition_type/640"]
			if hasThumb {
				// Set both local path and download URL consistently
				albumData.CoverImageURL = fmt.Sprintf("images/cover_%s.jpg", album.ID)
				albumData.DownloadCoverImageURL = thumbLink.Href
			} else {
				// If no 640 rendition, try 1280 rendition
				renderLink, hasRendition := firstAsset.Asset.Links["/rels/rendition_type/1280"]
				if hasRendition {
					albumData.CoverImageURL = fmt.Sprintf("images/cover_%s.jpg", album.ID)
					albumData.DownloadCoverImageURL = renderLink.Href
				} else {
					// If neither is available, log an error but don't crash
					log.Printf("Warning: No suitable rendition found for cover image fallback in album %s", album.ID)
					// Leave CoverImageURL empty to use the placeholder in the template
				}
			}
		} else {
			log.Printf("Warning: No assets available for cover image fallback in album %s", album.ID)
			// Leave CoverImageURL empty to use the placeholder in the template
		}
	}

	return albumData, nil
}

// processAsset processes a single asset in an album
func (g *Generator) processAsset(albumAsset lightroom.AlbumAsset, albumID string) (Photo, bool) {
	asset := albumAsset.Asset

	if asset.Subtype != "image" {
		log.Printf("Asset is not an image: ID %s, type %s", asset.ID, asset.Subtype)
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

	// Normalize dimensions
	width, height := normalizeDimensions(asset.Payload.Develop["croppedWidth"].(float64), asset.Payload.Develop["croppedHeight"].(float64))

	// Create photo data
	photo := Photo{
		ID:               asset.ID,
		Title:            asset.Payload.XMP.DC.Title,
		CaptureDate:      FormatCaptureDate(asset.Payload.CaptureDate),
		Location:         asset.Payload.Location,
		ImageURL:         fmt.Sprintf("images/%s/%s.jpg", albumID, asset.ID),
		ThumbnailURL:     fmt.Sprintf("images/%s/thumb_%s.jpg", albumID, asset.ID),
		Camera:           camera,
		Lens:             asset.Payload.XMP.Aux.Lens,
		ISO:              asset.Payload.XMP.EXIF.ISOSpeedRatings,
		Aperture:         aperture,
		ShutterSpeed:     shutterSpeed,
		FocalLength:      focalLength,
		Copyright:        asset.Payload.XMP.DC.Rights,
		Width:            width,
		Height:           height,
		DownloadImageURL: renderLink.Href,
	}

	thumbLink, hasThumb := asset.Links["/rels/rendition_type/640"]
	if hasThumb {
		photo.DownloadThumbnailURL = thumbLink.Href
	}

	return photo, true
}

func (g *Generator) downloadAssets(data SiteData) error {
	for _, album := range data.Albums {
		// Create an album directory
		albumDir := filepath.Join(g.imagesDir, album.ID)
		if err := os.MkdirAll(albumDir, 0755); err != nil {
			return fmt.Errorf("creating album directory: %w", err)
		}

		var eg errgroup.Group

		eg.Go(func() error {
			// Download cover image
			return g.download(filepath.Join(g.imagesDir, fmt.Sprintf("cover_%s.jpg", album.ID)), album.DownloadCoverImageURL)
		})

		// Download each photo
		for _, photo := range album.Photos {
			eg.Go(func() error {
				// Download image
				return g.download(filepath.Join(albumDir, fmt.Sprintf("%s.jpg", photo.ID)), photo.DownloadImageURL)
			})

			eg.Go(func() error {
				// Download thumbnail
				return g.download(filepath.Join(albumDir, fmt.Sprintf("thumb_%s.jpg", photo.ID)), photo.DownloadThumbnailURL)
			})
		}
		err := eg.Wait()
		if err != nil {
			return err
		}
	}

	return nil
}

func (g *Generator) download(dest string, assetURL string) error {
	// Skip download if the file already exists
	if _, err := os.Stat(dest); err == nil {
		log.Printf("File already exists, skipping download: %s", dest)
		return nil
	}

	f, err := os.Create(dest)
	if err != nil {
		log.Fatal().Msgf("Failed to create image file: %v", err)
	}
	defer f.Close()

	w := bufio.NewWriter(f)
	defer w.Flush()

	return g.client.GetImage(g.config.CatalogID, assetURL, w)
}

// normalizeDimensions normalizes the dimensions so that the longest edge is 640px
func normalizeDimensions(width, height float64) (float64, float64) {
	const maxEdge = 640.0
	if width > height {
		ratio := maxEdge / width
		return maxEdge, math.Round(height * ratio)
	}
	ratio := maxEdge / height
	return math.Round(width * ratio), maxEdge
}
