package database

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"slices"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/madaagain/mikoshi/internal/protocol"
	"github.com/madaagain/mikoshi/internal/server/database/store"
)

// threadPage is how many messages of a thread are read at once.
const threadPage = 10

// Thread returns the last messages of a thread to one of its two people, or the ones
// before a message when it is not nil. The error is pgx.ErrNoRows when the thread does
// not exist or is not theirs in this team, and when the message is not in the thread.
func (s *Store) Thread(ctx context.Context, person, team, id uuid.UUID, before *uuid.UUID) (protocol.Thread, error) {
	found, err := s.FindThreadOf(ctx, store.FindThreadOfParams{PersonID: person, ID: id, TeamID: team})
	if err != nil {
		return protocol.Thread{}, err
	}
	if before != nil {
		known, err := s.IsInThread(ctx, store.IsInThreadParams{ID: *before, ThreadID: id})
		if err != nil {
			return protocol.Thread{}, err
		}
		if !known {
			return protocol.Thread{}, pgx.ErrNoRows
		}
	}
	rows, err := s.ListLastMessages(ctx, store.ListLastMessagesParams{ThreadID: id, Before: before, Count: threadPage + 1})
	if err != nil {
		return protocol.Thread{}, err
	}
	thread := protocol.Thread{ID: id, Teammate: found.Teammate, State: protocol.State(found.State), Closed: found.ClosedAt != nil, More: len(rows) > threadPage}
	rows = rows[:min(len(rows), threadPage)]
	thread.Messages = make([]protocol.ThreadMessage, len(rows))
	for i, row := range rows {
		message := protocol.ThreadMessage{ID: row.ID, Question: row.QuestionID, State: protocol.State(row.State), At: row.CreatedAt}
		if row.Sender != nil {
			message.From = *row.Sender
		}
		if err := json.Unmarshal(row.Parts, &message.Parts); err != nil {
			return protocol.Thread{}, fmt.Errorf("read the message %s: %w", row.ID, err)
		}
		thread.Messages[i] = message
	}
	slices.Reverse(thread.Messages)
	return thread, nil
}

// Close ends a thread for one of its two people, and returns its last messages. No new
// question can enter it, but the ones it has can still be answered. The error is the same
// as the one of Thread.
func (s *Store) Close(ctx context.Context, person, team, id uuid.UUID) (protocol.Thread, error) {
	closed, err := s.CloseThread(ctx, store.CloseThreadParams{ID: id, TeamID: team, PersonID: person})
	if err != nil {
		return protocol.Thread{}, err
	}
	if closed == 0 {
		return protocol.Thread{}, pgx.ErrNoRows
	}
	return s.Thread(ctx, person, team, id, nil)
}
