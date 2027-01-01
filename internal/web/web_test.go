package web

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

func TestTheWebApp(t *testing.T) {
	app := handler(fstest.MapFS{
		"index.html":      {Data: []byte("app")},
		"icon.svg":        {Data: []byte("<svg/>")},
		"assets/a-123.js": {Data: []byte("run()")},
	})
	for _, test := range []struct {
		path, body, kind, cache string
		status                  int
	}{
		{path: "/", status: http.StatusOK, body: "app", kind: "text/html; charset=utf-8", cache: "no-cache"},
		{path: "/teams/42/threads", status: http.StatusOK, body: "app", kind: "text/html; charset=utf-8", cache: "no-cache"},
		{path: "/teams/42/", status: http.StatusOK, body: "app", kind: "text/html; charset=utf-8", cache: "no-cache"},
		{path: "/icon.svg", status: http.StatusOK, body: "<svg/>", kind: "image/svg+xml", cache: "no-cache"},
		{path: "/assets/a-123.js", status: http.StatusOK, body: "run()", kind: "text/javascript; charset=utf-8", cache: "public, max-age=31536000, immutable"},
		{path: "/assets/a-old.js", status: http.StatusNotFound, body: "404 page not found\n", kind: "text/plain; charset=utf-8"},
		{path: "/assets/", status: http.StatusNotFound, body: "404 page not found\n", kind: "text/plain; charset=utf-8"},
	} {
		t.Run(test.path, func(t *testing.T) {
			response := get(t, app, test.path)
			if response.Code != test.status || response.Body.String() != test.body {
				t.Errorf("got %d %q, want %d %q", response.Code, response.Body, test.status, test.body)
			}
			if got := response.Header().Get("Content-Type"); got != test.kind {
				t.Errorf("Content-Type = %q, want %q", got, test.kind)
			}
			if got := response.Header().Get("Cache-Control"); got != test.cache {
				t.Errorf("Cache-Control = %q, want %q", got, test.cache)
			}
		})
	}
}

func TestABinaryWithoutTheWebAppSaysSo(t *testing.T) {
	response := get(t, handler(fstest.MapFS{}), "/")
	if response.Code != http.StatusNotFound || !strings.Contains(response.Body.String(), "make build") {
		t.Errorf("got %d %q", response.Code, response.Body)
	}
}

func TestTheWebAppIsOnlyRead(t *testing.T) {
	response := httptest.NewRecorder()
	app := handler(fstest.MapFS{"index.html": {Data: []byte("app")}})
	app.ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/teams", nil))
	if response.Code != http.StatusMethodNotAllowed || response.Header().Get("Allow") != "GET, HEAD" {
		t.Errorf("got %d, %q", response.Code, response.Header())
	}
}
