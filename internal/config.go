package internal

import (
	"html/template"
	"log/slog"

	model "snippetbox.lowsound.dev/models"
)

type Application struct {
	Logger        *slog.Logger
	Snippets      *model.SnippetModel
	TemplateCache map[string]*template.Template
}
