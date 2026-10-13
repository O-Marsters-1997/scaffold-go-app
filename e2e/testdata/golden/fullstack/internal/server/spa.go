package server

import (
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/O-Marsters-1997/demo/web"
)

func init() {
	mounts = append(mounts, func(mux *http.ServeMux) {
		mux.Handle("GET /", spaHandler(web.Dist()))
	})
}

func spaHandler(fsys fs.FS) http.Handler {
	files := http.FileServerFS(fsys)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if info, err := fs.Stat(fsys, name); name != "" && err == nil && !info.IsDir() {
			files.ServeHTTP(w, r)
			return
		}
		if path.Ext(name) != "" || name == "api" || strings.HasPrefix(name, "api/") {
			http.NotFound(w, r)
			return
		}
		http.ServeFileFS(w, r, fsys, "index.html")
	})
}
