package agent

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"uuid"

	"github.com/madaagain/mikoshi/internal/agent/link"
	"github.com/madaagain/mikoshi/internal/agent/privacy"
	"github.com/madaagain/mikoshi/internal/agent/session"
	"github.com/madaagain/mikoshi/internal/agent/sessioncopy"
	"github.com/madaagain/mikoshi/internal/protocol"
)

// Answerer answers the questions with copies of the sessions of this machine.
type Answerer struct {
	Links    link.File
	Sessions session.Finder
	Copies   *sessioncopy.Runner
}

// noSession is the same whether a session of another team is open or not.
const noSession = "No agent of this person has an open session for this team."

// Answer gives a question to a copy of the last active session of its team. What it
// returns goes to another person: the errors can hold paths or parts of a conversation,
// so they stay in the logs of this machine.
func (a Answerer) Answer(ctx context.Context, question protocol.Question) (protocol.State, string) {
	state, text, err := a.answer(ctx, question)
	if err != nil && ctx.Err() == nil {
		slog.Error("answer a question", "state", state, "error", err)
	}
	return state, text
}

func (a Answerer) answer(ctx context.Context, question protocol.Question) (protocol.State, string, error) {
	texts := make([]string, len(question.Parts))
	for i, part := range question.Parts {
		texts[i] = part.Text
	}
	var original session.Session
	var hidden []string
	answer, err := a.Copies.Ask(ctx, func(ctx context.Context) (session.Session, []string, error) {
		var err error
		if original, err = a.Sessions.Active(ctx, func(s session.Session) bool { return a.worksFor(s, question.Team) }); err != nil {
			return original, nil, err
		}
		hidden, err = a.otherTeamsIn(original, question.Team)
		return original, hidden, err
	}, strings.Join(texts, "\n\n"))
	if errors.Is(err, session.ErrNotFound) {
		return protocol.StateRejected, noSession, nil
	}
	if err != nil {
		return protocol.StateFailed, explainFailure(err), err
	}
	slog.Info("a copy answered", "input_tokens", answer.Tokens.Input, "cache_creation_tokens", answer.Tokens.CacheCreation,
		"cache_read_tokens", answer.Tokens.CacheRead, "output_tokens", answer.Tokens.Output)
	// The person can have linked the folder, or one inside, to another team in the meantime.
	if now, err := a.otherTeamsIn(original, question.Team); err != nil || !slices.Equal(now, hidden) || !a.worksFor(original, question.Team) {
		return protocol.StateRejected, noSession, nil
	}
	text, err := privacy.Clean(ctx, original.Folder, answer.Text)
	if err != nil {
		return protocol.StateFailed, "The answer was not sent, because its secrets could not be removed.", err
	}
	return protocol.StateCompleted, text, nil
}

// worksFor tells whether a session belongs to a team. When it is not certain, it does
// not.
func (a Answerer) worksFor(s session.Session, team uuid.UUID) bool {
	links, err := a.Links.Read()
	if err != nil {
		slog.Error("read the links of the folders", "error", err)
		return false
	}
	found, err := links.FindForSession(s)
	return err == nil && found.Team.ID == team
}

// otherTeamsIn returns the folders inside the one of a session that belong to other teams.
func (a Answerer) otherTeamsIn(s session.Session, team uuid.UUID) ([]string, error) {
	links, err := a.Links.Read()
	if err != nil {
		return nil, err
	}
	return links.OtherTeamsIn(s.Folder, team)
}

func explainFailure(err error) string {
	switch {
	case errors.Is(err, session.ErrNotInstalled):
		return "Claude Code was not found on the machine of this person."
	case errors.Is(err, sessioncopy.ErrTooOld):
		return "Claude Code is too old on the machine of this person."
	case errors.Is(err, sessioncopy.ErrTimeout):
		return "The agent took too long to answer."
	}
	return "The agent could not answer."
}
