package agent

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/madaagain/mikoshi/internal/agent/link"
	"github.com/madaagain/mikoshi/internal/agent/session"
	"github.com/madaagain/mikoshi/internal/protocol"
)

// Caller is who runs a command.
type Caller struct {
	// Session is the Claude Code session that runs the command, or nil for a person.
	Session *uuid.UUID `json:"session,omitzero"`
	// Folder is where a person runs the command. A session has its own.
	Folder string `json:"folder,omitzero"`
}

// Place is what a caller works on.
type Place struct {
	// Team is the only one that the caller can see.
	Team protocol.Team
	// Folder is the one of the project, whose secrets must not leave.
	Folder string
}

// Place finds the team of a caller. For a session, it follows the same rules as for the
// answers, so a "cd" does not change the team.
func (a Answerer) Place(ctx context.Context, caller Caller) (Place, error) {
	links, err := a.Links.Read()
	if err != nil {
		return Place{}, err
	}
	if caller.Session == nil {
		found, err := links.Find(caller.Folder)
		if err != nil {
			return Place{}, explainPlace(err)
		}
		return Place{Team: found.Team, Folder: caller.Folder}, nil
	}
	current, err := a.Sessions.Find(ctx, *caller.Session)
	if err != nil {
		return Place{}, explainPlace(err)
	}
	found, err := links.FindForSession(current)
	if err != nil {
		return Place{}, explainPlace(err)
	}
	return Place{Team: found.Team, Folder: current.Folder}, nil
}

func explainPlace(err error) error {
	switch {
	case errors.Is(err, link.ErrNoLink):
		return Failure{NoTeam, "This folder is linked to no team. Its owner can choose one with \"mikoshi use <team>\", in a terminal."}
	case errors.Is(err, link.ErrOtherTeam), errors.Is(err, link.ErrUnknownStart), errors.Is(err, link.ErrNewWorktree):
		return Failure{NoTeam, fmt.Sprintf("This session has no team: %v. Start a new session.", err)}
	case errors.Is(err, session.ErrNotFound):
		return Failure{NoTeam, "This session was not found among the open sessions of Claude Code, so its team is unknown. Start a new session."}
	}
	return err
}
