// Package session finds the Claude Code sessions that are open on this machine,
// and what each one works on. It never writes to their files.
//
// Its errors can contain paths: they are for the logs of this machine only.
package session

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"uuid"
)

// timeout covers a command that never ends. Each one normally takes well under a
// second.
const timeout = 10 * time.Second

var (
	// ErrNotFound means that no open session matches.
	ErrNotFound = errors.New("no open session was found")
	// ErrNotInstalled means that the claude command is not in the PATH.
	ErrNotInstalled = errors.New("claude is not installed, or not in the PATH")
)

// Session is an open session that a copy can be made of.
type Session struct {
	ID uuid.UUID
	// Folder is where the session works. A "cd" in a command does not change it,
	// but the session can move, for example to a worktree.
	Folder string
	// Name says what the session is about. It can be the first message of the
	// person, so it must be filtered before it leaves the machine.
	Name string
	// LastActivity is the last time that the conversation changed.
	LastActivity time.Time
	// Started and FirstFolder say when and where the conversation began, even if it
	// was closed and resumed since. They are empty when the conversation does not
	// say it.
	Started     time.Time
	FirstFolder string
}

// Finder finds the sessions of one person.
type Finder struct {
	// ConfigDir is where Claude Code keeps its files: ~/.claude, unless
	// CLAUDE_CONFIG_DIR says otherwise.
	ConfigDir string
}

// Active returns the session with the latest activity, among those that accept
// allows.
func (f Finder) Active(ctx context.Context, accept func(Session) bool) (Session, error) {
	return f.latest(ctx, accept)
}

// Find returns the open session with this ID. Claude Code gives it to the
// commands that it runs, in CLAUDE_CODE_SESSION_ID. The session can be in any
// folder, so the caller has to check it.
func (f Finder) Find(ctx context.Context, id uuid.UUID) (Session, error) {
	return f.latest(ctx, func(s Session) bool { return s.ID == id })
}

func (f Finder) latest(ctx context.Context, match func(Session) bool) (Session, error) {
	sessions, err := f.open(ctx)
	if err != nil {
		return Session{}, fmt.Errorf("list the open sessions: %w", err)
	}
	sessions = slices.DeleteFunc(sessions, func(s Session) bool { return !match(s) })
	if len(sessions) == 0 {
		return Session{}, ErrNotFound
	}
	return slices.MaxFunc(sessions, func(a, b Session) int { return a.LastActivity.Compare(b.LastActivity) }), nil
}

// open lists the open sessions that have a conversation and a folder.
func (f Finder) open(ctx context.Context) ([]Session, error) {
	// The documented way to read the sessions from outside of Claude Code.
	output, err := run(ctx, "claude", "agents", "--json")
	if errors.Is(err, exec.ErrNotFound) {
		return nil, ErrNotInstalled
	}
	if err != nil {
		return nil, err
	}
	var entries []struct {
		SessionID string `json:"sessionId"`
		Cwd       string `json:"cwd"`
		Name      string `json:"name"`
	}
	// A name cut in the middle of an emoji must not hide every session.
	if err := json.Unmarshal(output, &entries, jsontext.AllowInvalidUTF8(true)); err != nil {
		return nil, fmt.Errorf("read the answer of claude: %w", err)
	}

	projects := filepath.Join(f.ConfigDir, "projects")
	var sessions []Session
	for _, entry := range entries {
		// The ID becomes the name of a file below, so it has to be a real one.
		id, err := uuid.Parse(entry.SessionID)
		if err != nil {
			continue
		}
		if info, err := os.Stat(entry.Cwd); err != nil || !info.IsDir() {
			continue
		}
		// A session without a conversation cannot be copied. The copies that
		// answer questions are in the list too, and this leaves them out.
		session := Session{ID: id, Folder: entry.Cwd, Name: entry.Name}
		err = session.readConversation(projects)
		if errors.Is(err, errNoConversation) {
			continue
		}
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, session)
	}
	return sessions, nil
}

var errNoConversation = errors.New("this session has no conversation on the disk")

// readConversation finds when the conversation of a session last changed, and how
// it began. It is searched in every project, because the way Claude Code names
// their folders is not documented.
func (s *Session) readConversation(projects string) error {
	folders, err := os.ReadDir(projects)
	if err != nil {
		return err
	}
	unknown := false
	for _, folder := range folders {
		path := filepath.Join(projects, folder.Name(), s.ID.String()+".jsonl")
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		if info.ModTime().After(s.LastActivity) {
			s.LastActivity = info.ModTime()
		}
		started, first, err := readStart(path)
		// A conversation that cannot be read must not hide the others.
		if err != nil || started.IsZero() {
			unknown = true
		} else if s.Started.IsZero() || started.Before(s.Started) {
			s.Started, s.FirstFolder = started, first
		}
	}
	if s.LastActivity.IsZero() {
		return errNoConversation
	}
	if unknown {
		s.Started, s.FirstFolder = time.Time{}, ""
	}
	return nil
}

// readStart returns the time and the folder of the first message of a
// conversation, or nothing when it has none. This format is not documented, but
// "claude agents" only knows when the program started, which is later for a session
// that was resumed. A duplicated session starts with lines of its own, then repeats
// the messages of the original: only messages have a folder.
func readStart(path string) (started time.Time, folder string, err error) {
	file, err := os.Open(path) //nolint:gosec // The name of the file is a UUID.
	if err != nil {
		return time.Time{}, "", err
	}
	defer func() { _ = file.Close() }()
	lines := bufio.NewReader(file)
	for {
		line, readErr := lines.ReadBytes('\n')
		var entry struct {
			Timestamp time.Time `json:"timestamp"`
			Cwd       string    `json:"cwd"`
		}
		err := json.Unmarshal(line, &entry, jsontext.AllowInvalidUTF8(true))
		if err == nil && !entry.Timestamp.IsZero() && entry.Cwd != "" {
			return entry.Timestamp, entry.Cwd, nil
		}
		// A damaged line can be the first message, and the next one would give a later
		// start.
		if _, damaged := errors.AsType[*jsontext.SyntacticError](err); damaged && len(line) > 0 {
			return time.Time{}, "", err
		}
		if errors.Is(readErr, io.EOF) {
			return time.Time{}, "", nil
		}
		if readErr != nil {
			return time.Time{}, "", readErr
		}
	}
}

// run returns what a command prints.
func run(ctx context.Context, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var stdout, stderr bytes.Buffer
	//nolint:gosec // Only called with "claude" and "git", and without a shell.
	command := exec.CommandContext(ctx, name, args...)
	command.Stdout, command.Stderr = &stdout, &stderr
	// A process left behind by the command could keep the output open.
	command.WaitDelay = time.Second
	// GIT_DIR and the like would point git to another repository, and the token
	// of the machine concerns nobody else.
	command.Env = append(slices.DeleteFunc(command.Environ(), func(variable string) bool {
		return strings.HasPrefix(variable, "GIT_") || strings.HasPrefix(variable, "MIKOSHI_")
	}), "LC_ALL=C")
	// ErrWaitDelay means that the command succeeded, but left such a process.
	if err := command.Run(); err != nil && !errors.Is(err, exec.ErrWaitDelay) {
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		return nil, &commandError{name: name, stderr: strings.TrimSpace(stderr.String()), err: err}
	}
	return stdout.Bytes(), nil
}

// commandError keeps what a command said when it failed.
type commandError struct {
	name, stderr string
	err          error
}

func (e *commandError) Error() string {
	if e.stderr == "" {
		return fmt.Sprintf("%s: %v", e.name, e.err)
	}
	return fmt.Sprintf("%s: %v: %s", e.name, e.err, e.stderr)
}

func (e *commandError) Unwrap() error { return e.err }
