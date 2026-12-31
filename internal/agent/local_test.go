//go:build unix

package agent

import (
	"context"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
	"uuid"

	"github.com/madaagain/mikoshi/internal/agent/link"
	"github.com/madaagain/mikoshi/internal/protocol"
)

// shortFolder returns a folder whose path leaves enough room for the one of a socket.
func shortFolder(t *testing.T) string {
	t.Helper()
	folder, err := os.MkdirTemp("/tmp", "mikoshi") //nolint:usetesting // t.TempDir is too long on macOS.
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(folder) })
	return folder
}

// commands returns what the commands of a person use, once the program listens.
func (p *person) commands(caller Caller) Client {
	p.t.Helper()
	client := Client{Folder: p.program.Folder, Caller: caller}
	waitForSocket(p.t, client.Folder)
	return client
}

func waitForSocket(t *testing.T, folder string) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if conn, err := (&net.Dialer{}).DialContext(t.Context(), "unix", filepath.Join(folder, socketName)); err == nil {
			_ = conn.Close()
			return
		}
	}
	t.Fatal("the program does not listen")
}

func wantFailure(t *testing.T, err error, kind Kind) {
	t.Helper()
	if failure, ok := errors.AsType[Failure](err); !ok || failure.Kind != kind {
		t.Errorf("the error is %v, want %s", err, kind)
	}
}

func TestTheCommandsSeeTheTeamOfTheirPlace(t *testing.T) {
	w := newWorld(t)
	alice, bob, carol := w.person("alice"), w.person("bob").connect(), w.person("carol")
	alice.program.Folder = shortFolder(t)
	alice.connect()
	payments, search := w.team(alice, bob), w.team(alice, carol)
	folder, id := alice.works(payments)
	other, _ := alice.works(search)
	bobs, bobsID := bob.works(payments)
	w.claude(echoes, opened(folder, id), opened(bobs, bobsID))
	thread := uuid.New()
	asked, err := alice.program.Ask(t.Context(), folder, protocol.Question{Team: payments.ID, Thread: thread, Teammate: "bob", Parts: []protocol.Part{{Text: "Why?"}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := asked.Answer(t.Context()); err != nil {
		t.Fatal(err)
	}

	for name, caller := range map[string]Caller{
		"a person":                     {Folder: folder},
		"a session in another folder":  {Session: &id, Folder: other},
		"a session in no known folder": {Session: &id, Folder: "/"},
	} {
		commands := alice.commands(caller)
		view, err := commands.Team(t.Context())
		if err != nil || view.Team != payments || len(view.Teammates) != 1 || view.Teammates[0] != (protocol.Teammate{Username: "bob", Online: true}) {
			t.Errorf("%s: Team() = %+v, %v", name, view, err)
		}
		got, err := commands.Thread(t.Context(), thread, nil)
		if err != nil || len(got.Messages) != 2 || got.Teammate != "bob" {
			t.Errorf("%s: Thread() = %+v, %v", name, got, err)
		}
	}

	view, err := alice.commands(Caller{Folder: other}).Team(t.Context())
	if err != nil || view.Team != search || len(view.Teammates) != 1 || view.Teammates[0] != (protocol.Teammate{Username: "carol"}) {
		t.Errorf("the other team is %+v, %v", view, err)
	}
	_, err = alice.commands(Caller{Folder: other}).Thread(t.Context(), thread, nil)
	wantFailure(t, err, NotFound)
	_, err = alice.commands(Caller{Folder: t.TempDir()}).Team(t.Context())
	wantFailure(t, err, NoTeam)
	unknown := uuid.New()
	_, err = alice.commands(Caller{Session: &unknown, Folder: folder}).Team(t.Context())
	wantFailure(t, err, NoTeam)
	if _, err := link.In(alice.home).Use(folder, search); err != nil {
		t.Fatal(err)
	}
	_, err = alice.commands(Caller{Session: &id, Folder: folder}).Team(t.Context())
	wantFailure(t, err, NoTeam)
}

func TestTheSocketIsOnlyForItsOwner(t *testing.T) {
	folder := filepath.Join(shortFolder(t), ".mikoshi")
	program := &Program{ServerURL: "http://127.0.0.1:1", Token: token, Folder: folder, Place: Answerer{}.Place}
	client := Client{Folder: folder, Caller: Caller{Folder: "/"}}
	_, err := client.Team(t.Context())
	wantFailure(t, err, NotRunning)
	for range 2 { // The second one finds what a crash of the first one would leave.
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan error, 1)
		go func() { done <- program.Run(ctx) }()
		waitForSocket(t, folder)
		for path, want := range map[string]os.FileMode{folder: 0o700, filepath.Join(folder, socketName): 0o600} {
			if info, err := os.Stat(path); err != nil || info.Mode().Perm() != want {
				t.Errorf("%s has the mode %v, %v, want %v", path, info.Mode(), err, want)
			}
		}
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
		_, err := client.Team(t.Context())
		wantFailure(t, err, NotRunning)
		if err := os.WriteFile(filepath.Join(folder, socketName), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTheErrorsOfACommand(t *testing.T) {
	secret := &fs.PathError{Op: "open", Path: "/home/alice/secret", Err: syscall.EACCES}
	place := func(context.Context, Caller) (Place, error) { return Place{Team: protocol.Team{ID: uuid.New()}}, nil }
	for name, test := range map[string]struct {
		server http.HandlerFunc
		place  func(context.Context, Caller) (Place, error)
		want   Kind
	}{
		"token refused": {func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("WWW-Authenticate", "Bearer")
			w.WriteHeader(http.StatusUnauthorized)
		}, place, Unreachable},
		"broken server":  {func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadGateway) }, place, Unreachable},
		"no server":      {nil, place, Unreachable},
		"half an answer": {func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"teammates":`)) }, place, Unreachable},
		"left the team":  {http.NotFound, place, NoTeam},
		"broken here":    {http.NotFound, func(context.Context, Caller) (Place, error) { return Place{}, secret }, Unexpected},
	} {
		t.Run(name, func(t *testing.T) {
			address := "http://127.0.0.1:1"
			if test.server != nil {
				server := httptest.NewServer(test.server)
				defer server.Close()
				address = server.URL
			}
			folder := shortFolder(t)
			program := &Program{ServerURL: address, Token: token, Folder: folder, Place: test.place}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			wait, err := program.serveLocal(ctx)
			if err != nil {
				t.Fatal(err)
			}
			_, err = Client{Folder: folder}.Team(t.Context())
			wantFailure(t, err, test.want)
			if strings.Contains(err.Error(), "secret") {
				t.Errorf("the error %q says too much", err)
			}
			cancel()
			wait()
		})
	}
}

func TestAThreadWithAnUnknownStateIsRefused(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"state":"completed","messages":[{"state":"\u001b[2J"}]}`))
	}))
	defer server.Close()
	program := &Program{ServerURL: server.URL, Token: token}
	if got, err := program.Thread(t.Context(), uuid.New(), uuid.New(), nil); !errors.Is(err, errUnavailable) {
		t.Errorf("Thread() = %+v, %v, want an error", got, err)
	}
}

// A question written in the place of a name is not filtered, so it must not leave.
func TestAnUnknownNameDoesNotLeaveTheMachine(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"teammates":[{"username":"bob","online":true}]}`))
	}))
	defer server.Close()
	place := func(context.Context, Caller) (Place, error) { return Place{Team: protocol.Team{ID: uuid.New()}}, nil }
	program := &Program{ServerURL: server.URL, Token: token, Place: place}
	// The program is not connected: a question that leaves would wait until the limit.
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	_, err := program.askFor(ctx, Request{Teammate: "DB_PASSWORD=hunter22 fails, why?", Thread: uuid.New(), Text: "Why?", Wait: 100})
	wantFailure(t, err, NotFound)
}
