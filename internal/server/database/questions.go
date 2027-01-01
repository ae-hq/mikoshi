package database

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"slices"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/madaagain/mikoshi/internal/protocol"
	"github.com/madaagain/mikoshi/internal/server/database/store"
)

// ErrNoMessage means that a machine has received everything.
var ErrNoMessage = errors.New("no message is waiting")

// Store adds to the queries what takes several of them.
type Store struct {
	*store.Queries
	pool *pgxpool.Pool
	// starting holds one value for each code that is being stored.
	starting chan struct{}
}

// NewStore returns the store of a database.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{Queries: store.New(pool), pool: pool, starting: make(chan struct{}, maxStarting)}
}

// Accept stores a question, a detail or an update from a machine, and returns who
// has to receive it. The same message can come again: it is then accepted and
// changes nothing. A refusal is a protocol.Error.
func (s *Store) Accept(ctx context.Context, from store.Machine, message protocol.Message) (recipient uuid.UUID, err error) {
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		a := acceptance{Queries: s.WithTx(tx), from: from, id: message.ID}
		var err error
		switch body := message.Body.(type) {
		case protocol.Question:
			recipient, err = a.question(ctx, body)
		case protocol.Detail:
			recipient, err = a.reply(ctx, message.Body, body.Question, protocol.StateSubmitted, body.Parts)
		case protocol.Update:
			recipient, err = a.reply(ctx, message.Body, body.Question, body.State, body.Parts)
		default:
			err = fmt.Errorf("a message of type %s is not stored", message.Body.Type())
		}
		return err
	})
	return recipient, err
}

// acceptance is the transaction that stores a message.
type acceptance struct {
	*store.Queries
	from store.Machine
	id   uuid.UUID
}

func (a acceptance) refuse(code protocol.Code, text string) error {
	return protocol.Error{ReplyTo: a.id, Code: code, Message: text}
}

func (a acceptance) question(ctx context.Context, question protocol.Question) (uuid.UUID, error) {
	// A machine that missed the confirmation sends its question again, even if the
	// team or the question changed since.
	if known, err := a.LockQuestion(ctx, a.id); err == nil && known.Question.AskerID == a.from.UserID {
		return known.Question.AnswererID, nil
	} else if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil(), fmt.Errorf("find a question: %w", err)
	}
	asker, err := a.FindMember(ctx, store.FindMemberParams{TeamID: question.Team, ID: a.from.UserID})
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil(), UnknownTeam(a.id)
	}
	if err != nil {
		return uuid.Nil(), fmt.Errorf("find a member: %w", err)
	}
	answerer, err := a.FindMemberByName(ctx, store.FindMemberByNameParams{TeamID: question.Team, Username: question.Teammate})
	if errors.Is(err, pgx.ErrNoRows) || err == nil && answerer.ID == asker.ID {
		return uuid.Nil(), a.refuse(protocol.CodeUnknownTeammate, "nobody else in this team has this name")
	}
	if err != nil {
		return uuid.Nil(), fmt.Errorf("find a teammate: %w", err)
	}

	if err := a.CreateThread(ctx, store.CreateThreadParams{
		ID: question.Thread, TeamID: question.Team, AskerID: asker.ID, AnswererID: answerer.ID,
	}); err != nil {
		return uuid.Nil(), fmt.Errorf("create a thread: %w", err)
	}
	thread, err := a.FindThread(ctx, question.Thread)
	if err != nil {
		return uuid.Nil(), fmt.Errorf("find a thread: %w", err)
	}
	people := []uuid.UUID{thread.AskerID, thread.AnswererID}
	if thread.TeamID != question.Team || !slices.Contains(people, asker.ID) || !slices.Contains(people, answerer.ID) {
		return uuid.Nil(), a.refuse(protocol.CodeUnavailableThread, "this thread cannot be used here")
	}
	if thread.ClosedAt != nil {
		return uuid.Nil(), a.refuse(protocol.CodeClosedThread, "this thread is closed")
	}

	created, err := a.CreateQuestion(ctx, store.CreateQuestionParams{
		ID: a.id, ThreadID: thread.ID, AskerID: asker.ID, AnswererID: answerer.ID, AskerMachineID: a.from.ID,
	})
	if err != nil {
		return uuid.Nil(), fmt.Errorf("create a question: %w", err)
	}
	if created == 0 {
		// The same question can arrive at the same time on two connections.
		if known, err := a.LockQuestion(ctx, a.id); err != nil || known.Question.AskerID == a.from.UserID {
			return known.Question.AnswererID, err
		}
		return uuid.Nil(), a.usedID()
	}
	// It reaches the teammate with the name of the one who asks.
	question.Teammate = asker.Username
	return answerer.ID, a.store(ctx, question, a.id, answerer.ID, protocol.StateSubmitted, question.Parts)
}

// reply stores a detail or an update, which changes the state of a question.
func (a acceptance) reply(ctx context.Context, body protocol.Body, id uuid.UUID, state protocol.State, parts []protocol.Part) (uuid.UUID, error) {
	unknown := a.refuse(protocol.CodeUnknownQuestion, "you take part in no question with this ID")
	found, err := a.LockQuestion(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil(), unknown
	}
	if err != nil {
		return uuid.Nil(), fmt.Errorf("find a question: %w", err)
	}
	question := found.Question
	recipient := question.AnswererID
	switch a.from.UserID {
	case question.AskerID:
	case question.AnswererID:
		recipient = question.AskerID
	default:
		return uuid.Nil(), unknown
	}
	// Before the other checks, because a message that comes again was accepted.
	if known, err := a.IsKnownMessage(ctx, store.IsKnownMessageParams{
		ID: a.id, SenderID: &a.from.UserID, QuestionID: id, State: string(state),
	}); err != nil || known {
		return recipient, err
	}
	if _, err := a.FindMember(ctx, store.FindMemberParams{TeamID: found.TeamID, ID: a.from.UserID}); errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil(), unknown
	} else if err != nil {
		return uuid.Nil(), fmt.Errorf("find a member: %w", err)
	}

	asks := a.from.UserID == question.AskerID
	if asks != (state == protocol.StateSubmitted || state == protocol.StateCanceled) {
		return uuid.Nil(), a.refuse(protocol.CodeRefusedState, "this change belongs to the other side of the question")
	}
	if !asks {
		if question.AnswererMachineID != nil && *question.AnswererMachineID != a.from.ID {
			return uuid.Nil(), a.refuse(protocol.CodeRefusedState, "another machine of yours took this question")
		}
		if err := a.ClaimQuestion(ctx, store.ClaimQuestionParams{ID: id, MachineID: a.from.ID, AnswererID: a.from.UserID}); err != nil {
			return uuid.Nil(), fmt.Errorf("claim a question: %w", err)
		}
	}
	changed, err := a.ChangeQuestionState(ctx, store.ChangeQuestionStateParams{ID: id, State: string(state), FromStates: names(state.From())})
	if err != nil {
		return uuid.Nil(), fmt.Errorf("change a question: %w", err)
	}
	if changed == 0 {
		return uuid.Nil(), a.refuse(protocol.CodeRefusedState, fmt.Sprintf("the question is %s, so it cannot become %s", question.State, state))
	}
	return recipient, a.store(ctx, body, id, recipient, state, parts)
}

// store keeps a message in the form that the recipient will get.
func (a acceptance) store(ctx context.Context, body protocol.Body, question, recipient uuid.UUID, state protocol.State, parts []protocol.Part) error {
	// A message that cannot be sent would block the ones after it.
	if _, err := protocol.Encode(protocol.Message{ID: a.id, Body: body}); err != nil {
		return a.refuse(protocol.CodeTooLarge, "the message is too large once it carries your name")
	}
	content, err := json.Marshal(parts)
	if err != nil {
		return err
	}
	created, err := a.CreateMessage(ctx, store.CreateMessageParams{
		ID: a.id, QuestionID: question, SenderID: &a.from.UserID, RecipientID: recipient, State: string(state), Parts: content,
	})
	if err != nil {
		return fmt.Errorf("create a message: %w", err)
	}
	if created == 0 {
		return a.usedID()
	}
	return nil
}

func (a acceptance) usedID() error {
	return a.refuse(protocol.CodeInvalid, "another message has this ID")
}

// UnknownTeam refuses a message that names a team its sender is not in. It is the
// same for a team that does not exist.
func UnknownTeam(message uuid.UUID) error {
	return protocol.Error{ReplyTo: message, Code: protocol.CodeUnknownTeam, Message: "you are in no team with this ID"}
}

// Next returns the oldest message that a machine still has to receive, or
// ErrNoMessage. A question that no machine took yet is only given to one that takes
// questions.
func (s *Store) Next(ctx context.Context, to store.Machine, takesQuestions bool) (protocol.Message, error) {
	row, err := s.NextMessage(ctx, store.NextMessageParams{PersonID: to.UserID, MachineID: to.ID, TakesQuestions: takesQuestions})
	if errors.Is(err, pgx.ErrNoRows) {
		return protocol.Message{}, ErrNoMessage
	}
	if err != nil {
		return protocol.Message{}, err
	}
	var parts []protocol.Part
	if err := json.Unmarshal(row.Parts, &parts); err != nil {
		return protocol.Message{}, fmt.Errorf("read the message %s: %w", row.ID, err)
	}
	message := protocol.Message{ID: row.ID}
	switch state := protocol.State(row.State); {
	case row.ID == row.QuestionID:
		message.Body = protocol.Question{Team: row.TeamID, Thread: row.ThreadID, Teammate: row.Asker, Parts: parts}
	case state == protocol.StateSubmitted:
		message.Body = protocol.Detail{Question: row.QuestionID, Parts: parts}
	default:
		message.Body = protocol.Update{Question: row.QuestionID, State: state, Parts: parts}
	}
	return message, nil
}

// Delivered remembers that a machine has a message. The first one that has a
// question is the only one that can answer it.
func (s *Store) Delivered(ctx context.Context, to store.Machine, message uuid.UUID) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		queries := s.WithTx(tx)
		// It does nothing for the other messages, which are not questions.
		if err := queries.ClaimQuestion(ctx, store.ClaimQuestionParams{ID: message, MachineID: to.ID, AnswererID: to.UserID}); err != nil {
			return err
		}
		return queries.SetDelivered(ctx, store.SetDeliveredParams{ID: message, PersonID: to.UserID, MachineID: to.ID})
	})
}

// Expire ends some of the questions that were asked before a date without getting
// an answer. It returns who asked them, and nobody once there are none left.
func (s *Store) Expire(ctx context.Context, before time.Time) ([]uuid.UUID, error) {
	reason, err := json.Marshal([]protocol.Part{{Text: "Nobody answered in time."}})
	if err != nil {
		return nil, err
	}
	return s.ExpireQuestions(ctx, store.ExpireQuestionsParams{Before: before, Reason: reason})
}

func names(states []protocol.State) []string {
	names := make([]string, len(states))
	for i, state := range states {
		names[i] = string(state)
	}
	return names
}
