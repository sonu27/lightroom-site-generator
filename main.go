package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"lightroom-site/internal/view"
)

const (
	baseURL = "https://lr.adobe.io/v2"
)

// Config holds application configuration
type Config struct {
	APIKey          string
	BearerToken     string
	OutputDir       string
	CatalogID       string
	SiteTitle       string
	DownloadAll     bool
	ForceRedownload bool
}

// APIClient handles API requests to Lightroom
type APIClient struct {
	config     Config
	httpClient *http.Client
}

// NewAPIClient creates a new Lightroom API client
func NewAPIClient(config Config) *APIClient {
	return &APIClient{
		config:     config,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// Get performs a GET request to the given URL with the required headers
func (c *APIClient) Get(url string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	// Add required headers
	req.Header.Set("X-API-Key", c.config.APIKey)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.config.BearerToken))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}

	// Remove the first line (while (1) {}) that breaks JSON parsing
	bodyStr := string(body)
	lines := strings.SplitN(bodyStr, "\n", 2)
	if len(lines) < 2 {
		return body, nil
	}

	return []byte(lines[1]), nil
}

// DownloadImage downloads an image from the given URL and saves it to the specified path
// Returns true if a new download was performed, false if skipped (file already exists)
func (c *APIClient) DownloadImage(url, destPath string) (bool, error) {
	// Check if file already exists and we're not forcing redownload
	if !c.config.ForceRedownload {
		if _, err := os.Stat(destPath); err == nil {
			// File exists, skip download
			return false, nil
		}
	}

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return false, fmt.Errorf("creating download request: %w", err)
	}

	// Add required headers
	req.Header.Set("X-API-Key", c.config.APIKey)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.config.BearerToken))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("executing download request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("image download failed with status code: %d", resp.StatusCode)
	}

	// Create the directory if it doesn't exist
	dir := filepath.Dir(destPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return false, fmt.Errorf("creating directory: %w", err)
	}

	// Create the file
	out, err := os.Create(destPath)
	if err != nil {
		return false, fmt.Errorf("creating file: %w", err)
	}
	defer out.Close()

	// Write the image data to the file
	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return false, fmt.Errorf("writing image data: %w", err)
	}

	return true, nil
}

// Catalog represents a Lightroom catalog
type Catalog struct {
	ID   string `json:"id"`
	Base string `json:"base"`
}

// AlbumsResponse represents the response from the albums endpoint
type AlbumsResponse struct {
	Base      string                 `json:"base"`
	Resources []Album                `json:"resources"`
	Links     map[string]interface{} `json:"links"`
}

// Album represents a Lightroom album
type Album struct {
	ID      string          `json:"id"`
	Type    string          `json:"type"`
	Subtype string          `json:"subtype"`
	Created string          `json:"created"`
	Updated string          `json:"updated"`
	Links   map[string]Link `json:"links"`
	Payload AlbumPayload    `json:"payload"`
}

// Link represents a link in the API response
type Link struct {
	Href string `json:"href"`
}

// AlbumPayload represents the payload of an album
type AlbumPayload struct {
	Name           string      `json:"name"`
	UserUpdated    string      `json:"userUpdated"`
	UserCreated    string      `json:"userCreated"`
	AssetSortOrder string      `json:"assetSortOrder"`
	Cover          *CoverAsset `json:"cover"`
}

// CoverAsset represents a cover asset for an album
type CoverAsset struct {
	ID string `json:"id"`
}

// AssetsResponse represents the response from the assets endpoint
type AssetsResponse struct {
	Base      string       `json:"base"`
	Album     AlbumRef     `json:"album"`
	Resources []AlbumAsset `json:"resources"`
}

// AlbumRef represents a reference to an album
type AlbumRef struct {
	ID    string          `json:"id"`
	Links map[string]Link `json:"links"`
}

// AlbumAsset represents an asset in an album
type AlbumAsset struct {
	ID          string            `json:"id"`
	Type        string            `json:"type"`
	Created     string            `json:"created,omitempty"`
	Updated     string            `json:"updated,omitempty"`
	RevisionIDs []string          `json:"revision_ids,omitempty"`
	Links       map[string]Link   `json:"links"`
	Asset       Asset             `json:"asset"`
	Payload     AlbumAssetPayload `json:"payload"`
}

// Asset represents a Lightroom asset
type Asset struct {
	ID      string          `json:"id"`
	Type    string          `json:"type"`
	Updated string          `json:"updated"`
	Subtype string          `json:"subtype"`
	Created string          `json:"created"`
	Links   map[string]Link `json:"links"`
	Payload AssetPayload    `json:"payload"`
}

// AssetPayload represents the payload of an asset
type AssetPayload struct {
	Develop      map[string]interface{} `json:"develop"`
	UserUpdated  string                 `json:"userUpdated"`
	XMP          XMP                    `json:"xmp"`
	CaptureDate  string                 `json:"captureDate"`
	Location     *Location              `json:"location"`
	ImportSource map[string]interface{} `json:"importSource"`
}

// XMP represents the XMP metadata of an asset
type XMP struct {
	TIFF      TIFF      `json:"tiff"`
	EXIF      EXIF      `json:"exif"`
	Photoshop Photoshop `json:"photoshop"`
	Aux       AuxData   `json:"aux"`
	DC        DC        `json:"dc"`
}

// TIFF represents the TIFF metadata of an asset
type TIFF struct {
	Orientation string `json:"Orientation"`
	Make        string `json:"Make"`
	Model       string `json:"Model"`
}

// EXIF represents the EXIF metadata of an asset
type EXIF struct {
	FNumber               [2]int `json:"FNumber"`
	ExposureTime          [2]int `json:"ExposureTime"`
	FocalLength           [2]int `json:"FocalLength"`
	ISOSpeedRatings       int    `json:"ISOSpeedRatings"`
	DateTimeOriginal      string `json:"DateTimeOriginal"`
	FocalLengthIn35mmFilm int    `json:"FocalLengthIn35mmFilm"`
}

// AuxData represents auxiliary data
type AuxData struct {
	Lens string `json:"Lens"`
}

// Photoshop represents the Photoshop metadata of an asset
type Photoshop struct {
	DateCreated string `json:"DateCreated"`
}

// DC represents the Dublin Core metadata of an asset
type DC struct {
	Title   string   `json:"title"`
	Creator []string `json:"creator"`
	Rights  string   `json:"rights"`
}

// Location represents the location metadata of an asset
type Location struct {
	Longitude   float64  `json:"longitude"`
	Latitude    float64  `json:"latitude"`
	City        string   `json:"city"`
	Country     string   `json:"country"`
	State       string   `json:"state"`
	Sublocation []string `json:"sublocation"`
}

// AlbumAssetPayload represents the payload of an album asset
type AlbumAssetPayload struct {
	Order       string `json:"order"`
	UserCreated string `json:"userCreated"`
	UserUpdated string `json:"userUpdated"`
}

// Photo represents a photo in the website template
type Photo struct {
	ID           string
	Title        string
	CaptureDate  string
	Location     *Location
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

// GetCatalogID retrieves the catalog ID from the Lightroom API
func (c *APIClient) GetCatalogID() (string, error) {
	if c.config.CatalogID != "" {
		return c.config.CatalogID, nil
	}

	// Get catalog ID
	catalogURL := fmt.Sprintf("%s/catalog", baseURL)
	catalogResp, err := c.Get(catalogURL)
	if err != nil {
		return "", fmt.Errorf("getting catalog: %w", err)
	}

	var catalog Catalog
	if err := json.Unmarshal(catalogResp, &catalog); err != nil {
		return "", fmt.Errorf("parsing catalog response: %w", err)
	}

	return catalog.ID, nil
}

// GetAlbums retrieves all albums from the Lightroom API
func (c *APIClient) GetAlbums(catalogID string) (AlbumsResponse, error) {
	albumsURL := fmt.Sprintf("%s/catalogs/%s/albums?limit=100", baseURL, catalogID)
	albumsResp, err := c.Get(albumsURL)
	if err != nil {
		return AlbumsResponse{}, fmt.Errorf("getting albums: %w", err)
	}

	var albumsResponse AlbumsResponse
	if err := json.Unmarshal(albumsResp, &albumsResponse); err != nil {
		return AlbumsResponse{}, fmt.Errorf("parsing albums response: %w", err)
	}

	return albumsResponse, nil
}

// GetAssets retrieves all assets for an album from the Lightroom API
func (c *APIClient) GetAssets(catalogID, albumID string) (AssetsResponse, error) {
	assetsURL := fmt.Sprintf("%s/catalogs/%s/albums/%s/assets?embed=asset", baseURL, catalogID, albumID)
	assetsResp, err := c.Get(assetsURL)
	if err != nil {
		return AssetsResponse{}, fmt.Errorf("getting assets for album %s: %w", albumID, err)
	}

	var assetsResponse AssetsResponse
	if err := json.Unmarshal(assetsResp, &assetsResponse); err != nil {
		return AssetsResponse{}, fmt.Errorf("parsing assets response for album %s: %w", albumID, err)
	}

	return assetsResponse, nil
}

// FormatCaptureDate formats raw capture date string into a more readable format
func FormatCaptureDate(rawDate string) string {
	if rawDate == "" {
		return ""
	}

	// Try to parse the date string (typically ISO 8601 format)
	t, err := time.Parse(time.RFC3339, rawDate)
	if err != nil {
		// Try alternative format if standard RFC3339 fails
		t, err = time.Parse("2006-01-02T15:04:05", rawDate)
		if err != nil {
			// Return the original if we can't parse it
			return rawDate
		}
	}

	// Format the date in a more friendly way
	return t.Format("January 2, 2006 15:04")
}

// FormatExifValue formats EXIF values from arrays to readable strings
func FormatExifValue(value [2]int) (string, error) {
	num := value[0]
	denom := value[1]

	if denom == 0 {
		return "", errors.New("invalid EXIF value numbers")
	}

	// Convert to float for proper division
	result := float64(num) / float64(denom)

	// Format with 2 decimal places
	formatted := fmt.Sprintf("%.2f", result)

	// Trim trailing zeros and decimal point if needed
	formatted = strings.TrimRight(formatted, "0")
	formatted = strings.TrimRight(formatted, ".")

	return formatted, nil
}

// GenerateStaticSite generates the static website from the Lightroom API data
func (c *APIClient) GenerateStaticSite() error {
	outputDir := c.config.OutputDir
	imagesDir := filepath.Join(outputDir, "images")
	staticDir := filepath.Join(outputDir, "static")

	// Create output directories
	for _, dir := range []string{outputDir, imagesDir, staticDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("creating directory %s: %w", dir, err)
		}
	}

	// Get catalog ID
	catalogID, err := c.GetCatalogID()
	if err != nil {
		return err
	}
	log.Printf("Using catalog ID: %s", catalogID)

	// Get albums
	albumsResponse, err := c.GetAlbums(catalogID)
	if err != nil {
		return err
	}
	log.Printf("Found %d resources in the albums response", len(albumsResponse.Resources))

	// Create site data for template
	siteData := SiteData{
		Title:  c.config.SiteTitle,
		Albums: []AlbumData{},
	}

	// Process each album
	for _, album := range albumsResponse.Resources {
		// Skip any non-collection subtypes
		if album.Subtype != "collection" {
			continue
		}

		log.Printf("Processing album: %s (%s)", album.Payload.Name, album.ID)

		// Create album directory
		albumDir := filepath.Join(imagesDir, album.ID)
		if err := os.MkdirAll(albumDir, 0755); err != nil {
			log.Printf("Failed to create album directory: %v", err)
			continue
		}

		// Get album assets first to check if it has photos
		assetsResponse, err := c.GetAssets(catalogID, album.ID)
		if err != nil {
			log.Printf("Error getting assets: %v", err)
			continue
		}
		log.Printf("Found %d assets in album %s", len(assetsResponse.Resources), album.ID)

		// Skip albums with no images
		if len(assetsResponse.Resources) == 0 {
			log.Printf("Skipping album %s because it has no images", album.ID)
			continue
		}

		albumData := AlbumData{
			ID:     album.ID,
			Name:   album.Payload.Name,
			Photos: []Photo{},
		}

		// Process all assets
		var firstImageURL string
		for i, albumAsset := range assetsResponse.Resources {
			asset := albumAsset.Asset

			// Only process image assets
			if asset.Subtype != "image" {
				continue
			}

			// Check if we have a 1280 rendition link
			renderLink, hasRendition := asset.Links["/rels/rendition_type/1280"]
			if !hasRendition {
				log.Printf("Asset %s doesn't have a 1280 rendition", asset.ID)
				continue
			}

			// Format EXIF data for display
			var aperture, shutterSpeed, focalLength string

			if asset.Payload.XMP.EXIF.FNumber != [2]int{} {
				if formatted, err := FormatExifValue(asset.Payload.XMP.EXIF.FNumber); err == nil {
					aperture = fmt.Sprintf("f/%s", formatted)
				} else {
					panic(err)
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
				} else {
					panic(err)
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

			// Skip downloading for every asset if not in download all mode
			if !c.config.DownloadAll && i > 20 {
				log.Printf("Skipping further downloads for album %s (use -download-all to download all)", album.ID)
				break
			}

			// Download image rendition
			imageURL := fmt.Sprintf("%s%s", assetsResponse.Base, renderLink.Href)
			imagePath := filepath.Join(albumDir, fmt.Sprintf("%s.jpg", asset.ID))

			log.Printf("Processing image %d/%d for album %s", i+1, len(assetsResponse.Resources), album.ID)
			downloaded, err := c.DownloadImage(imageURL, imagePath)
			if err != nil {
				log.Printf("Failed to download image: %v", err)
				continue
			}

			if downloaded {
				log.Printf("Downloaded new image: %s", imagePath)
			} else {
				log.Printf("Using existing image: %s", imagePath)
			}

			photo.ImageURL = fmt.Sprintf("images/%s/%s.jpg", album.ID, asset.ID)

			// Store the first valid image URL for potential cover usage
			if i == 0 {
				firstImageURL = photo.ImageURL
			}

			// Download thumbnail
			thumbLink, hasThumb := asset.Links["/rels/rendition_type/thumbnail2x"]
			if hasThumb {
				thumbURL := fmt.Sprintf("%s%s", assetsResponse.Base, thumbLink.Href)
				thumbPath := filepath.Join(albumDir, fmt.Sprintf("thumb_%s.jpg", asset.ID))

				downloaded, err := c.DownloadImage(thumbURL, thumbPath)
				if err != nil {
					log.Printf("Failed to download thumbnail: %v", err)
					photo.ThumbnailURL = photo.ImageURL
				} else {
					if downloaded {
						log.Printf("Downloaded new thumbnail: %s", thumbPath)
					} else {
						log.Printf("Using existing thumbnail: %s", thumbPath)
					}
					photo.ThumbnailURL = fmt.Sprintf("images/%s/thumb_%s.jpg", album.ID, asset.ID)
				}
			} else {
				photo.ThumbnailURL = photo.ImageURL
			}

			albumData.Photos = append(albumData.Photos, photo)
		}

		// If we have images, now handle the cover image
		if len(albumData.Photos) > 0 {
			// Download cover image if available
			coverLink, hasCover := album.Links["/rels/rendition_type/1280"]
			if album.Payload.Cover != nil && hasCover {
				coverURL := fmt.Sprintf("%s%s", albumsResponse.Base, coverLink.Href)
				coverPath := filepath.Join(imagesDir, fmt.Sprintf("cover_%s.jpg", album.ID))

				log.Printf("Downloading cover image for album %s", album.ID)
				if _, err := c.DownloadImage(coverURL, coverPath); err != nil {
					log.Printf("Failed to download cover image, using first image instead: %v", err)
					albumData.CoverImageURL = firstImageURL
				} else {
					albumData.CoverImageURL = fmt.Sprintf("images/cover_%s.jpg", album.ID)
				}
			} else {
				// No cover image, use the first image
				log.Printf("No cover image for album %s, using first image instead", album.ID)
				albumData.CoverImageURL = firstImageURL
			}

			siteData.Albums = append(siteData.Albums, albumData)
		}
	}

	// Generate HTML, CSS, and JavaScript files
	if err := generateHTML(outputDir, siteData); err != nil {
		return fmt.Errorf("generating HTML: %w", err)
	}

	log.Println("✅ Static site generated successfully in:", outputDir)
	return nil
}

func generateHTML(outputDir string, siteData SiteData) error {
	// Write CSS and JS files
	staticDir := filepath.Join(outputDir, "static")
	files := []string{"main.css", "lightbox.css", "main.js"}

	for _, fileName := range files {
		context, err := os.ReadFile(filepath.Join("internal", "view", fileName))
		if err != nil {
			return fmt.Errorf("reading file %s: %w", fileName, err)
		}

		if err := os.WriteFile(filepath.Join(staticDir, fileName), context, 0644); err != nil {
			return fmt.Errorf("writing file %s: %w", fileName, err)
		}
	}

	// Generate index.html
	indexFile, err := os.Create(filepath.Join(outputDir, "index.html"))
	if err != nil {
		return fmt.Errorf("creating index.html: %w", err)
	}
	defer indexFile.Close()

	if err := view.Index.Execute(indexFile, siteData); err != nil {
		return fmt.Errorf("executing index template: %w", err)
	}

	// Generate album pages
	for _, album := range siteData.Albums {
		albumFileName := fmt.Sprintf("album_%s.html", album.ID)
		albumFile, err := os.Create(filepath.Join(outputDir, albumFileName))
		if err != nil {
			return fmt.Errorf("creating album file %s: %w", albumFileName, err)
		}

		data := struct {
			AlbumData
			SiteTitle string
		}{
			AlbumData: album,
			SiteTitle: siteData.Title,
		}

		if err := view.Album.Execute(albumFile, data); err != nil {
			albumFile.Close()
			return fmt.Errorf("executing album template for %s: %w", album.Name, err)
		}

		albumFile.Close()
	}

	// Generate about page
	aboutFile, err := os.Create(filepath.Join(outputDir, "about.html"))
	if err != nil {
		return fmt.Errorf("creating about.html: %w", err)
	}
	defer aboutFile.Close()

	if err := view.About.Execute(aboutFile, siteData); err != nil {
		return fmt.Errorf("executing about template: %w", err)
	}

	// Generate contact page
	contactFile, err := os.Create(filepath.Join(outputDir, "contact.html"))
	if err != nil {
		return fmt.Errorf("creating contact.html: %w", err)
	}
	defer contactFile.Close()

	if err := view.Contact.Execute(contactFile, siteData); err != nil {
		return fmt.Errorf("executing contact template: %w", err)
	}

	return nil
}

func main() {
	// Parse command-line flags
	apiKey := flag.String("api-key", "", "Lightroom API key")
	bearerToken := flag.String("token", "", "Bearer token for authorization")
	outputDir := flag.String("output-dir", "site", "Output directory for the static site")
	catalogID := flag.String("catalog-id", "", "Lightroom catalog ID (optional)")
	siteTitle := flag.String("title", "Photography Portfolio", "Title of the website")
	downloadAll := flag.Bool("download-all", false, "Download all images (by default, only the first 20 per album are downloaded)")
	forceRedownload := flag.Bool("force-redownload", false, "Force redownload all images even if they already exist")

	flag.Parse()

	if *apiKey == "" {
		log.Fatal("API key is required. Use -api-key flag.")
	}

	if *bearerToken == "" {
		log.Fatal("Bearer token is required. Use -token flag.")
	}

	// Create config
	config := Config{
		APIKey:          *apiKey,
		BearerToken:     *bearerToken,
		OutputDir:       *outputDir,
		CatalogID:       *catalogID,
		SiteTitle:       *siteTitle,
		DownloadAll:     *downloadAll,
		ForceRedownload: *forceRedownload,
	}

	// Create API client
	client := NewAPIClient(config)

	// Generate static site
	if err := client.GenerateStaticSite(); err != nil {
		log.Fatalf("Error generating static site: %v", err)
	}
}
