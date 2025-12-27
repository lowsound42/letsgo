package main

import (
	"fmt"
	"net/http"

	"snippetbox.lowsound.dev/internal"
)

func commonHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy",
			"default-src 'self'; style-src 'self' fonts.googleapis.com; font-src fonts.gstatic.com")

		w.Header().Set("Referrer-Policy", "origin-when-cross-origin")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "deny")
		w.Header().Set("X-XSS-Protection", "0")

		w.Header().Set("Server", "Go")

		next.ServeHTTP(w, r)
	})
}

func LogRequest(app *internal.Application) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var (
				ip     = r.RemoteAddr
				proto  = r.Proto
				method = r.Method
				uri    = r.URL.RequestURI()
			)

			app.Logger.Info("received request", "ip", ip, "proto", proto, "method", method, "uri", uri)

			next.ServeHTTP(w, r)
		})
	}
}

func RecoverPanic(app *internal.Application) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Create a deferred function (which will always be run in the event
			// of a panic).
			defer func() {
				// Use the built-in recover() function to check if a panic occurred.
				// If a panic did happen, recover() will return the panic value. If
				// a panic didn't happen, it will return nil.
				pv := recover()

				// If a panic did happen...
				if pv != nil {
					// Set a "Connection: close" header on the response.
					w.Header().Set("Connection", "close")
					// Call the app.serverError helper method to return a 500
					// Internal Server response.
					app.ServerError(w, r, fmt.Errorf("%v", pv))
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}
