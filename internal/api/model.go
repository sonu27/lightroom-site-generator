package api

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
