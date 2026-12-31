package agent

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"uuid"

	"github.com/madaagain/mikoshi/internal/agent/privacy"
	"github.com/madaagain/mikoshi/internal/protocol"
)

// asked holds the questions of this machine whose answer is expected.
type asked struct {
	mu        sync.Mutex
	questions map[uuid.UUID]*Asked
}

// Asked is a question that the server has.
type Asked struct {
	ID      uuid.UUID
	program *Program
	// last holds the newest state that ends the wait, until Answer returns it.
	last chan protocol.Update
}

var (
	errNotCleaned  = errors.New("the secrets of the question cannot be removed")
	errNotAMessage = errors.New("the question cannot be sent")
)

// Ask sends a question, without the secrets of the project of a folder, and returns once
// the server has it. The program must be running. A refusal is a protocol.Error.
func (p *Program) Ask(ctx context.Context, folder string, question protocol.Question) (*Asked, error) {
	parts := make([]protocol.Part, len(question.Parts))
	for i, part := range question.Parts {
		text, err := privacy.Clean(ctx, folder, part.Text)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", errNotCleaned, err)
		}
		parts[i].Text = text
	}
	question.Parts = parts
	message := protocol.New(question)
	if _, err := protocol.Encode(message); err != nil {
		return nil, fmt.Errorf("%w: %w", errNotAMessage, err)
	}
	sent := &Asked{ID: message.ID, program: p, last: make(chan protocol.Update, 1)}
	p.asked.mu.Lock()
	if p.asked.questions == nil {
		p.asked.questions = map[uuid.UUID]*Asked{}
	}
	p.asked.questions[message.ID] = sent // The answer can come before the confirmation.
	p.asked.mu.Unlock()
	if err := p.outbox.deliver(ctx, message); err != nil {
		sent.Forget()
		return nil, err
	}
	return sent, nil
}

// Answer waits for the end of the question, or for the detail that the agent needs. The
// text comes from another machine. Only one call can wait at a time.
func (a *Asked) Answer(ctx context.Context) (protocol.Update, error) {
	select {
	case update := <-a.last:
		return update, nil
	case <-ctx.Done():
		return protocol.Update{}, ctx.Err()
	}
}

// Forget stops waiting. The question itself continues, and the server keeps its answer.
func (a *Asked) Forget() {
	a.program.asked.mu.Lock()
	defer a.program.asked.mu.Unlock()
	delete(a.program.asked.questions, a.ID)
}

func (a *asked) tell(update protocol.Update) {
	if update.State == protocol.StateWorking {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if question := a.questions[update.Question]; question != nil {
		select {
		case <-question.last: // Nobody read it, and it is out of date.
		default:
		}
		question.last <- update
	}
}
