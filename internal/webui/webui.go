// Package webui serves the built web app as a single-page application.
package webui

import (
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

const (
	indexFile = "index.html"

	assetsDir = "assets/"

	cacheImmutable  = "public, max-age=31536000, immutable"
	cacheRevalidate = "no-cache"
)

// Handler serves the web app from fsys.
// Unknown page paths get index.html, missing files get 404.
func Handler(fsys fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name != "" && isFile(fsys, name) {
			serveFile(w, r, fsys, name)
			return
		}
		if path.Ext(name) != "" {
			http.NotFound(w, r)
			return
		}
		if isFile(fsys, indexFile) {
			serveFile(w, r, fsys, indexFile)
			return
		}
		notBuilt(w)
	})
	return mux
}

// isFile checks if name is a regular file in fsys
func isFile(fsys fs.FS, name string) bool {
	info, err := fs.Stat(fsys, name)
	return err == nil && !info.IsDir()
}

// serveFile writes the file name from fsys with its Cache-Control header
func serveFile(w http.ResponseWriter, r *http.Request, fsys fs.FS, name string) {
	w.Header().Set("Cache-Control", cacheControl(name))
	http.ServeFileFS(w, r, fsys, name)
}

// cacheControl returns the Cache-Control value for the file name
func cacheControl(name string) string {
	if strings.HasPrefix(name, assetsDir) {
		return cacheImmutable
	}
	return cacheRevalidate
}

// notBuilt answers when the binary was built without the web app
func notBuilt(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusServiceUnavailable)
	_, _ = io.WriteString(w, "The web UI is not built. Run npm run build in web/ and rebuild the server.\n")
}
