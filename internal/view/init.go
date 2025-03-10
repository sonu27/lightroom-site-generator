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
	// Create a template set with the base template
	templates := template.Must(template.ParseFS(templatesFS, "base.gohtml"))

	// Clone the base template for index and album
	Index = template.Must(templates.Clone())
	Album = template.Must(templates.Clone())

	// Parse the child templates
	template.Must(Index.ParseFS(templatesFS, "index.gohtml"))
	template.Must(Album.ParseFS(templatesFS, "album.gohtml"))
}
