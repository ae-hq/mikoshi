package docs

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func get(t *testing.T, handler http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
	return response
}

func TestSite(t *testing.T) {
	site := handler(fstest.MapFS{
		"index.html":       {Data: []byte("home")},
		"404.html":         {Data: []byte("lost")},
		"guide/index.html": {Data: []byte("guide")},
		"_astro/a.123.css": {Data: []byte("body{}")},
	})
	tests := []struct {
		path, body, cache string
		status            int
	}{
		{path: "/", status: http.StatusOK, body: "home", cache: "no-cache"},
		{path: "/guide/", status: http.StatusOK, body: "guide", cache: "no-cache"},
		{path: "/_astro/a.123.css", status: http.StatusOK, body: "body{}", cache: "public, max-age=31536000, immutable"},
		{path: "/nope/", status: http.StatusNotFound, body: "lost", cache: "no-cache"},
		{path: "/_astro/", status: http.StatusNotFound, body: "lost", cache: "no-cache"},
		{path: "/../docs.go", status: http.StatusNotFound, body: "lost", cache: "no-cache"},
	}
	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			response := get(t, site, test.path)
			if response.Code != test.status {
				t.Errorf("status = %d, want %d", response.Code, test.status)
			}
			if got := response.Body.String(); got != test.body {
				t.Errorf("body = %q, want %q", got, test.body)
			}
			if got := response.Header().Get("Cache-Control"); got != test.cache {
				t.Errorf("Cache-Control = %q, want %q", got, test.cache)
			}
		})
	}
}

func TestAPageWithoutItsSlashRedirects(t *testing.T) {
	response := get(t, handler(fstest.MapFS{"guide/index.html": {}}), "/guide")
	if response.Code != http.StatusMovedPermanently || response.Header().Get("Location") != "guide/" {
		t.Errorf("got %d to %q", response.Code, response.Header().Get("Location"))
	}
}

func TestABinaryWithoutTheDocsSaysSo(t *testing.T) {
	response := get(t, handler(fstest.MapFS{}), "/")
	if response.Code != http.StatusNotFound || !strings.Contains(response.Body.String(), "make build") {
		t.Errorf("got %d %q", response.Code, response.Body)
	}
}
