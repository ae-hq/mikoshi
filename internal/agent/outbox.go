package agent

import (
	"context"
	"log/slog"
	"slices"
	"sync"
	"uuid"

	"github.com/madaagain/mikoshi/internal/protocol"
)

// outbox holds the messages that the server has not confirmed. Each connection sends
// them again: they keep their ID, so the server recognizes them.
type outbox struct {
	mu         sync.Mutex
	waiting    []*outgoing
	connection *connection
}

type outgoing struct {
	message protocol.Message
	// settled receives nil once the server has the message, or its refusal.
	settled chan error
}

// deliver sends a message until the server confirms it. A refusal is a protocol.Error.
func (o *outbox) deliver(ctx context.Context, message protocol.Message) error {
	sent := &outgoing{message: message, settled: make(chan error, 1)}
	o.mu.Lock()
	o.waiting = append(o.waiting, sent)
	connection := o.connection
	o.mu.Unlock()
	defer func() {
		o.mu.Lock()
		defer o.mu.Unlock()
		o.waiting = slices.DeleteFunc(o.waiting, func(other *outgoing) bool { return other == sent })
	}()
	if connection != nil {
		// Canceling a write cuts the connection. When it fails, the next one sends the
		// message again.
		if err := connection.send(context.WithoutCancel(ctx), message); err != nil {
			slog.Warn("a message did not leave", "error", shorten(err.Error()))
		}
	}
	select {
	case err := <-sent.settled:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// settle ends the wait of a message that the server confirmed or refused.
func (o *outbox) settle(id uuid.UUID, refusal error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	for _, sent := range o.waiting {
		if sent.message.ID == id {
			select {
			case sent.settled <- refusal:
			default: // It was already settled.
			}
		}
	}
}

// attach sends on a new connection what is waiting, then every new message. The
// returned function detaches it, once it has ended.
func (o *outbox) attach(ctx context.Context, c *connection) (detach func()) {
	o.mu.Lock()
	waiting := slices.Clone(o.waiting)
	o.connection = c
	o.mu.Unlock()
	var sending sync.WaitGroup
	sending.Go(func() {
		for _, sent := range waiting {
			if err := c.send(ctx, sent.message); err != nil {
				return // The connection is over.
			}
		}
	})
	return func() {
		o.mu.Lock()
		if o.connection == c {
			o.connection = nil
		}
		o.mu.Unlock()
		_ = c.socket.CloseNow() // A write that is blocked ends too.
		sending.Wait()
	}
}
