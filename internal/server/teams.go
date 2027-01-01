package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/madaagain/mikoshi/internal/protocol"
	"github.com/madaagain/mikoshi/internal/server/database/store"
)

const teamsDetails = `The request must carry the token of the machine, like
[GET /api/connect](#get-apiconnect). It answers 401 when the token is missing,
unknown or revoked, and 503 when the server cannot read the database.

Two teams can have the same name, so only the ID identifies one.`

const teammatesDetails = `The request must carry the token of the machine, like
[GET /api/teams](#get-apiteams), and has the same errors. It answers 404 when the owner
of the machine is not in this team, or when there is no such team.

Someone is online when one of their machines is connected. The owner of the machine is
not in the list.`

const threadDetails = `The request must carry the token of the machine, like
[GET /api/teams](#get-apiteams), and has the same errors. It answers 404 when the thread
does not exist, belongs to another team, or is between two other people.

It returns the last 10 messages, the oldest first. When ` + "`more`" + ` is true, ask for the ones
before them with ` + "`?before=<ID of the oldest message>`" + `. An ID that is not in the thread
answers 404. The ` + "`state`" + ` of the thread is the one
of its last question, and the one of a message is what the message changed. A message
without ` + "`from`" + ` comes from the server, which ended the question.`

const closeDetails = `It returns the thread and has the same errors as
[GET /api/teams/{team}/threads/{thread}](#get-apiteamsteamthreadsthread). A closed thread
refuses new questions. The ones that it already has can still be answered, and both people
can still read it. Closing it again changes nothing.`

// teams lists the teams of the owner of a machine.
func (s *server) teams(w http.ResponseWriter, r *http.Request) {
	s.answer(w, r, "the teams", func(ctx context.Context, machine store.Machine) (any, error) {
		rows, err := s.database.ListTeams(ctx, machine.UserID)
		answer := protocol.Teams{Teams: make([]protocol.Team, len(rows))}
		for i, row := range rows {
			answer.Teams[i] = protocol.Team{ID: row.ID, Name: row.Name}
		}
		return answer, err
	})
}

// teammates lists who else is in a team.
func (s *server) teammates(w http.ResponseWriter, r *http.Request) {
	s.answer(w, r, "the teammates", func(ctx context.Context, machine store.Machine) (any, error) {
		team, err := uuid.Parse(r.PathValue("team"))
		if err != nil {
			return nil, pgx.ErrNoRows
		}
		member, err := s.database.IsTeamMember(ctx, store.IsTeamMemberParams{TeamID: team, UserID: machine.UserID})
		if err != nil {
			return nil, err
		}
		if !member {
			return nil, pgx.ErrNoRows
		}
		rows, err := s.database.ListTeammates(ctx, store.ListTeammatesParams{TeamID: team, PersonID: machine.UserID})
		answer := protocol.Teammates{Teammates: make([]protocol.Teammate, len(rows))}
		online := s.connections.people()
		for i, row := range rows {
			answer.Teammates[i] = protocol.Teammate{Username: row.Username, Online: online[row.ID]}
		}
		return answer, err
	})
}

// thread returns some messages of a thread.
func (s *server) thread(w http.ResponseWriter, r *http.Request) {
	s.answer(w, r, "the thread", func(ctx context.Context, machine store.Machine) (any, error) {
		team, id, err := threadOf(r)
		if err != nil {
			return nil, err
		}
		var before *uuid.UUID
		if value := r.URL.Query().Get("before"); value != "" {
			message, err := uuid.Parse(value)
			if err != nil {
				return nil, pgx.ErrNoRows
			}
			before = &message
		}
		return s.database.Thread(ctx, machine.UserID, team, id, before)
	})
}

// closeThread makes a thread refuse new questions.
func (s *server) closeThread(w http.ResponseWriter, r *http.Request) {
	s.answer(w, r, "the thread", func(ctx context.Context, machine store.Machine) (any, error) {
		team, id, err := threadOf(r)
		if err != nil {
			return nil, err
		}
		return s.database.Close(ctx, machine.UserID, team, id)
	})
}

// threadOf reads the IDs of an address. One that is not valid names nothing.
func threadOf(r *http.Request) (team, thread uuid.UUID, err error) {
	team, teamErr := uuid.Parse(r.PathValue("team"))
	thread, threadErr := uuid.Parse(r.PathValue("thread"))
	if teamErr != nil || threadErr != nil {
		return team, thread, pgx.ErrNoRows
	}
	return team, thread, nil
}

// answer gives a machine what a query returns for its owner. The query returns
// pgx.ErrNoRows for what does not exist and for what the person cannot see: the answer
// is the same, so nobody learns which one it is.
func (s *server) answer(w http.ResponseWriter, r *http.Request, what string, query func(context.Context, store.Machine) (any, error)) {
	machine, _, ok := s.authenticate(w, r)
	if !ok {
		return
	}
	// Canceling a query closes its connection to the database.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), queryTimeout)
	defer cancel()
	answer, err := query(ctx, machine)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if err != nil {
		slog.Error("read "+what, "error", err)
		http.Error(w, what+" cannot be read for now", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, answer)
}
