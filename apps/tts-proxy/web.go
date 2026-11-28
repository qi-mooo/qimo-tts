package main

import (
	"embed"
	"io/fs"
	"net/http"
)

// The checked-in bundle keeps go build/go run and binary-only deployments working.
// Regenerate it with: cd web && npm ci && npm run build
//
//go:embed web/dist
var webFiles embed.FS

//go:embed web/dist/index.html
var webIndex []byte

func showWeb(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Write(webIndex)
}

func registerWebRoutes(mux *http.ServeMux) {
	assets, err := fs.Sub(webFiles, "web/dist")
	if err != nil {
		panic(err)
	}
	files := http.FileServer(http.FS(assets))
	mux.Handle("/assets/", files)
	mux.Handle("/favicon.svg", files)
	mux.HandleFunc("/docs", func(w http.ResponseWriter, r *http.Request) {
		showWeb(w)
	})
}
