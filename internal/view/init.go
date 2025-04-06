package view

import (
	"embed"
	"text/template"
)

//go:embed *
var templatesFS embed.FS

var (
	Index   *template.Template
	Albums  *template.Template
	Album   *template.Template
	About   *template.Template
	Contact *template.Template
)

func init() {
	// Create a template set with the base template
	templates := template.Must(template.ParseFS(templatesFS, "base.gohtml"))

	// Clone the base template for all pages
	Index = template.Must(templates.Clone())
	Albums = template.Must(templates.Clone())
	Album = template.Must(templates.Clone())
	About = template.Must(templates.Clone())
	Contact = template.Must(templates.Clone())

	// Parse the child templates
	template.Must(Index.ParseFS(templatesFS, "index.gohtml"))
	template.Must(Albums.ParseFS(templatesFS, "albums.gohtml"))
	template.Must(Album.ParseFS(templatesFS, "album.gohtml"))
	template.Must(About.ParseFS(templatesFS, "about.gohtml"))
	template.Must(Contact.ParseFS(templatesFS, "contact.gohtml"))
}
