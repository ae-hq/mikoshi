// Package docs serves the documentation site from the binary, so a server
// always shows the docs of the version it runs.
package docs

import (
	"embed"
	"io"
	"io/fs"
	"net/http"
	"strings"
)

// Prefix is the path the site is built for. See docs/site.mjs.
const Prefix = "/docs"

// The folder is empty in a fresh clone. "make build" and the Dockerfile fill it.
//
//go:embed all:site
var embedded embed.FS

// Handler serves the pages under Prefix.
func Handler() http.Handler {
	site, err := fs.Sub(embedded, "site")
	if err != nil {
		panic(err) // Only possible if the name above is not a valid path.
	}
	return http.StripPrefix(Prefix, handler(site))
}

func handler(site fs.FS) http.Handler {
	files := http.FileServerFS(site)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if name == "" || strings.HasSuffix(name, "/") {
			// Without this, a folder with no page would list its files.
			name += "index.html"
		}
		if _, err := fs.Stat(site, name); err != nil {
			notFound(w, site)
			return
		}
		w.Header().Set("Cache-Control", cacheControl(name))
		files.ServeHTTP(w, r)
	})
}

// cacheControl keeps the files that have a hash in their name for a year.
func cacheControl(name string) string {
	if strings.HasPrefix(name, "_astro/") {
		return "public, max-age=31536000, immutable"
	}
	return "no-cache"
}

func notFound(w http.ResponseWriter, site fs.FS) {
	page, err := fs.ReadFile(site, "404.html")
	if err != nil {
		http.Error(w, "This binary was built without the docs. Build it with \"make build\".", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusNotFound)
	// The status line is already sent, so a failed write cannot be reported.
	_, _ = io.WriteString(w, string(page))
}
