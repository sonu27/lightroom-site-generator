package generator

import (
	"fmt"
	"os"
	"path/filepath"

	"lightroom-site/internal/view"
)

// GenerateHTML generates all HTML, CSS, and JS files for the static site
func GenerateHTML(outputDir string, siteData SiteData) error {
	// Copy CSS and JS files from view to output static directory
	staticDir := filepath.Join(outputDir, "static")
	files := []string{"main.css", "lightbox.css", "main.js"}

	for _, fileName := range files {
		content, err := os.ReadFile(filepath.Join("internal", "view", fileName))
		if err != nil {
			return fmt.Errorf("reading file %s: %w", fileName, err)
		}

		if err := os.WriteFile(filepath.Join(staticDir, fileName), content, 0644); err != nil {
			return fmt.Errorf("writing file %s: %w", fileName, err)
		}
	}

	// Generate index.html
	indexFile, err := os.Create(filepath.Join(outputDir, "index.html"))
	if err != nil {
		return fmt.Errorf("creating index.html: %w", err)
	}
	defer indexFile.Close()

	// Add current page info to site data for navigation
	indexData := struct {
		SiteData
		CurrentPage    string
		CurrentAlbumID string
	}{
		SiteData:       siteData,
		CurrentPage:    "index",
		CurrentAlbumID: "",
	}

	if err := view.Index.Execute(indexFile, indexData); err != nil {
		return fmt.Errorf("executing index template: %w", err)
	}

	// Generate album pages
	for _, album := range siteData.Albums {
		albumFileName := fmt.Sprintf("%s.html", album.URL)
		albumFile, err := os.Create(filepath.Join(outputDir, albumFileName))
		if err != nil {
			return fmt.Errorf("creating album file %s: %w", albumFileName, err)
		}

		data := struct {
			AlbumData
			Albums         []AlbumData
			SiteTitle      string
			CurrentPage    string
			CurrentAlbumID string
		}{
			AlbumData:      album,
			Albums:         siteData.Albums,
			SiteTitle:      siteData.Title,
			CurrentPage:    "album",
			CurrentAlbumID: album.ID,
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

	aboutData := struct {
		SiteData
		CurrentPage    string
		CurrentAlbumID string
	}{
		SiteData:       siteData,
		CurrentPage:    "about",
		CurrentAlbumID: "",
	}

	if err := view.About.Execute(aboutFile, aboutData); err != nil {
		return fmt.Errorf("executing about template: %w", err)
	}

	// Generate contact page
	contactFile, err := os.Create(filepath.Join(outputDir, "contact.html"))
	if err != nil {
		return fmt.Errorf("creating contact.html: %w", err)
	}
	defer contactFile.Close()

	contactData := struct {
		SiteData
		CurrentPage    string
		CurrentAlbumID string
	}{
		SiteData:       siteData,
		CurrentPage:    "contact",
		CurrentAlbumID: "",
	}

	if err := view.Contact.Execute(contactFile, contactData); err != nil {
		return fmt.Errorf("executing contact template: %w", err)
	}

	return nil
}
