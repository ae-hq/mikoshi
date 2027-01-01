package server

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/madaagain/mikoshi/internal/protocol"
	"github.com/madaagain/mikoshi/internal/server/database"
)

// expiryInterval is how often the server looks for what expired.
const expiryInterval = time.Minute

// deliver sends to a machine the messages that wait for it, one at a time and in
// order. The next one leaves once the machine confirmed the previous one. A message
// that is not confirmed is sent again on the next connection.
func (s *server) deliver(ctx context.Context, connection *connection) error {
	// The hello of the server comes first.
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-connection.greeted:
	}
	for {
		if connection.deliverable() {
			message, err := s.next(ctx, connection)
			switch {
			case err == nil:
				connection.expect(message.ID)
				if err := connection.sendMessage(context.WithoutCancel(ctx), message); err != nil {
					return err
				}
			case !errors.Is(err, database.ErrNoMessage):
				// The next ping wakes this loop again.
				slog.Error("find the next message of a machine", "error", err)
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-connection.awake:
		}
	}
}

// expire ends the questions that nobody answered in time, and forgets the old sessions and
// codes, until ctx is done.
func (s *server) expire(ctx context.Context, after time.Duration) {
	ticker := time.NewTicker(expiryInterval)
	defer ticker.Stop()
	for {
		s.expireBefore(ctx, time.Now().Add(-after))
		s.forget(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *server) expireBefore(ctx context.Context, before time.Time) {
	for ctx.Err() == nil {
		// Canceling a query closes its connection to the database.
		query, cancel := context.WithTimeout(context.WithoutCancel(ctx), queryTimeout)
		askers, err := s.database.Expire(query, before)
		cancel()
		if err != nil {
			slog.Error("end the questions without an answer", "error", err)
		}
		if len(askers) == 0 {
			return
		}
		for _, asker := range askers {
			s.connections.wake(asker)
		}
	}
}

func (s *server) forget(ctx context.Context) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), queryTimeout)
	defer cancel()
	if err := s.database.Forget(ctx); err != nil {
		slog.Error("forget the old sessions and codes", "error", err)
	}
}

func (s *server) next(ctx context.Context, connection *connection) (protocol.Message, error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), queryTimeout)
	defer cancel()
	return s.database.Next(ctx, connection.machine, s.connections.takesQuestions(connection))
}
