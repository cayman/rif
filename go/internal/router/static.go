package router

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

// fileServer sets up a http.FileServer handler to serve static files
func fileServer(r chi.Router, path string, root http.FileSystem) {
	if strings.Contains(path, "{") || strings.Contains(path, "}") {
		panic("URL parameters are not allowed in static file paths")
	}

	if path != "/" && path[len(path)-1] != '/' {
		r.Get(path, http.RedirectHandler(path+"/", 301).ServeHTTP)
		path += "/"
	}
	path += "*"

	r.Get(path, func(w http.ResponseWriter, r *http.Request) {
		rctx := chi.RouteContext(r.Context())
		pathPrefix := strings.TrimSuffix(rctx.RoutePattern(), "/*")
		fs := http.StripPrefix(pathPrefix, http.FileServer(root))
		fs.ServeHTTP(w, r)
	})
}
