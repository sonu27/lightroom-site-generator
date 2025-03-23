package lightroom

import (
	"encoding/json"
	"fmt"
)

func (c *Client) GetAlbums(catalogID string) (AlbumsResponse, error) {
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
