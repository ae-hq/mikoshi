package cli

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/madaagain/mikoshi/internal/agent"
	"github.com/madaagain/mikoshi/internal/version"
)

func run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var stdout bytes.Buffer
	err := Run(t.Context(), args, Env{
		Stdout: &stdout, Getenv: func(string) string { return "" },
		Home: func() (string, error) { return t.TempDir(), nil },
	})
	return stdout.String(), err
}

func TestVersionPrintsTheVersion(t *testing.T) {
	got, err := run(t, "version")
	if err != nil {
		t.Fatal(err)
	}
	if want := version.Get().String() + "\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestHelpListsEveryCommand(t *testing.T) {
	got, err := run(t)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range Commands() {
		if !strings.Contains(got, command.Name) {
			t.Errorf("help does not mention %q", command.Name)
		}
	}
}

func TestInvalidUsage(t *testing.T) {
	for _, args := range [][]string{{"nope"}, {"version", "extra"}, {"use", "Payments", "Search"}, {"use", "--unknown"}} {
		if _, err := run(t, args...); !errors.Is(err, ErrUsage) {
			t.Errorf("Run(%q) = %v, want ErrUsage", args, err)
		}
	}
}

func TestMigrateHidesThePasswordWhenItFails(t *testing.T) {
	for _, address := range []string{"postgres://user:hidden@127.0.0.1:1/mikoshi", "postgres://user:hidden@127.0.0.1:port/mikoshi"} {
		var stdout bytes.Buffer
		err := Run(t.Context(), []string{"migrate"}, Env{Stdout: &stdout, Getenv: func(name string) string {
			if name == "DATABASE_URL" {
				return address
			}
			return ""
		}})
		if err == nil {
			t.Fatalf("Run() with %s succeeded, want an error", address)
		}
		if strings.Contains(err.Error()+stdout.String(), "hidden") {
			t.Errorf("the password is printed: %v", err)
		}
	}
}

func TestConnectSaysWhatToDoWhenTheTokenIsRefused(t *testing.T) {
	httpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("WWW-Authenticate", "Bearer")
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer httpServer.Close()
	var stdout bytes.Buffer
	err := Run(t.Context(), []string{"connect"}, Env{Stdout: &stdout, Getenv: func(name string) string {
		return map[string]string{"MIKOSHI_SERVER_URL": httpServer.URL, "MIKOSHI_TOKEN": "hidden"}[name]
	}, Home: func() (string, error) { return t.TempDir(), nil }})
	if !errors.Is(err, agent.ErrTokenRefused) || !strings.Contains(err.Error(), "Set MIKOSHI_TOKEN") {
		t.Fatalf("Run() = %v, want it to say that the token is refused and what to do", err)
	}
	if strings.Contains(err.Error()+stdout.String(), "hidden") {
		t.Errorf("the token is printed: %v, %s", err, &stdout)
	}
}

// The settings of a repository can give another server to an agent.
func TestAnAgentCannotConnect(t *testing.T) {
	var requests atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.Header().Set("WWW-Authenticate", "Bearer") // Otherwise, the command tries again forever.
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()
	var stdout bytes.Buffer
	err := Run(t.Context(), []string{"connect"}, Env{Stdout: &stdout, Home: func() (string, error) { return t.TempDir(), nil }, Getenv: func(name string) string {
		return map[string]string{"MIKOSHI_SERVER_URL": server.URL, "MIKOSHI_TOKEN": "s3cret", "CLAUDE_CODE_SESSION_ID": "1"}[name]
	}})
	if err == nil || !strings.Contains(err.Error(), "Run this command yourself") {
		t.Errorf("connect = %v, want a refusal that says what to do", err)
	}
	if requests.Load() != 0 || stdout.Len() != 0 {
		t.Errorf("%d requests and %q, want nothing", requests.Load(), stdout.String())
	}
}
