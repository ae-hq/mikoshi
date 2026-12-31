package agent

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"
	"uuid"

	"github.com/madaagain/mikoshi/internal/protocol"
)

// The commands of this machine talk to the program with HTTP, over a socket in the home
// folder of its owner. They never have the token.

// socketName is short, because the path of a socket has a limit of about 100 bytes.
const socketName = "connect.sock"

const (
	teamPath   = "/team"
	threadPath = "/thread"
	askPath    = "/ask"
	closePath  = "/close"

	// maxRequestSize covers the largest message, once written in JSON.
	maxRequestSize = 8 * protocol.MaxSize
	localTimeout   = 10 * time.Second
)

// Kind says what went wrong, for a program.
type Kind string

// Every kind of failure.
const (
	NotRunning  Kind = "not_running"
	NoTeam      Kind = "no_team"
	Unreachable Kind = "unreachable"
	NotFound    Kind = "not_found"
	Closed      Kind = "closed_thread"
	NoAnswer    Kind = "no_answer"
	Refused     Kind = "refused"
	Unexpected  Kind = "unexpected"
)

// Failure is an error for the one who runs a command. It says what to do next.
type Failure struct {
	Kind    Kind   `json:"kind"`
	Message string `json:"message"`
}

func (f Failure) Error() string { return f.Message }

// TeamView is what a caller sees of their team.
type TeamView struct {
	Team      protocol.Team       `json:"team"`
	Teammates []protocol.Teammate `json:"teammates"`
}

type teamRequest struct {
	Caller Caller `json:"caller"`
}

type threadRequest struct {
	Caller Caller     `json:"caller"`
	Thread uuid.UUID  `json:"thread"`
	Before *uuid.UUID `json:"before,omitzero"`
}

// serveLocal answers the commands until ctx is canceled. The returned function waits for
// the end.
func (p *Program) serveLocal(ctx context.Context) (wait func(), err error) {
	nothing := func() {}
	path := filepath.Join(p.Folder, socketName)
	// A crash leaves the socket. This program holds the lock, so no other one uses it.
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nothing, err
	}
	var config net.ListenConfig
	listener, err := config.Listen(ctx, "unix", path)
	if err != nil {
		return nothing, err
	}
	// The folder is already closed to others. This protects it twice.
	if err := os.Chmod(path, 0o600); err != nil {
		return nothing, errors.Join(err, listener.Close())
	}
	mux := http.NewServeMux()
	mux.HandleFunc(http.MethodPost+" "+teamPath, handle(func(ctx context.Context, request teamRequest) (TeamView, error) {
		place, err := p.Place(ctx, request.Caller)
		if err != nil {
			return TeamView{}, err
		}
		teammates, err := p.teammates(ctx, place.Team.ID)
		return TeamView{Team: place.Team, Teammates: teammates}, explainTeam(err)
	}))
	mux.HandleFunc(http.MethodPost+" "+threadPath, handle(func(ctx context.Context, request threadRequest) (protocol.Thread, error) {
		place, err := p.Place(ctx, request.Caller)
		if err != nil {
			return protocol.Thread{}, err
		}
		thread, err := p.Thread(ctx, place.Team.ID, request.Thread, request.Before)
		return thread, explainThread(err)
	}))
	mux.HandleFunc(http.MethodPost+" "+closePath, handle(func(ctx context.Context, request threadRequest) (protocol.Thread, error) {
		place, err := p.Place(ctx, request.Caller)
		if err != nil {
			return protocol.Thread{}, err
		}
		thread, err := p.closeThread(ctx, place.Team.ID, request.Thread)
		return thread, explainThread(err)
	}))
	mux.HandleFunc(http.MethodPost+" "+askPath, handle(p.askFor))
	local := &http.Server{
		Handler: mux, ReadTimeout: localTimeout,
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := local.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
			slog.Error("answer the commands of this machine", "error", err)
		}
	}()
	stop := context.AfterFunc(ctx, func() { _ = local.Close() })
	return func() {
		<-done
		stop()
	}, nil
}

func explainTeam(err error) error {
	if errors.Is(err, errNotFound) {
		return Failure{NoTeam, "The owner of this machine is no longer in the team of this folder. They can choose another one with \"mikoshi use <team>\", in a terminal."}
	}
	return err
}

func explainThread(err error) error {
	if errors.Is(err, errNotFound) {
		return Failure{NotFound, "You take part in no thread with this ID in the team of this folder. Check the ID."}
	}
	return err
}

// handle reads the request of a command, and writes its answer or a Failure.
func handle[Request, Answer any](answer func(context.Context, Request) (Answer, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request Request
		err := json.UnmarshalRead(http.MaxBytesReader(w, r.Body, maxRequestSize), &request)
		if err != nil {
			err = Failure{Unexpected, "The program did not understand the command. Start \"mikoshi connect\" again if Mikoshi was updated."}
		}
		var body any
		if err == nil {
			body, err = answer(r.Context(), request)
		}
		status := http.StatusOK
		if err != nil {
			body, status = explainFailed(err), http.StatusBadGateway
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if err := json.MarshalWrite(w, body); err != nil {
			slog.Warn("answer a command", "error", err)
		}
	}
}

// explainFailed hides the errors that are not made for the caller, which can be an agent:
// they stay in the logs.
func explainFailed(err error) Failure {
	if failure, ok := errors.AsType[Failure](err); ok {
		return failure
	}
	slog.Error("answer a command", "error", shorten(err.Error()))
	if errors.Is(err, ErrTokenRefused) {
		return Failure{Unreachable, "The server refused the token of this machine. Its owner must give a valid one to \"mikoshi connect\"."}
	}
	if errors.Is(err, errUnavailable) {
		return Failure{Unreachable, "The server cannot be reached for now. Try again later."}
	}
	return Failure{Unexpected, "Something went wrong on this machine. The logs of \"mikoshi connect\" say what."}
}
