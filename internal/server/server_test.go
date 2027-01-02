package server

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/madaagain/mikoshi/internal/version"
	"github.com/madaagain/mikoshi/internal/web"
)

func TestEveryRouteWithAnExampleAnswersJSON(t *testing.T) {
	database := &fakeDatabase{tokens: map[string]uuid.UUID{"alice": uuid.New()}}
	names := strings.NewReplacer("{team}", database.join("alice").String(), "{thread}", uuid.New().String())
	handler := newServer(database, Settings{}).handler()
	for _, route := range Routes() {
		if route.Response == nil {
			continue
		}
		t.Run(route.Method+" "+route.Path, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequestWithContext(t.Context(), route.Method, names.Replace(route.Path), nil)
			request.Header.Set("Authorization", "Bearer alice")
			request.Header.Set("Cookie", sessionCookie+"=alice")
			handler.ServeHTTP(response, request)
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
	newServer(nil, Settings{}).handler().ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/version", nil))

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
	newServer(nil, Settings{}).handler().ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/docs", nil))
	if got := response.Header().Get("Location"); got != "/docs/" {
		t.Errorf("/docs redirects to %q, want /docs/", got)
	}
}

func TestTheWebAppDoesNotHideTheErrorsOfTheAPI(t *testing.T) {
	get := func(handler http.Handler, method, path string) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), method, path, nil))
		return response
	}
	// The home page, or the message of a binary without the web app: the tests run with both.
	page := get(web.Handler(), http.MethodGet, "/")

	handler := newServer(&fakeDatabase{}, Settings{}).handler()
	for _, path := range []string{"/", "/teams/42", "/apiary"} {
		if got := get(handler, http.MethodGet, path); got.Code != page.Code || got.Body.String() != page.Body.String() {
			t.Errorf("GET %s = %d %q, want the web app", path, got.Code, got.Body)
		}
	}
	for _, test := range []struct {
		method, path string
		status       int
	}{
		{http.MethodGet, "/api/", http.StatusNotFound},
		{http.MethodGet, "/api/nope", http.StatusNotFound},
		{http.MethodPost, "/api/nope", http.StatusNotFound},
		{http.MethodGet, "/api/teams/1/threads/2/close", http.StatusMethodNotAllowed},
		{http.MethodDelete, "/api/teams", http.StatusMethodNotAllowed},
		{http.MethodPost, "/healthz", http.StatusMethodNotAllowed},
	} {
		got := get(handler, test.method, test.path)
		if got.Code != test.status || got.Body.String() == page.Body.String() {
			t.Errorf("%s %s = %d %q, want %d", test.method, test.path, got.Code, got.Body, test.status)
		}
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
	go func() { done <- Serve(ctx, listener, &fakeDatabase{}, Settings{QuestionExpiry: time.Hour}) }()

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
