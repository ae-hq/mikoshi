package server

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/madaagain/mikoshi/internal/version"
)

func TestEveryRouteWithAnExampleAnswersJSON(t *testing.T) {
	handler := newServer(nil).handler()
	for _, route := range Routes() {
		if route.Response == nil {
			continue
		}
		t.Run(route.Method+" "+route.Path, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), route.Method, route.Path, nil))
			if response.Code != http.StatusOK {
				t.Errorf("status = %d, want %d", response.Code, http.StatusOK)
			}
			if !json.Valid(response.Body.Bytes()) {
				t.Errorf("body is not JSON: %q", response.Body)
			}
		})
	}
}

func TestVersionMatchesTheBuild(t *testing.T) {
	response := httptest.NewRecorder()
	newServer(nil).handler().ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/version", nil))

	var got version.Info
	if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got != version.Get() {
		t.Errorf("got %+v, want %+v", got, version.Get())
	}
}

func TestDocsAreServedUnderTheirPrefix(t *testing.T) {
	response := httptest.NewRecorder()
	newServer(nil).handler().ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/docs", nil))
	if got := response.Header().Get("Location"); got != "/docs/" {
		t.Errorf("/docs redirects to %q, want /docs/", got)
	}
}

func TestServeStopsWhenTheContextIsCanceled(t *testing.T) {
	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, listener, nil) }()

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Serve() = %v, want nil", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Serve() did not stop")
	}
}
