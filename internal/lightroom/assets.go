package lightroom

import (
	"encoding/json"
	"fmt"
)

func (c *Client) GetAssets(catalogID, albumID string) (AssetsResponse, error) {
	assetsURL := fmt.Sprintf("%s/catalogs/%s/albums/%s/assets?embed=asset&limit=500", baseURL, catalogID, albumID)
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
