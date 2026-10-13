package web

import (
	"embed"
	"html/template"
	"log/slog"
	"net/http"
)

//go:embed all:assets/dist
var assets embed.FS

//go:embed index.gohtml
var indexSource string

var index = template.Must(template.New("index").Parse(indexSource))

type page struct {
	Title string
	Start int
}

func Mount(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := index.Execute(w, page{Title: "demo", Start: 0}); err != nil {
			slog.Error("render index", "err", err)
		}
	})
	mux.Handle("GET /assets/", http.FileServerFS(assets))
}
