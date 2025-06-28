package generator

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"lightroom-site/internal/config"
	"lightroom-site/internal/fetcher"
	"lightroom-site/internal/lightroom"

	"github.com/rs/zerolog/log"
	"golang.org/x/sync/errgroup"
)

// size can be 640, 1280, 2048
const size = 1280

const maxPhotosInFeed = 50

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
		siteData.Albums[i].URL = fmt.Sprintf("%s", FormatAlbumName(album.Name))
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
		Photos: []Photo{},
	}

	// Process each album
	for _, album := range data.Albums {
		if album.Subtype != "collection" || len(album.Assets) == 0 {
			continue
		}

		albumData, err := g.processAlbum(data, album)
		if err != nil {
			log.Printf("Error processing album %s (%s): %v", album.Name, album.ID, err)
			continue
		}

		// Only add an album if it has photos
		if len(albumData.Photos) > 0 {
			siteData.Albums = append(siteData.Albums, albumData)

			for _, photo := range albumData.Photos {
				siteData.Photos = append(siteData.Photos, photo)
			}
		}
	}

	g.sortPhotosByDate(siteData.Photos)

	if len(siteData.Photos) > maxPhotosInFeed {
		siteData.Photos = siteData.Photos[:maxPhotosInFeed]
	}

	return siteData, nil
}

// sortPhotosByDate sorts the photos by capture date, with the latest photos first
func (g *Generator) sortPhotosByDate(photos []Photo) {
	// Define a helper function to parse the formatted date
	parseDate := func(date string) time.Time {
		if date == "" {
			return time.Time{} // Return zero time for empty dates
		}

		// Try to parse our formatted date string
		t, err := time.Parse("January 2, 2006 15:04", date)
		if err == nil {
			return t
		}

		// If that fails, try some fallback formats
		fallbackFormats := []string{
			time.RFC3339,
			"2006-01-02T15:04:05",
			"2006-01-02",
		}

		for _, format := range fallbackFormats {
			if t, err := time.Parse(format, date); err == nil {
				return t
			}
		}

		return time.Time{} // Return zero time if all parsing attempts fail
	}

	// Sort the photos, with the most recent first
	sort.Slice(photos, func(i, j int) bool {
		dateI := parseDate(photos[i].CaptureDate)
		dateJ := parseDate(photos[j].CaptureDate)

		// If both dates are zero, maintain the original order
		if dateI.IsZero() && dateJ.IsZero() {
			return i < j
		}

		// Photos with no date go to the end
		if dateI.IsZero() {
			return false
		}
		if dateJ.IsZero() {
			return true
		}

		return dateI.After(dateJ)
	})
}

func (g *Generator) processAlbum(data fetcher.Data, album fetcher.Album) (AlbumData, error) {
	log.Printf("Processing album: %s (%s)", album.Name, album.ID)

	albumData := AlbumData{
		ID:     album.ID,
		Name:   album.Name,
		Photos: make([]Photo, 0, len(album.Assets)),
	}

	for _, albumAsset := range album.Assets {
		photo, processed := g.processAsset(albumAsset, album.ID)
		if !processed {
			continue
		}

		albumData.Photos = append(albumData.Photos, photo)
	}

	// todo: if album does not have a cover the width and height are not set
	if ca, ok := data.Assets[album.CoverID]; ok {
		albumData.CoverWidth, albumData.CoverHeight = normalizeDimensions(ca.Asset.Payload.Develop["croppedWidth"].(float64), ca.Asset.Payload.Develop["croppedHeight"].(float64))
		albumData.CoverImageURL = fmt.Sprintf("images/%s/%s.jpg", album.ID, ca.Asset.ID)
	} else {
		return AlbumData{}, fmt.Errorf("cover asset not found in album %s: %s", album.ID, album.CoverID)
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

	renderLink, hasRendition := asset.Links[fmt.Sprintf("/rels/rendition_type/%d", size)]
	if !hasRendition {
		log.Printf("Asset %s does not have a rendition", asset.ID)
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

	if asset.Payload.XMP.EXIF.FocalLengthIn35mmFilm != 0 {
		focalLength = fmt.Sprintf("%d mm", asset.Payload.XMP.EXIF.FocalLengthIn35mmFilm)
	} else if asset.Payload.XMP.EXIF.FocalLength != [2]int{} {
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
		for _, photo := range album.Photos {
			eg.Go(func() error {
				// Download image
				return g.download(filepath.Join(albumDir, fmt.Sprintf("%s.jpg", photo.ID)), photo.DownloadImageURL)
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

// normalizeDimensions normalizes the dimensions so that the longest edge is size
func normalizeDimensions(width, height float64) (float64, float64) {
	const maxEdge = float64(size)
	if width > height {
		ratio := maxEdge / width
		return maxEdge, math.Round(height * ratio)
	}
	ratio := maxEdge / height
	return math.Round(width * ratio), maxEdge
}
