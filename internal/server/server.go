// Package server is the central Mikoshi server.
//
// It serves the operational endpoints, the web app and the docs, and keeps the
// connections of the machines.
package server

import (
	"context"
	"encoding/json/v2"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"uuid"

	"github.com/madaagain/mikoshi/internal/config"
	"github.com/madaagain/mikoshi/internal/docs"
	"github.com/madaagain/mikoshi/internal/protocol"
	"github.com/madaagain/mikoshi/internal/server/email"
	"github.com/madaagain/mikoshi/internal/version"
	"github.com/madaagain/mikoshi/internal/web"
)

const (
	// Without these, anybody could hold a connection forever. They do not apply to
	// WebSockets.
	readTimeout  = 5 * time.Second
	writeTimeout = time.Minute
	idleTimeout  = 2 * time.Minute

	shutdownTimeout = 10 * time.Second
)

// Route is one HTTP endpoint. The API reference in the docs is generated from
// Routes, so an endpoint cannot be served without being documented.
type Route struct {
	Method  string
	Path    string
	Summary string
	// Details is optional Markdown.
	Details string
	// Response is an example of the JSON response, or nil when there is none.
	Response any
	handler  func(*server, http.ResponseWriter, *http.Request)
}

// Routes lists every endpoint.
func Routes() []Route {
	return []Route{
		{
			Method:   http.MethodGet,
			Path:     "/healthz",
			Summary:  "Reports that the server is up. Used by the hosting platform.",
			Response: health{Status: "ok"},
			handler:  func(_ *server, w http.ResponseWriter, _ *http.Request) { writeJSON(w, health{Status: "ok"}) },
		},
		{
			Method:   http.MethodGet,
			Path:     "/version",
			Summary:  "Returns the version and commit of the running server.",
			Response: version.Info{Version: "1.2.3", Commit: "0123456789abcdef0123456789abcdef01234567"},
			handler:  func(_ *server, w http.ResponseWriter, _ *http.Request) { writeJSON(w, version.Get()) },
		},
		{
			Method:  http.MethodGet,
			Path:    protocol.ConnectPath,
			Summary: "Opens the WebSocket that keeps a machine online.",
			Details: connectDetails,
			handler: (*server).connect,
		},
		{
			Method:   http.MethodGet,
			Path:     protocol.TeamsPath,
			Summary:  "Lists the teams of the owner of a machine.",
			Details:  teamsDetails,
			Response: protocol.Teams{Teams: []protocol.Team{{ID: uuid.MustParse("0197a3c2-8d40-7f16-b7c5-2e9f4a6b8d03"), Name: "Payments"}}},
			handler:  (*server).teams,
		},
		{
			Method:   http.MethodGet,
			Path:     protocol.TeammatesPath,
			Summary:  "Lists the other people of a team.",
			Details:  teammatesDetails,
			Response: protocol.Teammates{Teammates: []protocol.Teammate{{Username: "bob", Online: true}, {Username: "carol"}}},
			handler:  (*server).teammates,
		},
		{
			Method:   http.MethodGet,
			Path:     protocol.ThreadPath,
			Summary:  "Returns the messages of a thread to one of its two people.",
			Details:  threadDetails,
			Response: exampleThread,
			handler:  (*server).thread,
		},
		{
			Method:  http.MethodPost,
			Path:    protocol.ClosePath,
			Summary: "Closes a thread, for one of its two people.",
			Details: closeDetails,
			handler: (*server).closeThread,
		},
		{
			Method:  http.MethodPost,
			Path:    "/api/sign-in",
			Summary: "Sends a sign-in code to an email address.",
			Details: startDetails,
			handler: (*server).startSignIn,
		},
		{
			Method:  http.MethodPost,
			Path:    "/api/sign-in/code",
			Summary: "Signs in with a code.",
			Details: codeDetails,
			handler: (*server).checkCode,
		},
		{
			Method:  http.MethodPost,
			Path:    "/api/sign-in/name",
			Summary: "Creates the account of a newcomer.",
			Details: nameDetails,
			handler: (*server).nameAccount,
		},
		{
			Method:   http.MethodGet,
			Path:     "/api/me",
			Summary:  "Says who is signed in.",
			Details:  meDetails,
			Response: person{Username: "ada"},
			handler:  (*server).me,
		},
		{
			Method:  http.MethodPost,
			Path:    "/api/sign-out",
			Summary: "Ends the session of the browser.",
			Details: signOutDetails,
			handler: (*server).signOut,
		},
	}
}

var exampleThread = protocol.Thread{
	ID: uuid.MustParse("0197a3c4-1b7e-7d02-9a51-c04b8e6f2d17"), Teammate: "bob", State: protocol.StateCompleted,
	Messages: []protocol.ThreadMessage{
		{
			ID: uuid.MustParse("0197a3c4-1b7e-7d02-9a51-c04b8e6f2d18"), Question: uuid.MustParse("0197a3c4-1b7e-7d02-9a51-c04b8e6f2d18"),
			From: "alice", State: protocol.StateSubmitted, Parts: []protocol.Part{{Text: "Why 7 retries?"}},
			At: time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC),
		},
		{
			ID: uuid.MustParse("0197a3c4-5e90-7a3b-8c66-1f2d7b9e4a05"), Question: uuid.MustParse("0197a3c4-1b7e-7d02-9a51-c04b8e6f2d18"),
			From: "bob", State: protocol.StateCompleted, Parts: []protocol.Part{{Text: "The bank asks for it."}},
			At: time.Date(2026, 12, 31, 9, 0, 20, 0, time.UTC),
		},
	},
}

type health struct {
	Status string `json:"status"`
}

// Settings is what whoever runs the server decides.
type Settings struct {
	// QuestionExpiry is how long a question can stay without an answer.
	QuestionExpiry time.Duration
	// PublicURL is where people open the web app.
	PublicURL url.URL
	// IsLocal tells that only this machine should reach the server.
	IsLocal bool
	// ClientIPHeader is where a reverse proxy writes the address of the visitor. It is
	// empty without a proxy.
	ClientIPHeader string
	Emails         email.Sender
}

type server struct {
	settings    Settings
	database    Database
	connections connections
}

func newServer(database Database, settings Settings) *server {
	return &server{settings: settings, database: database, connections: connections{online: map[uuid.UUID]*connection{}}}
}

// apiPrefix starts the addresses that are never a page of the web app.
const apiPrefix = "/api/"

// handler serves every endpoint listed in Routes, the docs site, and the web app at
// every other address.
func (s *server) handler() http.Handler {
	// In the same mux, the web app would answer to the mistakes in the addresses of the API.
	mux, api := http.NewServeMux(), http.NewServeMux()
	for _, route := range Routes() {
		target := mux
		if strings.HasPrefix(route.Path, apiPrefix) {
			target = api
		}
		target.HandleFunc(route.Method+" "+route.Path, func(w http.ResponseWriter, r *http.Request) { route.handler(s, w, r) })
	}
	mux.Handle(http.MethodGet+" "+docs.Prefix+"/", docs.Handler())
	// Browsers send the cookies of a person with the requests of any page. This refuses the
	// ones of other sites, except to read, which changes nothing.
	mux.Handle(apiPrefix, http.NewCrossOriginProtection().Handler(s.refuseOutsiders(api)))
	mux.Handle("/", web.Handler())
	return mux
}

// refuseOutsiders protects a local server, whose sign-in codes are in its logs. A tunnel can
// open it to others by mistake, and a web page can give its own name to this machine.
func (s *server) refuseOutsiders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.settings.IsLocal && !config.IsLoopback(&url.URL{Host: r.Host}) {
			http.Error(w, "this server is only for its own machine, until it has a public address", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *server) httpServer() *http.Server {
	return &http.Server{
		Handler: s.handler(), ReadTimeout: readTimeout, WriteTimeout: writeTimeout, IdleTimeout: idleTimeout,
	}
}

// Serve handles requests on listener until ctx is canceled or listener fails. It
// then closes the connections of the machines and lets the requests in progress
// finish.
func Serve(ctx context.Context, listener net.Listener, database Database, settings Settings) error {
	s := newServer(database, settings)
	httpServer := s.httpServer()

	failed := make(chan error, 1)
	go func() { failed <- httpServer.Serve(listener) }()

	expiryCtx, stopExpiry := context.WithCancel(ctx)
	var expiry sync.WaitGroup
	expiry.Go(func() { s.expire(expiryCtx, settings.QuestionExpiry) })

	var failure error
	select {
	case failure = <-failed:
	case <-ctx.Done():
	}
	stopExpiry()
	defer expiry.Wait()

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	// Shutdown ignores WebSockets.
	s.connections.stop()
	err := httpServer.Shutdown(shutdownCtx)
	s.connections.wait(shutdownCtx)
	return errors.Join(failure, err)
}

func writeJSON(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	// The status line is already sent, so a failed write cannot be reported.
	_ = json.MarshalWrite(w, body)
}
