// Package server is the central Mikoshi server.
//
// It only exposes operational endpoints and the docs for now. The API, the WebSocket
// connection and the database access will live here.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"time"

	"github.com/madaagain/mikoshi/internal/docs"
	"github.com/madaagain/mikoshi/internal/version"
)

const (
	readHeaderTimeout = 5 * time.Second
	shutdownTimeout   = 10 * time.Second
)

// Route is one HTTP endpoint. The API reference in the docs is generated from
// Routes, so an endpoint cannot be served without being documented.
type Route struct {
	Method   string
	Path     string
	Summary  string
	Response any
	handler  http.HandlerFunc
}

// Routes lists every endpoint, with an example of its JSON response.
func Routes() []Route {
	return []Route{
		{
			Method:   http.MethodGet,
			Path:     "/healthz",
			Summary:  "Reports that the server is up. Used by the hosting platform.",
			Response: health{Status: "ok"},
			handler:  func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, health{Status: "ok"}) },
		},
		{
			Method:   http.MethodGet,
			Path:     "/version",
			Summary:  "Returns the version and commit of the running server.",
			Response: version.Info{Version: "1.2.3", Commit: "0123456789abcdef0123456789abcdef01234567"},
			handler:  func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, version.Get()) },
		},
	}
}

type health struct {
	Status string `json:"status"`
}

// Handler serves every endpoint listed in Routes, and the docs site.
func Handler() http.Handler {
	mux := http.NewServeMux()
	for _, route := range Routes() {
		mux.HandleFunc(route.Method+" "+route.Path, route.handler)
	}
	mux.Handle(http.MethodGet+" "+docs.Prefix+"/", docs.Handler())
	return mux
}

// Serve handles requests on listener until ctx is canceled, then lets the
// requests in progress finish.
func Serve(ctx context.Context, listener net.Listener) error {
	server := &http.Server{Handler: Handler(), ReadHeaderTimeout: readHeaderTimeout}

	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-failed; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func writeJSON(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	// The status line is already sent, so a failed write cannot be reported.
	_ = json.NewEncoder(w).Encode(body)
}
