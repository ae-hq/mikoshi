// Package agent is the local program that runs on each developer's machine.
//
// It keeps the machine connected to the server, answers the questions of the teammates,
// and sends the ones of this machine.
package agent

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"math/big"
	"net"
	"time"

	"github.com/madaagain/mikoshi/internal/protocol"
)

const (
	// The wait before a new attempt doubles from one to the other.
	minWait = time.Second
	maxWait = time.Minute
)

// These errors end the program, because connecting again would change nothing.
var (
	ErrTokenRefused       = errors.New("the server refused the token of this machine, which is unknown or revoked")
	ErrAlreadyRunning     = errors.New("this program already runs on this machine, with the same token")
	ErrUnsupportedVersion = errors.New("the server and this program do not use the same version of the protocol, so the older one must be updated")
)

// errReplaced means that another program uses the token of this machine.
var errReplaced = errors.New("another program connected with the token of this machine")

// Program is the local program of one machine.
type Program struct {
	// ServerURL must use HTTPS outside this machine, because the token goes there.
	ServerURL string
	Token     string
	// Answer answers a question that the machine receives. It returns the final state
	// of the question, and a text that can leave the machine.
	Answer func(ctx context.Context, question protocol.Question) (protocol.State, string)
	// Pending is the folder where the questions wait for their answer, so that a crash
	// or a restart loses none. Each server and token has its own folder in it.
	Pending string

	outbox  outbox
	answers answers
	asked   asked

	// dialer replaces the network in tests.
	dialer func(ctx context.Context, network, address string) (net.Conn, error)
}

// Run keeps the machine connected until ctx is canceled. It only returns an
// error when connecting again is useless.
func (p *Program) Run(ctx context.Context) error {
	// Two programs would answer the same questions.
	unlock, err := lock(p.folder() + ".lock")
	if errors.Is(err, ErrAlreadyRunning) {
		return err
	}
	if err != nil {
		slog.Error("the questions that wait cannot be kept on the disk", "error", err)
	}
	defer unlock()
	ctx, cancel := context.WithCancel(ctx)
	// No copy of a session outlives the program.
	defer p.answers.work.Wait()
	defer cancel()
	p.resume(ctx)
	wait := minWait
	for {
		lasted, err := p.connect(ctx)
		if ctx.Err() != nil {
			return nil
		}
		if errors.Is(err, ErrTokenRefused) || errors.Is(err, ErrUnsupportedVersion) {
			return err
		}
		// A server that accepts connections and drops them at once must not be
		// called every second.
		if lasted >= maxWait {
			wait = minWait
		}
		// Two programs with the same token would take each other's place in a loop.
		if errors.Is(err, errReplaced) {
			wait = maxWait
		}
		pause := randomize(wait)
		slog.Warn("not connected", "error", shorten(err.Error()), "retry_in", pause.Round(time.Millisecond))
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(pause):
		}
		wait = min(2*wait, maxWait)
	}
}

// randomize returns between half of wait and all of it, so that the machines do
// not all come back at the same time after a restart of the server.
func randomize(wait time.Duration) time.Duration {
	half := wait / 2
	random, err := rand.Int(rand.Reader, big.NewInt(int64(half)+1))
	if err != nil {
		return wait
	}
	return half + time.Duration(random.Int64())
}
