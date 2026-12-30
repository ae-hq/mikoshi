// Package session finds the Claude Code sessions that are open on this machine,
// and what each one works on. It never writes to their files.
package session

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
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
	// Folder is where the session was started. It stays the same when the
	// session runs "cd".
	Folder string
	// Name says what the session is about. It can be the first message of the
	// person, so it must be filtered before it leaves the machine.
	Name string
	// LastActivity is the last time that the conversation changed.
	LastActivity time.Time
}

// Finder finds the sessions of one person.
type Finder struct {
	// ConfigDir is where Claude Code keeps its files: ~/.claude, unless
	// CLAUDE_CONFIG_DIR says otherwise.
	ConfigDir string
}

// Active returns the session with the latest activity, among those in a folder
// that accept allows.
func (f Finder) Active(ctx context.Context, accept func(folder string) bool) (Session, error) {
	return f.latest(ctx, func(s Session) bool { return accept(s.Folder) })
}

// Find returns the open session with this ID. Claude Code gives it to the
// commands that it runs, in CLAUDE_CODE_SESSION_ID.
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
	if err := json.Unmarshal(output, &entries); err != nil {
		return nil, fmt.Errorf("read the answer of claude: %w", err)
	}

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
		lastActivity, err := f.lastActivity(id)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, Session{ID: id, Folder: entry.Cwd, Name: entry.Name, LastActivity: lastActivity})
	}
	return sessions, nil
}

// lastActivity returns when the conversation of a session last changed. The
// folder is searched in every project, because the way Claude Code names them is
// not documented.
func (f Finder) lastActivity(id uuid.UUID) (time.Time, error) {
	projects := filepath.Join(f.ConfigDir, "projects")
	folders, err := os.ReadDir(projects)
	if err != nil {
		return time.Time{}, err
	}
	var latest time.Time
	for _, folder := range folders {
		info, err := os.Stat(filepath.Join(projects, folder.Name(), id.String()+".jsonl"))
		if err == nil && info.ModTime().After(latest) {
			latest = info.ModTime()
		}
	}
	if latest.IsZero() {
		return time.Time{}, fs.ErrNotExist
	}
	return latest, nil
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
	if err := command.Run(); err != nil {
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
