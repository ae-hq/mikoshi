// Package docs serves the documentation site from the binary, so a server
// always shows the docs of the version it runs.
package docs

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/madaagain/mikoshi/internal/site"
)

// Prefix is the path the site is built for. See apps/docs/vite.config.ts.
const Prefix = "/docs"

// The folder is empty in a fresh clone. "make build" and the Dockerfile fill it.
//
//go:embed all:site
var embedded embed.FS

// Handler serves the pages under Prefix.
func Handler() http.Handler {
	files, err := fs.Sub(embedded, "site")
	if err != nil {
		panic(err) // Only possible if the name above is not a valid path.
	}
	return http.StripPrefix(Prefix, handler(files))
}

func handler(files fs.FS) http.Handler {
	return site.Handler(files, func(w http.ResponseWriter, _ *http.Request) {
		if !site.ServePage(w, files, "404.html", http.StatusNotFound) {
			http.Error(w, "This binary was built without the docs. Build it with \"make build\".", http.StatusNotFound)
		}
	})
}
