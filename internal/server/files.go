package server

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

const fallbackPage = "200.html" // its script shows the page for the path

func (s *Server) file(w http.ResponseWriter, r *http.Request) {
	if s.Files == nil {
		http.Error(w, "This program has no web app in it. To build one with the web app, run: mise run web_build", http.StatusNotFound)
		return
	}
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if info, err := fs.Stat(s.Files, name); err != nil || info.IsDir() {
		if strings.HasPrefix(name, "_app/") {
			http.NotFound(w, r)
			return
		}
		name = fallbackPage
	}
	cache := "no-cache"
	if strings.HasPrefix(name, "_app/immutable/") {
		cache = "public, max-age=31536000, immutable" // the name has a hash of the content
	}
	w.Header().Set("Cache-Control", cache)
	http.ServeFileFS(w, r, s.Files, name)
}
