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
	"path/filepath"
	"time"
	"uuid"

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
	ErrAlreadyRunning     = errors.New("this program already runs on this machine")
	ErrUnsupportedVersion = errors.New("the server and this program do not use the same version of the protocol, so the older one must be updated")
)

// errReplaced means that another program uses the token of this machine.
var errReplaced = errors.New("another program connected with the token of this machine")

// Program is the local program of one machine.
type Program struct {
	// ServerURL must use HTTPS outside this machine, because the token goes there.
	ServerURL string
	Token     string
	// Answer answers a question that the machine receives, given with its ID. It returns
	// the final state of the question, and a text that can leave the machine.
	Answer func(ctx context.Context, id uuid.UUID, question protocol.Question) (protocol.State, string)
	// Place finds the team of a command, and the folder of its project. Without it, the
	// program does not answer the commands of this machine.
	Place func(ctx context.Context, caller Caller) (Place, error)
	// Folder is where the program keeps the questions that wait for their answer, so
	// that a crash or a restart loses none, and where the commands reach it. Only one
	// program can run with a folder.
	Folder string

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
	unlock, err := lock(filepath.Join(p.Folder, "connect.lock"))
	if errors.Is(err, ErrAlreadyRunning) {
		return err
	}
	locked := err == nil
	if !locked {
		slog.Error("the program cannot use its folder: the questions that wait are not kept, and the commands do not work", "error", err)
	}
	defer unlock()
	ctx, cancel := context.WithCancel(ctx)
	if p.Place != nil && locked {
		wait, err := p.serveLocal(ctx)
		if err != nil {
			slog.Error("the commands of this machine cannot reach the program", "error", err)
		}
		defer wait()
	}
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
