package cli

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"uuid"

	"github.com/madaagain/mikoshi/internal/agent"
	"github.com/madaagain/mikoshi/internal/agent/link"
	"github.com/madaagain/mikoshi/internal/protocol"
)

// person runs commands in their projects, with a fake server that knows their teams.
type person struct {
	t         *testing.T
	home      string
	teams     []protocol.Team
	variables map[string]string
}

func newPerson(t *testing.T, teams ...protocol.Team) *person {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	p := &person{t: t, home: home, teams: teams}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.MarshalWrite(w, protocol.Teams{Teams: p.teams})
	}))
	t.Cleanup(server.Close)
	p.variables = map[string]string{"MIKOSHI_SERVER_URL": server.URL, "MIKOSHI_TOKEN": "a-token"}
	return p
}

func (p *person) use(folder string, args ...string) (string, error) {
	p.t.Helper()
	path := filepath.Join(p.home, folder)
	if err := os.MkdirAll(path, 0o700); err != nil {
		p.t.Fatal(err)
	}
	p.t.Chdir(path)
	var stdout bytes.Buffer
	err := Run(p.t.Context(), append([]string{"use"}, args...), Env{
		Stdout: &stdout,
		Getenv: func(name string) string { return p.variables[name] },
		Home:   func() (string, error) { return p.home, nil },
	})
	return stdout.String(), err
}

func (p *person) linked(folder string) string {
	p.t.Helper()
	links, err := link.In(p.home).Read()
	if err != nil {
		p.t.Fatal(err)
	}
	found, err := links.Find(filepath.Join(p.home, folder))
	if errors.Is(err, link.ErrNoLink) {
		return ""
	}
	if err != nil {
		p.t.Fatal(err)
	}
	return found.Team.ID.String()
}

func wantText(t *testing.T, got string, err error, want ...string) {
	t.Helper()
	if err != nil {
		got += err.Error()
	}
	for _, text := range want {
		if !strings.Contains(got, text) {
			t.Errorf("got %q, want it to contain %q", got, text)
		}
	}
}

func TestUse(t *testing.T) {
	payments, search := protocol.Team{ID: uuid.New(), Name: "Payments"}, protocol.Team{ID: uuid.New(), Name: "Search"}
	p := newPerson(t, payments, search)

	got, err := p.use("a")
	wantText(t, got, err, "linked to no team", `"Payments"`, `"Search"`, search.ID.String())
	if err != nil {
		t.Errorf("use = %v, want nil", err)
	}

	got, err = p.use("a", "payments")
	wantText(t, got, err, filepath.Join(p.home, "a"), `"Payments"`)
	if err != nil || p.linked("a") != payments.ID.String() || strings.Contains(got, "sessions") {
		t.Errorf("use payments = %q, %v, and the team is %s", got, err, p.linked("a"))
	}
	got, err = p.use("a/src")
	wantText(t, got, err, `linked to "Payments"`, "by the link of "+strconv.Quote(filepath.Join(p.home, "a")))

	got, err = p.use("a", search.ID.String())
	wantText(t, got, err, "sessions that you started here for another team")
	if err != nil || p.linked("a") != search.ID.String() {
		t.Errorf("use by ID = %v, and the team is %s", err, p.linked("a"))
	}
}

func TestUseRefusesAnUnclearTeam(t *testing.T) {
	first, second := protocol.Team{ID: uuid.New(), Name: "Payments"}, protocol.Team{ID: uuid.New(), Name: "payments"}
	p := newPerson(t, first, second)
	got, err := p.use("a", "Payments")
	wantText(t, got, err, "several", first.ID.String(), second.ID.String())
	got, err = p.use("a", "Search")
	wantText(t, got, err, `no team named "Search"`, `"Payments"`)
	got, err = p.use("a", uuid.New().String())
	wantText(t, got, err, "no team with the ID")
	if p.linked("a") != "" {
		t.Error("a link was made")
	}
	if _, err := p.use("a", second.ID.String()); err != nil || p.linked("a") != second.ID.String() {
		t.Errorf("use by ID = %v, and the team is %s", err, p.linked("a"))
	}
}

func TestUseRemoveInABrokenWorktree(t *testing.T) {
	p := newPerson(t, protocol.Team{ID: uuid.New(), Name: "Payments"})
	if _, err := p.use("fix", "Payments"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.home, "fix/.git"), []byte("gitdir: /missing\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := p.use("fix", "--remove")
	if err != nil {
		t.Errorf("remove = %v, want nil", err)
	}
	wantText(t, got, err, "is removed", "git worktree repair")
}

// Other people choose the names of the teams.
func TestUseWithOddNames(t *testing.T) {
	left := uuid.New()
	p := newPerson(t, protocol.Team{ID: uuid.New(), Name: left.String()}, protocol.Team{ID: uuid.New(), Name: "\t"}, protocol.Team{ID: uuid.New(), Name: "--remove"})
	for _, arg := range []string{left.String(), "", " ", "--remove"} {
		if got, err := p.use("a", arg); err == nil || p.linked("a") != "" {
			t.Errorf("use %q = %q, %v, and the team is %q, want an error", arg, got, err, p.linked("a"))
		}
	}
}

func TestUseWarnsAboutTheSessionsOfThePast(t *testing.T) {
	p := newPerson(t, protocol.Team{ID: uuid.New(), Name: "Payments"}, protocol.Team{ID: uuid.New(), Name: "Search"})
	for _, step := range []struct {
		arg   string
		warns bool
	}{{"Payments", false}, {"--remove", false}, {"Payments", false}, {"--remove", false}, {"Search", true}} {
		got, err := p.use("a", step.arg)
		if err != nil || strings.Contains(got, "Start new ones") != step.warns {
			t.Errorf("use %s = %q, %v, want a warning: %t", step.arg, got, err, step.warns)
		}
	}
}

func TestUseAfterLeavingTheTeam(t *testing.T) {
	p := newPerson(t, protocol.Team{ID: uuid.New(), Name: "Payments"})
	if _, err := p.use("a", "Payments"); err != nil {
		t.Fatal(err)
	}
	p.teams = nil
	got, err := p.use("a")
	if err == nil {
		t.Error("use succeeded, want an error")
	}
	wantText(t, got, err, "no longer in", "mikoshi use <team>", "--remove")
}

func TestUseRemove(t *testing.T) {
	p := newPerson(t, protocol.Team{ID: uuid.New(), Name: "Payments"}, protocol.Team{ID: uuid.New(), Name: "Search"})
	if _, err := p.use("a", "--remove"); !errors.Is(err, link.ErrNoLink) {
		t.Errorf("remove nothing = %v, want ErrNoLink", err)
	}
	for folder, team := range map[string]string{"a": "Payments", "a/src": "Search"} {
		if _, err := p.use(folder, team); err != nil {
			t.Fatal(err)
		}
	}
	// The server is not needed to leave Mikoshi.
	p.variables = nil
	got, err := p.use("a/src/api", "--remove")
	wantText(t, got, err, "no link of its own", filepath.Join(p.home, "a/src"))
	got, err = p.use("a/src", "--remove")
	wantText(t, got, err, "now follows the link of "+strconv.Quote(filepath.Join(p.home, "a"))+",")
	got, err = p.use("a", "--remove")
	wantText(t, got, err, "linked to no team")
	if err != nil || p.linked("a/src") != "" {
		t.Errorf("remove = %v, and the team is %s", err, p.linked("a/src"))
	}
}

func TestAnAgentCannotChangeALink(t *testing.T) {
	p := newPerson(t, protocol.Team{ID: uuid.New(), Name: "Payments"}, protocol.Team{ID: uuid.New(), Name: "Search"})
	if _, err := p.use("a", "Payments"); err != nil {
		t.Fatal(err)
	}
	before := p.linked("a")
	p.variables["CLAUDE_CODE_SESSION_ID"] = "1"
	for _, arg := range []string{"Search", "--remove"} {
		if _, err := p.use("a", arg); err == nil || p.linked("a") != before {
			t.Errorf("use %s = %v, and the team is %s, want no change", arg, err, p.linked("a"))
		}
	}
	// A repository can choose the server of an agent, so it must not get the token.
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("the server was called")
	}))
	defer server.Close()
	p.variables["MIKOSHI_SERVER_URL"] = server.URL
	if got, err := p.use("a"); err != nil || !strings.Contains(got, `linked to "Payments"`) {
		t.Errorf("use = %q, %v, want the link", got, err)
	}
}

func TestUseHidesWhatANameCouldDoToTheTerminal(t *testing.T) {
	p := newPerson(t, protocol.Team{ID: uuid.New(), Name: "\x1b[2JPayments"})
	if got, err := p.use("a"); err != nil || strings.Contains(got, "\x1b") {
		t.Errorf("use = %q, %v, want no escape code", got, err)
	}
}

func TestUseSaysWhatIsWrongWithTheToken(t *testing.T) {
	p := newPerson(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("WWW-Authenticate", "Bearer")
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()
	p.variables["MIKOSHI_SERVER_URL"] = server.URL
	got, err := p.use("a", "Payments")
	if !errors.Is(err, agent.ErrTokenRefused) || strings.Contains(got+err.Error(), "a-token") {
		t.Errorf("use = %q, %v, want ErrTokenRefused without the token", got, err)
	}
	wantText(t, got, err, "Set MIKOSHI_TOKEN")
}
