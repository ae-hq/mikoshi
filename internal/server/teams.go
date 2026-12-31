package server

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/madaagain/mikoshi/internal/protocol"
)

const teamsDetails = `The request must carry the token of the machine, like
[GET /api/connect](#get-apiconnect). It answers 401 when the token is missing,
unknown or revoked, and 503 when the server cannot read the database.

Two teams can have the same name, so only the ID identifies one.`

// teams lists the teams of the owner of a machine.
func (s *server) teams(w http.ResponseWriter, r *http.Request) {
	machine, _, ok := s.authenticate(w, r)
	if !ok {
		return
	}
	// Canceling a query closes its connection to the database.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), queryTimeout)
	defer cancel()
	rows, err := s.database.ListTeams(ctx, machine.UserID)
	if err != nil {
		slog.Error("list the teams of a person", "error", err)
		http.Error(w, "the teams cannot be read for now", http.StatusServiceUnavailable)
		return
	}
	answer := protocol.Teams{Teams: make([]protocol.Team, len(rows))}
	for i, row := range rows {
		answer.Teams[i] = protocol.Team{ID: row.ID, Name: row.Name}
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, answer)
}
