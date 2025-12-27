package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	internal "snippetbox.lowsound.dev/internal"
	"snippetbox.lowsound.dev/models"
)

func HomeHandler(app *internal.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		snippets, err := app.Snippets.Latest(context.Background())

		if err != nil {
			app.ServerError(w, r, err)
			return
		}

		data := app.NewTemplateData(r)
		data.Snippets = snippets

		app.Render(w, r, http.StatusOK, "home.gotmpl", data)
	}
}

func ViewHandler(app *internal.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 1 {
			http.NotFound(w, r)
			return
		}

		snippet, err := app.Snippets.Get(id, context.Background())
		data := app.NewTemplateData(r)
		data.Snippet = snippet
		if err != nil {
			if errors.Is(err, models.ErrNoRecord) {
				http.NotFound(w, r)
			} else {
				app.ServerError(w, r, err)
			}
			return
		}

		app.Render(w, r, http.StatusOK, "view.gotmpl", data)
	}
}
func CreateHandler(app *internal.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Display a form for creating a new snippet..."))
	}
}

func CreatePostHandler(app *internal.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		title := "O snail"
		content := "O snail\nClimb Mount Fuji,\nBut slowly, slowly!\n\n– Kobayashi Issa"
		expires := 7

		id, err := app.Snippets.Insert(context.Background(), title, content, expires)
		if err != nil {
			app.ServerError(w, r, err)
			return
		}

		// Redirect the user to the relevant page for the snippet.
		http.Redirect(w, r, fmt.Sprintf("/snippet/view/%d", id), http.StatusSeeOther)
	}
}
