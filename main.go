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
	"text/template"
	"time"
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
	cssDir := filepath.Join(outputDir, "css")
	jsDir := filepath.Join(outputDir, "js")

	// Create output directories
	for _, dir := range []string{outputDir, imagesDir, cssDir, jsDir} {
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
	// Create templates
	indexTemplate := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{ .Title }} - Photography Portfolio</title>
    <link rel="stylesheet" href="css/main.css">
    <link rel="preconnect" href="https://fonts.googleapis.com">
    <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
    <link href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&display=swap" rel="stylesheet">
</head>
<body>
    <header>
        <div class="container">
            <h1>{{ .Title }}</h1>
            <nav>
                <ul>
                    <li><a href="index.html" class="active">Home</a></li>
                    <li><a href="#albums">Albums</a></li>
                    <li><a href="#about">About</a></li>
                </ul>
            </nav>
        </div>
    </header>

    <div class="hero" style="background-image: url('{{ if gt (len .Albums) 0 }}{{ with (index .Albums 0) }}{{ if .CoverImageURL }}{{ .CoverImageURL }}{{ end }}{{ end }}{{ end }}');">
        <div class="hero-content">
            <h2>Photography Portfolio</h2>
            <p>A collection of moments captured through the lens</p>
        </div>
    </div>

    <main class="container">
        <section id="albums">
            <h2 class="section-title">Albums</h2>
            <div class="albums-grid">
                {{ range .Albums }}
                <div class="album-card">
                    <a href="album_{{ .ID }}.html">
                        <div class="album-card-image">
                            {{ if .CoverImageURL }}
                            <img src="{{ .CoverImageURL }}" alt="{{ .Name }}">
                            {{ else }}
                            <div class="placeholder-image">{{ .Name }}</div>
                            {{ end }}
                        </div>
                        <div class="album-card-content">
                            <h3>{{ .Name }}</h3>
                            <p>{{ len .Photos }} photos</p>
                        </div>
                    </a>
                </div>
                {{ end }}
            </div>
        </section>

        <section id="about" style="margin-top: 4rem; text-align: center; max-width: 800px; margin-left: auto; margin-right: auto;">
            <h2 class="section-title">About</h2>
            <p style="margin-bottom: 2rem;">
                This portfolio showcases a collection of photographs captured across various locations and moments. 
                Each image tells a story and represents a unique perspective of the world around us.
            </p>
            <p>
                Browse through the albums to explore different themes and subjects, from landscapes and architecture 
                to portraits and more.
            </p>
        </section>
    </main>

    <footer>
        <div class="container">
            <p>&copy; {{ .Title }} - All rights reserved. Created with Lightroom API Static Site Generator.</p>
        </div>
    </footer>

    <script src="js/main.js"></script>
</body>
</html>`

	albumTemplate := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{ .Name }} - {{ $.SiteTitle }}</title>
    <link rel="stylesheet" href="css/main.css">
    <link rel="stylesheet" href="css/lightbox.css">
    <link rel="preconnect" href="https://fonts.googleapis.com">
    <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
    <link href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&display=swap" rel="stylesheet">
</head>
<body>
    <header>
        <div class="container">
            <h1>{{ $.SiteTitle }}</h1>
            <nav>
                <ul>
                    <li><a href="index.html">Home</a></li>
                    <li><a href="index.html#albums">Albums</a></li>
                    <li><a href="index.html#about">About</a></li>
                </ul>
            </nav>
        </div>
    </header>

    <div class="hero" style="background-image: url('{{ .CoverImageURL }}');">
        <div class="hero-content">
            <h2>{{ .Name }}</h2>
            <p>{{ len .Photos }} photographs</p>
        </div>
    </div>

    <main class="container">
        <div class="photo-grid">
            {{ range $index, $photo := .Photos }}
            <div class="photo-card" data-index="{{ $index }}">
                <div class="photo-card-image">
                    <img src="{{ $photo.ThumbnailURL }}" alt="{{ if $photo.Title }}{{ $photo.Title }}{{ else }}Photo {{ $index }}{{ end }}" loading="lazy" class="gallery-img">
                </div>
                <div class="photo-info">
                    {{ if $photo.Title }}
                    <h3>{{ $photo.Title }}</h3>
                    {{ end }}
                    {{ if $photo.CaptureDate }}
                    <div class="date">
                        {{ $photo.CaptureDate }}
                    </div>
                    {{ end }}
                    {{ if $photo.Location }}
                    <div class="location">
                        <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                            <path d="M12 2a6 6 0 0 0-6 6c0 4 6 10 6 10s6-6 6-10a6 6 0 0 0-6-6z"></path>
                            <circle cx="12" cy="8" r="2"></circle>
                        </svg>
                        {{ if $photo.Location.City }}{{ $photo.Location.City }}, {{ end }}
                        {{ if $photo.Location.Country }}{{ $photo.Location.Country }}{{ end }}
                    </div>
                    {{ end }}
                    <div class="exif-data">
                        {{ if $photo.Camera }}<span>{{ $photo.Camera }}</span>{{ end }}
                        {{ if $photo.Aperture }}<span>{{ $photo.Aperture }}</span>{{ end }}
                        {{ if $photo.ShutterSpeed }}<span>{{ $photo.ShutterSpeed }}</span>{{ end }}
                        {{ if $photo.ISO }}<span>ISO {{ $photo.ISO }}</span>{{ end }}
                        {{ if $photo.FocalLength }}<span>{{ $photo.FocalLength }}</span>{{ end }}
                    </div>
                </div>
            </div>
            {{ end }}
        </div>
    </main>

    <div class="lightbox">
        <button class="lightbox-close">&times;</button>
        <div class="lightbox-content">
            <div class="lightbox-image-container">
                <img src="" alt="" class="lightbox-img">
            </div>
            <div class="lightbox-details">
                <div class="lightbox-caption"></div>
                <div class="lightbox-date"></div>
                <div class="lightbox-location"></div>
                <div class="lightbox-metadata"></div>
                <div class="lightbox-copyright"></div>
            </div>
        </div>
        <button class="lightbox-prev">
            <svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <polyline points="15 18 9 12 15 6"></polyline>
            </svg>
        </button>
        <button class="lightbox-next">
            <svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <polyline points="9 18 15 12 9 6"></polyline>
            </svg>
        </button>
    </div>

    <footer>
        <div class="container">
            <p>&copy; {{ $.SiteTitle }} - All rights reserved. Created with Lightroom API Static Site Generator.</p>
        </div>
    </footer>

    <script>
    // Photo gallery data
    const galleryData = [
        {{ range $index, $photo := .Photos }}
        {
            id: "{{ $photo.ID }}",
            title: "{{ $photo.Title }}",
            imageUrl: "{{ $photo.ImageURL }}",
            captureDate: "{{ $photo.CaptureDate }}",
            location: {{ if $photo.Location }}{ 
                city: "{{ $photo.Location.City }}", 
                country: "{{ $photo.Location.Country }}"
            }{{ else }}null{{ end }},
            camera: "{{ $photo.Camera }}",
            lens: "{{ $photo.Lens }}",
            iso: {{ $photo.ISO }},
            aperture: "{{ $photo.Aperture }}",
            shutterSpeed: "{{ $photo.ShutterSpeed }}",
            focalLength: "{{ $photo.FocalLength }}",
            copyright: "{{ $photo.Copyright }}"
        }{{ if lt $index (subtract (len $.Photos) 1) }},{{ end }}
        {{ end }}
    ];
    </script>
    <script src="js/main.js"></script>
</body>
</html>`

	// Write CSS files
	cssDir := filepath.Join(outputDir, "css")
	cssFiles := map[string]string{
		"main.css": `
* {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
}

:root {
    --primary-color: #111;
    --text-color: #333;
    --background-color: #f9f9f9;
    --card-color: #fff;
    --accent-color: #4a6b85;
    --border-radius: 8px;
    --shadow: 0 2px 15px rgba(0, 0, 0, 0.1);
    --hover-shadow: 0 5px 20px rgba(0, 0, 0, 0.15);
}

body {
    font-family: 'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, 'Open Sans', 'Helvetica Neue', sans-serif;
    line-height: 1.6;
    color: var(--text-color);
    background-color: var(--background-color);
}

.container {
    max-width: 1400px;
    margin: 0 auto;
    padding: 0 20px;
}

header {
    background-color: var(--card-color);
    padding: 2rem 0;
    box-shadow: var(--shadow);
    position: sticky;
    top: 0;
    z-index: 10;
}

header .container {
    display: flex;
    justify-content: space-between;
    align-items: center;
}

header h1 {
    font-size: 1.8rem;
    font-weight: 600;
    letter-spacing: -0.5px;
}

nav ul {
    display: flex;
    list-style: none;
    gap: 1.5rem;
}

nav ul li a {
    text-decoration: none;
    color: var(--text-color);
    font-size: 1rem;
    font-weight: 500;
    transition: color 0.3s ease;
    padding: 0.5rem 0;
    border-bottom: 2px solid transparent;
}

nav ul li a:hover, nav ul li a.active {
    color: var(--accent-color);
    border-bottom: 2px solid var(--accent-color);
}

.hero {
    height: 60vh;
    min-height: 400px;
    background-color: #000;
    display: flex;
    align-items: center;
    justify-content: center;
    color: white;
    background-size: cover;
    background-position: center;
    position: relative;
}

.hero::before {
    content: '';
    position: absolute;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    background: rgba(0, 0, 0, 0.4);
}

.hero-content {
    position: relative;
    text-align: center;
    max-width: 800px;
    padding: 0 20px;
}

.hero h2 {
    font-size: 3rem;
    font-weight: 700;
    margin-bottom: 1rem;
    letter-spacing: -1px;
}

.hero p {
    font-size: 1.2rem;
    opacity: 0.9;
}

main {
    padding: 4rem 0;
}

.section-title {
    font-size: 2rem;
    font-weight: 600;
    margin-bottom: 2rem;
    text-align: center;
}

.albums-grid, .photo-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
    gap: 2rem;
    margin-top: 2rem;
}

.album-card {
    background: var(--card-color);
    border-radius: var(--border-radius);
    overflow: hidden;
    box-shadow: var(--shadow);
    transition: transform 0.3s ease, box-shadow 0.3s ease;
}

.album-card:hover {
    transform: translateY(-5px);
    box-shadow: var(--hover-shadow);
}

.album-card a {
    text-decoration: none;
    color: inherit;
}

.album-card-image {
    position: relative;
    height: 220px;
    overflow: hidden;
}

.album-card img, .placeholder-image {
    width: 100%;
    height: 100%;
    object-fit: cover;
    transition: transform 0.5s ease;
}

.album-card:hover img {
    transform: scale(1.05);
}

.placeholder-image {
    display: flex;
    align-items: center;
    justify-content: center;
    background-color: #eee;
    color: #aaa;
    font-size: 1.5rem;
}

.album-card-content {
    padding: 1.5rem;
}

.album-card h3 {
    font-size: 1.2rem;
    font-weight: 600;
    margin-bottom: 0.5rem;
}

.album-card p {
    color: #777;
    font-size: 0.9rem;
}

.photo-card {
    background: var(--card-color);
    border-radius: var(--border-radius);
    overflow: hidden;
    box-shadow: var(--shadow);
    transition: transform 0.3s ease;
}

.photo-card:hover {
    transform: translateY(-5px);
    box-shadow: var(--hover-shadow);
}

.photo-card-image {
    position: relative;
    height: 250px;
    overflow: hidden;
}

.photo-card img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    transition: transform 0.5s ease;
}

.photo-card:hover img {
    transform: scale(1.05);
}

.photo-info {
    padding: 1.5rem;
}

.photo-info h3 {
    font-size: 1.1rem;
    font-weight: 600;
    margin-bottom: 0.5rem;
}

.photo-info .date, .photo-info .location {
    color: #777;
    font-size: 0.9rem;
    margin-bottom: 0.5rem;
}

.photo-info .location {
    display: flex;
    align-items: center;
    gap: 0.25rem;
}

.photo-info .location svg {
    width: 16px;
    height: 16px;
}

.exif-data {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
    margin-top: 1rem;
    font-size: 0.8rem;
}

.exif-data span {
    background-color: #f0f0f0;
    padding: 0.3rem 0.6rem;
    border-radius: 50px;
}

footer {
    text-align: center;
    padding: 3rem 0;
    margin-top: 2rem;
    color: #777;
    background-color: var(--card-color);
    border-top: 1px solid #eee;
}

footer p {
    max-width: 600px;
    margin: 0 auto;
}

@media (max-width: 768px) {
    .albums-grid, .photo-grid {
        grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
    }
    
    header {
        padding: 1.5rem 0;
    }
    
    header h1 {
        font-size: 1.5rem;
    }
    
    nav ul {
        gap: 1rem;
        flex-wrap: wrap;
    }
    
    .hero h2 {
        font-size: 2.2rem;
    }
    
    .hero p {
        font-size: 1rem;
    }
}
`,
		"lightbox.css": `
.lightbox {
    position: fixed;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    background: rgba(0, 0, 0, 0.95);
    display: none;
    z-index: 1000;
    padding: 2rem;
    opacity: 0;
    transition: opacity 0.3s ease;
}

.lightbox.active {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    opacity: 1;
}

.lightbox-content {
    position: relative;
    display: flex;
    flex-direction: row;
    align-items: flex-start;
    justify-content: center;
    width: 100%;
    max-width: 1400px;
    max-height: 85vh;
    gap: 30px;
}

.lightbox-image-container {
    flex: 1;
    max-width: 70%;
    display: flex;
    justify-content: center;
    align-items: center;
}

.lightbox-img {
    max-width: 100%;
    max-height: 80vh;
    object-fit: contain;
    border-radius: 4px;
    box-shadow: 0 5px 30px rgba(0, 0, 0, 0.5);
    display: block;
}

.lightbox-details {
    flex: 0 0 25%;
    max-width: 350px;
    color: white;
    padding: 20px;
    display: flex;
    flex-direction: column;
    gap: 15px;
    overflow-y: auto;
    max-height: 80vh;
    background: rgba(0, 0, 0, 0.5);
    border-radius: 8px;
}

.lightbox-caption {
    font-size: 1.8rem;
    font-weight: 600;
    margin-bottom: 5px;
    line-height: 1.3;
}

.lightbox-date {
    font-size: 1rem;
    color: #ccc;
    margin-bottom: 10px;
}

.lightbox-location {
    font-size: 1rem;
    margin-bottom: 10px;
    display: flex;
    align-items: center;
    gap: 8px;
}

.lightbox-location svg {
    width: 18px;
    height: 18px;
}

.lightbox-metadata {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-top: 15px;
}

.lightbox-metadata span {
    background: rgba(255, 255, 255, 0.1);
    padding: 6px 12px;
    border-radius: 30px;
    font-size: 0.9rem;
}

.lightbox-copyright {
    font-size: 0.8rem;
    color: #aaa;
    margin-top: auto;
    padding-top: 15px;
    border-top: 1px solid rgba(255, 255, 255, 0.1);
}

.lightbox-close {
    position: absolute;
    top: 20px;
    right: 20px;
    background: rgba(0, 0, 0, 0.5);
    color: white;
    width: 40px;
    height: 40px;
    border-radius: 50%;
    border: none;
    font-size: 1.5rem;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: background 0.3s ease;
    z-index: 1001;
}

.lightbox-close:hover {
    background: rgba(0, 0, 0, 0.8);
}

.lightbox-prev, .lightbox-next {
    position: absolute;
    top: 50%;
    transform: translateY(-50%);
    background: rgba(0, 0, 0, 0.5);
    color: white;
    width: 50px;
    height: 50px;
    border-radius: 50%;
    border: none;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: background 0.3s ease;
    z-index: 1001;
}

.lightbox-prev {
    left: 20px;
}

.lightbox-next {
    right: 20px;
}

.lightbox-prev:hover, .lightbox-next:hover {
    background: rgba(0, 0, 0, 0.8);
}

@media (max-width: 992px) {
    .lightbox-content {
        flex-direction: column;
        align-items: center;
        gap: 20px;
    }
    
    .lightbox-image-container {
        max-width: 90%;
        margin-bottom: 0;
    }
    
    .lightbox-details {
        max-width: 90%;
        max-height: 30vh;
    }
    
    .lightbox-img {
        max-height: 50vh;
    }
}
`,
	}

	for fileName, content := range cssFiles {
		if err := os.WriteFile(filepath.Join(cssDir, fileName), []byte(content), 0644); err != nil {
			return fmt.Errorf("writing CSS file %s: %w", fileName, err)
		}
	}

	// Write JavaScript file
	jsDir := filepath.Join(outputDir, "js")
	jsContent := `
// Lightbox functionality
document.addEventListener('DOMContentLoaded', function() {
    const photoCards = document.querySelectorAll('.photo-card');
    const lightbox = document.querySelector('.lightbox');
    const lightboxImg = document.querySelector('.lightbox-img');
    const lightboxCaption = document.querySelector('.lightbox-caption');
    const lightboxDate = document.querySelector('.lightbox-date');
    const lightboxLocation = document.querySelector('.lightbox-location');
    const lightboxMetadata = document.querySelector('.lightbox-metadata');
    const lightboxCopyright = document.querySelector('.lightbox-copyright');
    const lightboxClose = document.querySelector('.lightbox-close');
    const lightboxPrev = document.querySelector('.lightbox-prev');
    const lightboxNext = document.querySelector('.lightbox-next');
    
    let currentIndex = 0;
    
    // Open lightbox when clicking on a photo card
    photoCards.forEach(card => {
        card.addEventListener('click', function() {
            currentIndex = parseInt(card.dataset.index);
            showLightboxImage(currentIndex);
            lightbox.classList.add('active');
            document.body.style.overflow = 'hidden';
        });
    });
    
    // Close lightbox
    lightboxClose.addEventListener('click', function() {
        lightbox.classList.remove('active');
        document.body.style.overflow = '';
    });
    
    // Next image
    lightboxNext.addEventListener('click', function() {
        currentIndex = (currentIndex + 1) % galleryData.length;
        showLightboxImage(currentIndex);
    });
    
    // Previous image
    lightboxPrev.addEventListener('click', function() {
        currentIndex = (currentIndex - 1 + galleryData.length) % galleryData.length;
        showLightboxImage(currentIndex);
    });
    
    // Close lightbox when clicking outside the image
    lightbox.addEventListener('click', function(e) {
        if (e.target === lightbox) {
            lightbox.classList.remove('active');
            document.body.style.overflow = '';
        }
    });
    
    // Keyboard navigation
    document.addEventListener('keydown', function(e) {
        if (!lightbox.classList.contains('active')) return;
        
        if (e.key === 'Escape') {
            lightbox.classList.remove('active');
            document.body.style.overflow = '';
        } else if (e.key === 'ArrowRight') {
            currentIndex = (currentIndex + 1) % galleryData.length;
            showLightboxImage(currentIndex);
        } else if (e.key === 'ArrowLeft') {
            currentIndex = (currentIndex - 1 + galleryData.length) % galleryData.length;
            showLightboxImage(currentIndex);
        }
    });
    
    // Function to display the current image in the lightbox
    function showLightboxImage(index) {
        const photo = galleryData[index];
        
        // Set image source
        lightboxImg.src = photo.imageUrl;
        lightboxImg.alt = photo.title || 'Photo ' + (index + 1);
        
        // Set title caption
        lightboxCaption.textContent = photo.title || '';
        
        // Set date
        if (photo.captureDate) {
            lightboxDate.textContent = photo.captureDate;
            lightboxDate.style.display = 'block';
        } else {
            lightboxDate.style.display = 'none';
        }
        
        // Set location
        if (photo.location && (photo.location.city || photo.location.country)) {
            let locationText = '';
            if (photo.location.city) locationText += photo.location.city;
            if (photo.location.city && photo.location.country) locationText += ', ';
            if (photo.location.country) locationText += photo.location.country;
            
            lightboxLocation.innerHTML = '<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 2a6 6 0 0 0-6 6c0 4 6 10 6 10s6-6 6-10a6 6 0 0 0-6-6z"></path><circle cx="12" cy="8" r="2"></circle></svg>' + locationText;
            lightboxLocation.style.display = 'flex';
        } else {
            lightboxLocation.style.display = 'none';
        }
        
        // Set metadata
        let metadataHTML = '';
        
        if (photo.camera) {
            metadataHTML += '<span>' + photo.camera + '</span>';
        }
        
        if (photo.lens) {
            metadataHTML += '<span>' + photo.lens + '</span>';
        }
        
        if (photo.aperture) {
            metadataHTML += '<span>' + photo.aperture + '</span>';
        }
        
        if (photo.shutterSpeed) {
            metadataHTML += '<span>' + photo.shutterSpeed + '</span>';
        }
        
        if (photo.iso) {
            metadataHTML += '<span>ISO ' + photo.iso + '</span>';
        }
        
        if (photo.focalLength) {
            metadataHTML += '<span>' + photo.focalLength + '</span>';
        }
        
        lightboxMetadata.innerHTML = metadataHTML;
        
        // Set copyright
        if (photo.copyright) {
            lightboxCopyright.textContent = photo.copyright;
            lightboxCopyright.style.display = 'block';
        } else {
            lightboxCopyright.style.display = 'none';
        }
    }
});
`

	if err := os.WriteFile(filepath.Join(jsDir, "main.js"), []byte(jsContent), 0644); err != nil {
		return fmt.Errorf("writing JavaScript file: %w", err)
	}

	// Parse templates
	tmplFuncs := template.FuncMap{
		"subtract": func(a, b int) int {
			return a - b
		},
	}

	indexTmpl, err := template.New("index").Funcs(tmplFuncs).Parse(indexTemplate)
	if err != nil {
		return fmt.Errorf("parsing index template: %w", err)
	}

	albumTmpl, err := template.New("album").Funcs(tmplFuncs).Parse(albumTemplate)
	if err != nil {
		return fmt.Errorf("parsing album template: %w", err)
	}

	// Generate index.html
	indexFile, err := os.Create(filepath.Join(outputDir, "index.html"))
	if err != nil {
		return fmt.Errorf("creating index.html: %w", err)
	}
	defer indexFile.Close()

	if err := indexTmpl.Execute(indexFile, siteData); err != nil {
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

		if err := albumTmpl.Execute(albumFile, data); err != nil {
			albumFile.Close()
			return fmt.Errorf("executing album template for %s: %w", album.Name, err)
		}

		albumFile.Close()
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
