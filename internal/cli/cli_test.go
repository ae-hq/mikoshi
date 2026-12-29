package cli

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/madaagain/mikoshi/internal/version"
)

func run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var stdout bytes.Buffer
	err := Run(t.Context(), args, Env{Stdout: &stdout, Getenv: func(string) string { return "" }})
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
	for _, args := range [][]string{{"nope"}, {"version", "extra"}} {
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
