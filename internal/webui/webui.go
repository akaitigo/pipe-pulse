// Package webui serves Pipe Pulse's dependency-free dashboard.
package webui

import (
	"bytes"
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"
)

//go:embed static/*
var staticFiles embed.FS

// Handler returns an HTTP handler for the embedded dashboard.
//
// The handler serves the application at / and its assets below /assets/. API
// routes should be registered on a more specific pattern before this handler
// is mounted at the root of an http.ServeMux.
func Handler() http.Handler {
	assets, err := fs.Sub(staticFiles, "static")
	if err != nil {
		panic("webui: embedded assets are unavailable: " + err.Error())
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		setSecurityHeaders(w.Header())

		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}

		fileName := ""
		switch {
		case r.URL.Path == "/" || r.URL.Path == "/index.html":
			fileName = "index.html"
			w.Header().Set("Cache-Control", "no-store")
		case strings.HasPrefix(r.URL.Path, "/assets/"):
			fileName = path.Clean(strings.TrimPrefix(r.URL.Path, "/assets/"))
			if fileName == "." || fileName == "" || strings.Contains(fileName, "/") {
				http.NotFound(w, r)
				return
			}
			// Asset names are stable, so browsers must revalidate them after a
			// rebuild instead of retaining an outdated script or stylesheet.
			w.Header().Set("Cache-Control", "public, max-age=0, must-revalidate")
		default:
			http.NotFound(w, r)
			return
		}

		contents, err := fs.ReadFile(assets, fileName)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		http.ServeContent(w, r, fileName, time.Time{}, bytes.NewReader(contents))
	})
}

func setSecurityHeaders(header http.Header) {
	header.Set("Content-Security-Policy", "default-src 'self'; base-uri 'none'; connect-src 'self'; font-src 'self'; form-action 'none'; frame-ancestors 'none'; img-src 'self' data:; object-src 'none'; script-src 'self'; style-src 'self'")
	header.Set("Referrer-Policy", "no-referrer")
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("X-Frame-Options", "DENY")
}
