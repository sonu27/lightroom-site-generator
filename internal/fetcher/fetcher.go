package fetcher

import (
	"encoding/json"
	"io"
	"log"
	"sort"
	"sync"
	"time"

	"lightroom-site/internal/lightroom"
)

type Data struct {
	CatalogID string  `json:"catalogId"`
	Albums    []Album `json:"albums"`
}

type Album struct {
	ID      string                 `json:"id"`
	Name    string                 `json:"name"`
	Created time.Time              `json:"created"`
	Updated time.Time              `json:"updated"`
	Subtype string                 `json:"subtype"`
	CoverID string                 `json:"coverId"`
	Assets  []lightroom.AlbumAsset `json:"assets"`
	Links   lightroom.HrefLinks    `json:"links"`
}

func GetData(api *lightroom.Client, w io.Writer) error {
	var d Data

	catalogID, err := api.GetCatalogID()
	if err != nil {
		return err
	}
	d.CatalogID = catalogID

	albumResp, err := api.GetAlbums(catalogID)
	if err != nil {
		return err
	}

	d.Albums = make([]Album, 0, len(albumResp.Resources))

	for _, album := range albumResp.Resources {
		a := Album{
			ID:      album.ID,
			Name:    album.Payload.Name,
			Created: album.Payload.UserCreated,
			Updated: album.Payload.UserUpdated,
			Subtype: album.Subtype,
			Links:   album.Links,
		}

		if album.Payload.Cover != nil {
			a.CoverID = album.Payload.Cover.ID
		}

		d.Albums = append(d.Albums, a)
	}

	// sort albums by name
	sort.Slice(d.Albums, func(i, j int) bool {
		return d.Albums[i].Name < d.Albums[j].Name
	})

	// for each album get asset data concurrently
	var wg sync.WaitGroup
	for i, a := range d.Albums {
		wg.Add(1)
		go func() {
			defer wg.Done()
			assetResp, err := api.GetAssets(catalogID, a.ID)
			if err != nil {
				log.Printf("failed to get assets for album %s: %v", a.ID, err)
				return
			}
			a.Assets = assetResp.Resources
			d.Albums[i] = a
		}()
	}
	wg.Wait()

	jsonData, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}

	_, err = w.Write(jsonData)
	if err != nil {
		return err
	}

	return nil
}
