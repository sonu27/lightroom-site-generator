package lightroom

import (
	"encoding/json"
	"fmt"
)

func (c *Client) GetCatalogID() (string, error) {
	if c.config.CatalogID != "" {
		return c.config.CatalogID, nil
	}

	catalogURL := fmt.Sprintf("%s/catalog", c.config.BaseURL)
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
