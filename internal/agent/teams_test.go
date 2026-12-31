package agent

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"uuid"

	"github.com/madaagain/mikoshi/internal/protocol"
)

func TestTeams(t *testing.T) {
	id := uuid.New()
	elsewhere := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		t.Errorf("another server was called, with %q", r.Header.Get("Authorization"))
	}))
	defer elsewhere.Close()
	for name, test := range map[string]struct {
		answer http.HandlerFunc
		want   []protocol.Team
		err    string
	}{
		"teams": {
			answer: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != protocol.TeamsPath || r.Header.Get("Authorization") != "Bearer a-token" {
					t.Errorf("got %s with %q", r.URL, r.Header.Get("Authorization"))
				}
				_, _ = w.Write([]byte(`{"teams":[{"id":"` + id.String() + `","name":"Payments"}],"new":1}`))
			},
			want: []protocol.Team{{ID: id, Name: "Payments"}},
		},
		"refused token": {
			answer: func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("WWW-Authenticate", "Bearer")
				w.WriteHeader(http.StatusUnauthorized)
			},
			err: ErrTokenRefused.Error(),
		},
		"redirect": {
			answer: func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, elsewhere.URL, http.StatusFound) },
			err:    "302",
		},
		"older server": {answer: http.NotFound, err: "404"},
		"not JSON":     {answer: func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("<html>")) }, err: "read the answer"},
		"endless": {
			answer: func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`{"teams":[` + strings.Repeat(" ", 2*maxAnswerSize) + `]}`))
			},
			err: "read the answer",
		},
	} {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(test.answer)
			defer server.Close()
			got, err := (&Program{ServerURL: server.URL, Token: "a-token"}).Teams(t.Context())
			if test.err != "" {
				if err == nil || !strings.Contains(err.Error(), test.err) || strings.Contains(err.Error(), "a-token") {
					t.Errorf("Teams() = %v, want an error with %q", err, test.err)
				}
				return
			}
			if err != nil || !slices.Equal(got, test.want) {
				t.Errorf("Teams() = %v, %v, want %v", got, err, test.want)
			}
		})
	}
	if _, err := (&Program{ServerURL: "http://127.0.0.1:1", Token: "a-token"}).Teams(t.Context()); err == nil || errors.Is(err, ErrTokenRefused) {
		t.Errorf("no server: Teams() = %v, want a network error", err)
	}
}
