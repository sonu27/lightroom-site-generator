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
	CatalogID string                          `json:"catalogId"`
	Albums    []Album                         `json:"albums"`
	Assets    map[string]lightroom.AlbumAsset `json:"assets"`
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
	Sort    string                 `json:"sort"`
}

func GetData(api *lightroom.Client, w io.Writer) error {
	catalogID, err := api.GetCatalogID()
	if err != nil {
		return err
	}

	albumResp, err := api.GetAlbums(catalogID)
	if err != nil {
		return err
	}

	d := Data{
		CatalogID: catalogID,
		Albums:    make([]Album, 0, len(albumResp.Resources)),
		Assets:    make(map[string]lightroom.AlbumAsset),
	}

	for _, album := range albumResp.Resources {
		a := Album{
			ID:      album.ID,
			Name:    album.Payload.Name,
			Created: album.Payload.UserCreated,
			Updated: album.Payload.UserUpdated,
			Subtype: album.Subtype,
			Links:   album.Links,
			Sort:    album.Payload.AssetSortOrder,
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

	for i := range d.Albums {
		for _, v := range d.Albums[i].Assets {
			d.Assets[v.Asset.ID] = v
		}

		// sort assets
		switch d.Albums[i].Sort {
		case "customAsc", "customDesc":
			sort.Slice(d.Albums[i].Assets, func(j, k int) bool {
				return d.Albums[i].Assets[j].Payload.Order < d.Albums[i].Assets[k].Payload.Order
			})
		case "captureDateAsc", "captureDateDesc":
			sort.Slice(d.Albums[i].Assets, func(j, k int) bool {
				a := fixDate(d.Albums[i].Assets[j].Asset.Payload.CaptureDate)
				b := fixDate(d.Albums[i].Assets[k].Asset.Payload.CaptureDate)
				return a.After(b)
			})
		}
	}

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

func fixDate(dt string) time.Time {
	if dt == "" {
		return time.Time{}
	}

	t, err := time.Parse(time.RFC3339, dt)
	if err != nil {
		t, err = time.Parse("2006-01-02T15:04:05", dt)
		if err != nil {
			return time.Time{}
		}
	}

	return t
}
