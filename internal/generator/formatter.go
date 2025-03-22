package generator

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// FormatCaptureDate formats raw capture date string into a more readable format
func FormatCaptureDate(rawDate string) string {
	if rawDate == "" {
		return ""
	}

	// Try to parse the date string (typically ISO 8601 format)
	t, err := time.Parse(time.RFC3339, rawDate)
	if err != nil {
		// Try an alternative format if standard RFC3339 fails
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
		return "", errors.New("invalid EXIF value: denominator is zero")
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

// FormatAlbumName formats album name for use in URLs
func FormatAlbumName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.ToLower(name)
	name = strings.ReplaceAll(name, " ", "-")

	// Remove special characters
	name = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			return r
		}
		return -1
	}, name)

	return name
}
