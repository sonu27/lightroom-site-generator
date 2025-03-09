package view

import (
	"embed"
	"text/template"
)

//go:embed *
var templatesFS embed.FS

var (
	Index *template.Template
	Album *template.Template
)

func init() {
	Index = template.Must(template.ParseFS(templatesFS, "index.gohtml"))
	Album = template.Must(template.ParseFS(templatesFS, "album.gohtml"))
}
