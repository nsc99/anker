package exporter

import (
	"embed"
	"net/http"
)

// The study panel is a static page that reads /activity relative to its own
// URL, so it works at the service root and behind a path prefix.
//
//go:embed web/study.html web/study.css web/study.mjs
var web embed.FS

var studyFiles = map[string]struct{ file, contentType string }{
	"/{$}":       {"web/study.html", "text/html; charset=utf-8"},
	"/study.css": {"web/study.css", "text/css; charset=utf-8"},
	"/study.mjs": {"web/study.mjs", "text/javascript; charset=utf-8"},
}

func registerStudyPanel(mux *http.ServeMux) {
	for path, asset := range studyFiles {
		body, err := web.ReadFile(asset.file)
		if err != nil {
			panic(err)
		}
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", asset.contentType)
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Write(body)
		})
	}
}
