package server

import (
	"encoding/json/v2"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"uuid"

	"github.com/madaagain/mikoshi/internal/protocol"
)

func teamsRequest(t *testing.T, server, token string) *http.Request {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server+protocol.TeamsPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer "+token)
	return request
}

func wantTeams(t *testing.T, response *http.Response, want ...protocol.Team) {
	t.Helper()
	var got protocol.Teams
	if err := json.UnmarshalRead(response.Body, &got); err != nil || response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, %v, want 200 and JSON", response.StatusCode, err)
	}
	if !slices.Equal(got.Teams, want) {
		t.Errorf("teams = %v, want %v", got.Teams, want)
	}
}

func TestAMachineOnlySeesTheTeamsOfItsOwner(t *testing.T) {
	database := &fakeDatabase{tokens: map[string]uuid.UUID{"alice": uuid.New(), "bob": uuid.New(), "carol": uuid.New()}}
	alices := database.join("alice")
	database.join("bob")
	handler := newServer(database).handler()
	get := func(token string) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, teamsRequest(t, "", token))
		return recorder
	}

	wantTeams(t, get("alice").Result(), protocol.Team{ID: alices, Name: "Payments"})
	if got := strings.TrimSpace(get("carol").Body.String()); got != `{"teams":[]}` {
		t.Errorf("teams of someone without a team = %s, want an empty list", got)
	}
	if got := get("unknown"); got.Code != http.StatusUnauthorized || got.Header().Get("WWW-Authenticate") != "Bearer" {
		t.Errorf("unknown token: status = %d, want 401 for a token", got.Code)
	}
	database.fail(errors.New("the secret address of the database"))
	if got := get("alice"); got.Code != http.StatusServiceUnavailable || strings.Contains(got.Body.String(), "secret") {
		t.Errorf("broken database: %d %s, want 503 without the cause", got.Code, got.Body)
	}
}
