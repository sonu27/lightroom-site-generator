package generator

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"lightroom-site/internal/view"
)

// CopyDir copies a whole directory recursively
func CopyDir(dst string, src string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}

		dstPath := filepath.Join(dst, relPath)

		if info.IsDir() {
			return os.MkdirAll(dstPath, info.Mode())
		}

		return copyFile(dstPath, path, info)
	})
}

// copyFile copies a single file from src to dst
func copyFile(dst string, src string, info os.FileInfo) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	dstFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	if _, err := io.Copy(dstFile, srcFile); err != nil {
		return err
	}

	return os.Chmod(dst, info.Mode())
}

// GenerateHTML generates all HTML, CSS, and JS files for the static site
func GenerateHTML(outputDir string, siteData SiteData) error {
	// Copy CSS and JS files from view to the output static directory
	staticDir := filepath.Join(outputDir, "static")

	if err := CopyDir(staticDir, filepath.Join("internal", "view", "static")); err != nil {
		return fmt.Errorf("copying static files: %w", err)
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

	// Generate albums.html
	albumsFile, err := os.Create(filepath.Join(outputDir, "albums.html"))
	if err != nil {
		return fmt.Errorf("creating albums.html: %w", err)
	}
	defer albumsFile.Close()

	// Add current page info to site data for navigation
	albumsData := struct {
		SiteData
		CurrentPage    string
		CurrentAlbumID string
	}{
		SiteData:       siteData,
		CurrentPage:    "albums",
		CurrentAlbumID: "",
	}

	if err := view.Albums.Execute(albumsFile, albumsData); err != nil {
		return fmt.Errorf("executing albums template: %w", err)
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
