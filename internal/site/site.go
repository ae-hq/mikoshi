// Package site serves a built site that the binary contains.
package site

import (
	"io/fs"
	"net/http"
	"strings"
)

// Assets is where the build of every site puts the files with a hash in their name.
const Assets = "assets/"

// Handler serves the files of a site, and calls missing for everything else.
func Handler(files fs.FS, missing http.HandlerFunc) http.Handler {
	server := http.FileServerFS(files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if name == "" || strings.HasSuffix(name, "/") {
			// Without this, a folder with no page would list its files.
			name += "index.html"
		}
		if _, err := fs.Stat(files, name); err != nil {
			missing(w, r)
			return
		}
		w.Header().Set("Cache-Control", cacheControl(name))
		server.ServeHTTP(w, r)
	})
}

// cacheControl keeps the files that have a hash in their name for a year.
func cacheControl(name string) string {
	if strings.HasPrefix(name, Assets) {
		return "public, max-age=31536000, immutable"
	}
	return "no-cache"
}

// ServePage answers with a page of a site, whatever the address is. It returns false
// when the binary was built without the site.
func ServePage(w http.ResponseWriter, files fs.FS, name string, status int) bool {
	page, err := fs.ReadFile(files, name)
	if err != nil {
		return false
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(status)
	// The status line is already sent, so a failed write cannot be reported.
	_, _ = w.Write(page)
	return true
}
