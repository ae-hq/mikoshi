// Package web serves the web app from the binary, so that a server is a single file.
package web

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"

	"github.com/madaagain/mikoshi/internal/site"
)

// The folder is empty in a fresh clone. "make build" and the Dockerfile fill it.
//
//go:embed all:site
var embedded embed.FS

// Handler serves the web app at the root.
func Handler() http.Handler {
	files, err := fs.Sub(embedded, "site")
	if err != nil {
		panic(err) // Only possible if the name above is not a valid path.
	}
	return handler(files)
}

func handler(files fs.FS) http.Handler {
	pages := site.Handler(files, func(w http.ResponseWriter, r *http.Request) {
		// A page that is still open after an update can ask for a file of the last version.
		if strings.HasPrefix(r.URL.Path, "/"+site.Assets) {
			http.NotFound(w, r)
			return
		}
		// The app knows its own addresses, and the server does not.
		if !site.ServePage(w, files, "index.html", http.StatusOK) {
			http.Error(w, "This binary was built without the web app. Build it with \"make build\".", http.StatusNotFound)
		}
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}
		pages.ServeHTTP(w, r)
	})
}
