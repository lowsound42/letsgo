package main

import (
	"net/http"

	"github.com/justinas/alice"
	"snippetbox.lowsound.dev/internal"
)

func Router(app *internal.Application) func() http.Handler {
	return func() http.Handler {
		logMiddleware := LogRequest(app)
		panicRecovery := RecoverPanic(app)
		mux := http.NewServeMux()
		fileServer := http.FileServer(http.Dir("./ui/static/"))

		mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))
		mux.HandleFunc("GET /{$}", HomeHandler(app))
		mux.HandleFunc("GET /snippet/view/{id}", ViewHandler(app))
		mux.HandleFunc("GET /snippet/create", CreateHandler(app))
		mux.HandleFunc("POST /snippet/create", CreatePostHandler(app))
		standard := alice.New(panicRecovery, logMiddleware, commonHeaders)

		return standard.Then(mux)
	}

}
