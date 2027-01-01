//go:build unix

package cli

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json/v2"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/madaagain/mikoshi/internal/agent"
	"github.com/madaagain/mikoshi/internal/agent/link"
	"github.com/madaagain/mikoshi/internal/protocol"
	"github.com/madaagain/mikoshi/internal/server"
	"github.com/madaagain/mikoshi/internal/server/database"
	"github.com/madaagain/mikoshi/internal/server/database/databasetest"
	"github.com/madaagain/mikoshi/internal/server/database/store"
)

// colleague runs the commands on their own machine, in the folder of a session.
type colleague struct {
	t       *testing.T
	name    string
	env     map[string]string
	home    string
	folder  string
	session uuid.UUID
}

// office starts a server with a team of three people, who each have an open session.
// The copies of the sessions run a script.
func office(t *testing.T, script string) (alice, bob, carol *colleague) {
	t.Helper()
	address := databasetest.New(t)
	if _, err := database.Migrate(t.Context(), address); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(t.Context(), address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	var config net.ListenConfig
	listener, err := config.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	data := database.NewStore(pool)
	background(t, func(ctx context.Context) error {
		return server.Serve(ctx, listener, data, server.Settings{QuestionExpiry: time.Hour})
	})

	team, err := data.CreateTeam(t.Context(), "Payments")
	if err != nil {
		t.Fatal(err)
	}
	var people []*colleague
	var sessions []string
	for _, name := range []string{"alice", "bob", "carol"} {
		user, err := data.CreateUser(t.Context(), store.CreateUserParams{Username: name, Email: name + "@example.com"})
		if err != nil {
			t.Fatal(err)
		}
		if err := data.AddTeamMember(t.Context(), store.AddTeamMemberParams{TeamID: team.ID, UserID: user.ID, Role: "member"}); err != nil {
			t.Fatal(err)
		}
		token := rand.Text()
		hash := sha256.Sum256([]byte(token))
		if _, err := data.CreateMachine(t.Context(), store.CreateMachineParams{UserID: user.ID, Name: "laptop", TokenHash: hash[:]}); err != nil {
			t.Fatal(err)
		}
		p := &colleague{t: t, name: name, home: shortHome(t), session: uuid.New()}
		p.env = map[string]string{"MIKOSHI_SERVER_URL": "http://" + listener.Addr().String(), "MIKOSHI_TOKEN": token}
		if p.folder, err = filepath.EvalSymlinks(t.TempDir()); err != nil {
			t.Fatal(err)
		}
		if _, err := link.In(p.home).Use(p.folder, protocol.Team{ID: team.ID, Name: team.Name}); err != nil {
			t.Fatal(err)
		}
		conversation := filepath.Join(p.home, ".claude", "projects", "a", p.session.String()+".jsonl")
		if err := os.MkdirAll(filepath.Dir(conversation), 0o700); err != nil {
			t.Fatal(err)
		}
		line := fmt.Sprintf(`{"timestamp":%q,"cwd":%q}`, time.Now().Format(time.RFC3339Nano), p.folder)
		if err := os.WriteFile(conversation, []byte(line+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		people = append(people, p)
		sessions = append(sessions, fmt.Sprintf(`{"sessionId":"%s","cwd":"%s","name":"work"}`, p.session, p.folder))
	}
	claude := fmt.Sprintf("#!/bin/sh\ncase \"$1\" in\n--version) echo '2.1.358 (Claude Code)' ;;\nagents) echo '[%s]' ;;\n*) %s ;;\nesac\n",
		strings.Join(sessions, ","), script)
	path := t.TempDir()
	//nolint:gosec // A command has to be executable.
	if err := os.WriteFile(filepath.Join(path, "claude"), []byte(claude), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", path+":/usr/bin:/bin")
	return people[0], people[1], people[2]
}

func shortHome(t *testing.T) string {
	t.Helper()
	home, err := os.MkdirTemp("/tmp", "mikoshi") //nolint:usetesting // t.TempDir is too long for a socket on macOS.
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(home) })
	return home
}

func background(t *testing.T, run func(context.Context) error) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.WithoutCancel(t.Context()))
	done := make(chan error, 1)
	go func() { done <- run(ctx) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})
}

// connect runs the local program until the end of the test, and waits until the server
// sees it.
func (p *colleague) connect(observer *colleague) {
	p.t.Helper()
	background(p.t, func(ctx context.Context) error {
		return Run(ctx, []string{"connect"}, p.environment(&bytes.Buffer{}, ""))
	})
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if observer == nil {
			if _, err := p.run("", "team"); err == nil {
				return
			}
		} else if got, _ := observer.run("", "team"); strings.Contains(got, fmt.Sprintf("%q: online", p.name)) {
			return
		}
	}
	p.t.Fatalf("%s is not online", p.name)
}

func (p *colleague) environment(stdout *bytes.Buffer, stdin string) Env {
	return Env{
		Stdin: strings.NewReader(stdin), Stdout: stdout,
		Getenv: func(name string) string { return p.env[name] },
		Home:   func() (string, error) { return p.home, nil },
	}
}

// run runs a command like Claude Code does, in the session of the person.
func (p *colleague) run(stdin string, args ...string) (string, error) {
	var stdout bytes.Buffer
	env := p.environment(&stdout, stdin)
	env.Getenv = p.inSession
	err := Run(p.t.Context(), args, env)
	return stdout.String(), err
}

func (p *colleague) must(stdin string, args ...string) string {
	p.t.Helper()
	got, err := p.run(stdin, args...)
	if err != nil {
		p.t.Fatalf("%s: %q = %q, %v", p.name, args, got, err)
	}
	return got
}

func (p *colleague) refused(code int, stdin string, args ...string) string {
	p.t.Helper()
	got, err := p.run(stdin, args...)
	if ExitCodeOf(err) != code {
		p.t.Errorf("%s: %q = %q, %v, want the code %d", p.name, args, got, err, code)
	}
	return got
}

var threadID = regexp.MustCompile(`(?:thread|mikoshi read) ([0-9a-f-]{36})`)

func threadIn(t *testing.T, output string) string {
	t.Helper()
	found := threadID.FindStringSubmatch(output)
	if found == nil {
		t.Fatalf("no thread in %q", output)
	}
	return found[1]
}

// keeps writes in a file what a copy receives, and answers.
func keeps(file string) string {
	return `cat > "` + file + `"; echo '{"type":"result","subtype":"success","result":"The bank asks for it."}'`
}

func TestAConversationBetweenTwoPeople(t *testing.T) {
	received := filepath.Join(t.TempDir(), "received")
	alice, bob, carol := office(t, keeps(received))
	alice.connect(nil)
	bob.connect(alice)
	carol.connect(alice)
	prompt := func() string {
		data, err := os.ReadFile(received) //nolint:gosec // The test chose this path.
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}

	const text = "Why does `retry()` stop at $MAX?\n\n\"It's\" 100% \\n odd: é 😀 $(rm -rf /)\n"
	got := alice.must(text, "ask", "Bob")
	if !strings.HasPrefix(got, "\"bob\", thread ") || !strings.Contains(got, ": completed\n") || !strings.HasSuffix(got, "\n  The bank asks for it.\n") {
		t.Errorf("ask = %q", got)
	}
	if !strings.HasSuffix(prompt(), "\n\n"+text) || strings.Contains(prompt(), "The conversation so far") {
		t.Errorf("the copy received %q, want the text unchanged", prompt())
	}
	thread := threadIn(t, got)

	alice.must("And for other banks?", "reply", thread)
	want := "\n\n\"alice\" asked:\n  " + strings.ReplaceAll(text, "\n", "\n  ") + "\n\n\"bob\" answered:\n  The bank asks for it.\n\nThe new question, until the end:\n\nAnd for other banks?"
	if !strings.HasSuffix(prompt(), want) {
		t.Errorf("the copy received %q, want %q at the end", prompt(), want)
	}
	// The other one can ask too.
	if got := bob.must("Is it fixed?", "reply", thread); !strings.HasPrefix(got, "\"alice\", thread "+thread) {
		t.Errorf("reply = %q", got)
	}
	if got := bob.must("", "read", thread); strings.Count(got, ": submitted\n") != 3 || strings.Count(got, ": completed\n") != 3 {
		t.Errorf("read = %q, want three questions and their answers", got)
	}

	carol.refused(6, "", "read", thread)
	carol.refused(6, "Why?", "reply", thread)
	carol.refused(6, "", "close", thread)
	if got := bob.must("", "close", thread); got != "The thread with \"alice\" is closed. It takes no new question.\n" {
		t.Errorf("close = %q", got)
	}
	alice.must("", "close", thread)
	alice.refused(7, "Why?", "reply", thread)
	bob.refused(7, "Why?", "reply", thread)
	if got := alice.must("", "read", thread); !strings.Contains(got, "This thread is closed.\n") {
		t.Errorf("read = %q, want it to say that the thread is closed", got)
	}
	alice.refused(6, "Why?", "ask", "nobody")
	alice.refused(6, "Why?", "ask", "alice")
}

func TestAnAnswerThatDoesNotComeNow(t *testing.T) {
	alice, bob, _ := office(t, `while [ ! -e "$HOME_OF_TEST/go" ]; do sleep 0.05; done; echo '{"type":"result","subtype":"success","result":"The bank."}'`)
	gate := t.TempDir()
	t.Setenv("HOME_OF_TEST", gate)
	alice.connect(nil)
	start := time.Now()
	got := alice.must("Why?", "ask", "bob")
	if !strings.HasPrefix(got, "\"bob\" is offline. The question is pending") || time.Since(start) > 10*time.Second {
		t.Errorf("ask = %q after %v", got, time.Since(start))
	}
	bob.connect(alice)
	var reply agent.Reply
	if err := json.Unmarshal([]byte(alice.must("Why?", "ask", "bob", "--wait", "100ms", "--json")), &reply); err != nil {
		t.Fatal(err)
	}
	if reply.Teammate != "bob" || !reply.Online || reply.State != protocol.StateSubmitted || reply.Parts != nil {
		t.Errorf("ask --json = %+v, want a question that is pending", reply)
	}
	if err := os.WriteFile(filepath.Join(gate, "go"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, thread := range []string{threadIn(t, got), reply.Thread.String()} {
		for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(50 * time.Millisecond) {
			read := alice.must("", "read", thread)
			if strings.HasSuffix(read, ": completed\n  The bank.\n") {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("read = %q, want the answer", read)
			}
		}
	}
}

func TestAnAgentThatCannotAnswer(t *testing.T) {
	alice, bob, _ := office(t, "exit 1")
	alice.connect(nil)
	bob.connect(alice)
	if got := alice.refused(8, "Why?", "ask", "bob"); !strings.Contains(got, ": failed\n") || !strings.Contains(got, "\n  The agent could not answer.\n") {
		t.Errorf("ask = %q, want the reason", got)
	}
	for _, test := range []struct {
		stdin string
		args  []string
		code  int
	}{
		{" \n", []string{"ask", "bob"}, 2},
		{"a\xff", []string{"ask", "bob"}, 2},
		{"Why?", []string{"ask"}, 2},
		{"Why?", []string{"ask", " "}, 2},
		{"Why?", []string{"ask", "bob", "--wait", "-1s"}, 2},
		{"Why?", []string{"reply", "bob"}, 2},
		{"", []string{"close"}, 2},
		{strings.Repeat("a", protocol.MaxSize-10), []string{"ask", "bob"}, 9},
		{strings.Repeat("a", protocol.MaxSize+1), []string{"ask", "bob"}, 9},
	} {
		alice.refused(test.code, test.stdin, test.args...)
	}
	if err := os.WriteFile(filepath.Join(alice.folder, ".mikoshiignore"), []byte("!a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	alice.refused(9, "Why?", "ask", "bob")
}

// inSession is the environment that Claude Code gives to a command. Only connect may read
// the rest.
func (p *colleague) inSession(name string) string {
	return map[string]string{"CLAUDE_CODE_SESSION_ID": p.session.String()}[name]
}

// startAsking runs a command that can be interrupted. The channel gives all it printed.
func (p *colleague) startAsking(ctx context.Context, stdin string, args ...string) <-chan string {
	ended := make(chan string, 1)
	go func() {
		var stdout bytes.Buffer
		env := p.environment(&stdout, stdin)
		env.Getenv = p.inSession
		err := Run(ctx, args, env)
		ended <- fmt.Sprintf("%s%v", stdout.String(), err)
	}()
	return ended
}

func waitForFiles(t *testing.T, folder string, count int) {
	t.Helper()
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if entries, err := os.ReadDir(folder); err == nil && len(entries) >= count {
			return
		}
	}
	t.Fatalf("%s does not have %d files", folder, count)
}

func receive(t *testing.T, ended <-chan string) string {
	t.Helper()
	select {
	case got := <-ended:
		return got
	case <-time.After(15 * time.Second):
		t.Fatal("the command does not end")
		return ""
	}
}

// Ctrl+C only cancels the context of a command, because main catches the signal.
func TestAnInterruptedCommandStopsWhileItReadsItsInput(t *testing.T) {
	stdin, terminal := io.Pipe()
	home := shortHome(t)
	ctx, interrupt := context.WithCancel(t.Context())
	ended := make(chan int, 1)
	go func() {
		ended <- ExitCodeOf(Run(ctx, []string{"ask", "bob"}, Env{
			Stdin: stdin, Stdout: io.Discard, Getenv: func(string) string { return "" },
			Home: func() (string, error) { return home, nil },
		}))
	}()
	time.Sleep(50 * time.Millisecond)
	interrupt()
	select {
	case code := <-ended:
		if code != otherError {
			t.Errorf("the command returns %d, want %d", code, otherError)
		}
	case <-time.After(3 * time.Second):
		t.Error("ask still waits for its standard input 3 seconds after the interruption")
		_ = terminal.Close()
	}
}

// The teammate has the question and will answer it, so the thread must not be lost.
func TestAnAskThatIsCutSaysWhereTheAnswerWillBe(t *testing.T) {
	started := t.TempDir()
	alice, bob, _ := office(t, `touch "`+started+`/$$"; sleep 30`)
	ctx, stop := context.WithCancel(t.Context())
	stopped := make(chan error, 1)
	go func() { stopped <- Run(ctx, []string{"connect"}, alice.environment(&bytes.Buffer{}, "")) }()
	defer stop()
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if _, err := alice.run("", "team"); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("alice is not online")
		}
	}
	bob.connect(alice)

	command, interrupt := context.WithCancel(t.Context())
	defer interrupt()
	ended := alice.startAsking(command, "Why?", "ask", "bob")
	waitForFiles(t, started, 1)
	interrupt()
	if got := receive(t, ended); !threadID.MatchString(got) {
		t.Errorf("the command is interrupted: it prints %q, want the thread of the question", got)
	}

	ended = alice.startAsking(t.Context(), "Why?", "ask", "bob")
	waitForFiles(t, started, 2)
	stop()
	if err := <-stopped; err != nil {
		t.Error(err)
	}
	if got := receive(t, ended); !threadID.MatchString(got) {
		t.Errorf("the local program stops: the command prints %q, want the thread of the question", got)
	}
}

// The machine of the teammate comes back and finds two questions of the same thread.
func TestACopyOnlyReceivesWhatCameBeforeItsQuestion(t *testing.T) {
	received := t.TempDir()
	alice, bob, _ := office(t, `cat > "`+received+`/$$"; echo '{"type":"result","subtype":"success","result":"The bank."}'`)
	alice.connect(nil)
	thread := threadIn(t, alice.must("Why 7 retries?", "ask", "bob"))
	alice.must("And why not 8?", "reply", thread)
	bob.connect(alice)
	for deadline := time.Now().Add(15 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		got := alice.must("", "read", thread)
		if strings.Count(got, ": completed\n") == 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("read = %q, want two answers", got)
		}
	}
	entries, err := os.ReadDir(received)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, entry := range entries {
		data, err := os.ReadFile(filepath.Join(received, entry.Name())) //nolint:gosec // The test chose this path.
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(string(data), "Why 7 retries?") {
			continue
		}
		found = true
		if strings.Contains(string(data), "And why not 8?") {
			t.Errorf("the copy that answers the first question received %q, want nothing of the second one", data)
		}
	}
	if !found {
		t.Error("no copy received the first question")
	}
}

// Pages of HTML are ordinary questions, each under the limit of a message.
func TestAThreadOfLargePagesOfHTMLStaysUsable(t *testing.T) {
	alice, _, _ := office(t, "exit 1")
	alice.connect(nil)
	const line = "<li><a href=\"/a\">A & B</a></li>\n"
	page := strings.Repeat(line, 220_000/len(line))
	thread := threadIn(t, alice.must(page, "ask", "bob"))
	for i := range 9 {
		if got, err := alice.run(page, "reply", thread); err != nil {
			t.Errorf("reply %d = %q, %v (code %d)", i+1, got, err, ExitCodeOf(err))
			break
		}
	}
	if got, err := alice.run("", "read", thread); err != nil {
		t.Errorf("read = %d bytes, %v (code %d)", len(got), err, ExitCodeOf(err))
	}
	if got, err := alice.run("", "close", thread); err != nil {
		t.Errorf("close = %q, %v (code %d)", got, err, ExitCodeOf(err))
	}
}

// A session is known by its ID, so its folder does not count.
func TestASessionWorksFromADeletedFolder(t *testing.T) {
	alice, _, _ := office(t, "exit 1")
	alice.connect(nil)
	folder := filepath.Join(t.TempDir(), "worktree")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(folder)
	if err := os.Remove(folder); err != nil {
		t.Fatal(err)
	}
	if got, err := alice.run("", "team"); err != nil {
		t.Errorf("team = %q, %v (code %d), want the team of the session", got, err, ExitCodeOf(err))
	}
}

// relay is a network between a machine and the server, which can cut every connection.
type relay struct {
	mu    sync.Mutex
	conns []net.Conn
}

func (r *relay) cut() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, conn := range r.conns {
		_ = conn.Close()
	}
	r.conns = nil
}

func newRelay(t *testing.T, target string) (r *relay, address string) {
	t.Helper()
	var config net.ListenConfig
	listener, err := config.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	r = &relay{}
	t.Cleanup(func() { _ = listener.Close(); r.cut() })
	go func() {
		for {
			near, err := listener.Accept()
			if err != nil {
				return
			}
			far, err := (&net.Dialer{}).DialContext(context.WithoutCancel(t.Context()), "tcp", target)
			if err != nil {
				_ = near.Close()
				continue
			}
			r.mu.Lock()
			r.conns = append(r.conns, near, far)
			r.mu.Unlock()
			for from, to := range map[net.Conn]net.Conn{near: far, far: near} {
				go func() {
					_, _ = io.Copy(to, from)
					_ = to.Close()
				}()
			}
		}
	}()
	return r, listener.Addr().String()
}

// The last answers come after the time limit of a request on the socket.
func TestManyQuestionsWaitThroughALostConnection(t *testing.T) {
	started := t.TempDir()
	alice, bob, _ := office(t, `text=$(tail -n 1); touch "`+started+`/$$"; sleep 3; printf '{"type":"result","subtype":"success","result":"You asked %s."}' "$text"`)
	network, address := newRelay(t, strings.TrimPrefix(alice.env["MIKOSHI_SERVER_URL"], "http://"))
	alice.env["MIKOSHI_SERVER_URL"] = "http://" + address
	alice.connect(nil)
	bob.connect(alice)
	thread := threadIn(t, alice.must("zero", "ask", "bob"))

	const count = 8
	answers := make([]<-chan string, count)
	for i := range answers {
		args := []string{"ask", "bob"}
		if i%2 == 0 { // These ones enter the same thread at once.
			args = []string{"reply", thread}
		}
		answers[i] = alice.startAsking(t.Context(), fmt.Sprintf("number %d", i), args...)
	}
	waitForFiles(t, started, 3)
	time.Sleep(time.Second) // The server has every question.
	network.cut()
	for i, ended := range answers {
		select {
		case got := <-ended:
			if want := fmt.Sprintf("\n  You asked number %d.\n<nil>", i); !strings.HasSuffix(got, want) {
				t.Errorf("question %d: %q, want its own answer", i, got)
			}
		case <-time.After(30 * time.Second):
			t.Fatalf("question %d has no answer", i)
		}
	}
	if got := bob.must("", "read", thread); strings.Count(got, "\n  You asked number ") != count/2 {
		t.Errorf("read = %q, want %d answers to the replies", got, count/2)
	}
}
