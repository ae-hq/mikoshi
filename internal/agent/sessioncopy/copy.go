// Package sessioncopy asks a question to a read-only copy of a Claude Code session.
// The session itself never changes and is never interrupted.
//
// The options of the copy come from the experiments described in
// docs/content/contributing/session-copies.md. Its errors can contain paths or parts of
// the conversation: they are for the logs of this machine only.
package sessioncopy

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/madaagain/mikoshi/internal/agent/privacy"
	"github.com/madaagain/mikoshi/internal/agent/session"
)

const (
	// maxCopies is how many copies run at once. Each one uses the memory of the machine
	// and the limits of its owner.
	maxCopies = 2
	// maxOutput is much larger than an answer that can be sent.
	maxOutput = 4 << 20
	// leftoverDelay is how long the output can stay open once the copy has ended.
	leftoverDelay = time.Second

	versionTimeout = 10 * time.Second
)

// minVersion is the oldest version of Claude Code whose restrictions were tested.
var minVersion = []int{2, 1, 349}

var (
	// ErrTooOld means that this version of Claude Code cannot be trusted to keep a copy
	// from writing.
	ErrTooOld = errors.New("claude is too old: version 2.1.349 or later is required")
	// ErrTimeout means that the copy was stopped before it answered.
	ErrTimeout = errors.New("the copy of the session took too long to answer")
	// ErrFailed means that the copy gave no answer.
	ErrFailed = errors.New("the copy of the session failed")
)

// preface comes before each question. Without it, a question that starts with a slash
// would be a command of Claude Code.
const preface = "Another agent of the team asks the question below. " +
	"Answer it for them from what you know and from the files of the project.\n\n"

// Answer is what a copy replied. It can contain secrets that the session has read.
type Answer struct {
	Text   string
	Tokens Tokens
}

// Tokens is what an answer cost. Claude Code also gives a price, but it can include
// the cost of the original session.
type Tokens struct {
	Input         int `json:"input_tokens"`
	CacheCreation int `json:"cache_creation_input_tokens"`
	CacheRead     int `json:"cache_read_input_tokens"`
	Output        int `json:"output_tokens"`
}

// Runner starts the copies of one machine.
type Runner struct {
	timeout time.Duration
	slots   chan struct{}
}

// NewRunner returns a runner that stops a copy after a time limit.
func NewRunner(timeout time.Duration) *Runner {
	return &Runner{timeout: timeout, slots: make(chan struct{}, maxCopies)}
}

// Ask gives a question to a new copy of a session, and returns its answer. It waits
// while too many copies run, and only then chooses the session, because the person
// continues to work in the meantime. With the session come the folders inside its own
// that the copy must not read. When it returns, the copy has ended, and so have the
// processes that it started, unless one left the group of the copy.
func (r *Runner) Ask(ctx context.Context, choose func(context.Context) (session.Session, []string, error), question string) (Answer, error) {
	select {
	case r.slots <- struct{}{}:
		defer func() { <-r.slots }()
	case <-ctx.Done():
		return Answer{}, ctx.Err()
	}
	original, hidden, err := choose(ctx)
	if err != nil {
		return Answer{}, err
	}
	// Claude Code can update itself between two questions.
	err = checkVersion(ctx, original.Folder)
	if ctx.Err() != nil {
		return Answer{}, ctx.Err()
	}
	if err != nil {
		return Answer{}, err
	}
	blocked, err := privacy.ReadBlocked(original.Folder)
	if err != nil {
		return Answer{}, fmt.Errorf("%w: read the blocked files: %w", ErrFailed, err)
	}
	for _, folder := range hidden {
		if err := blocked.AddFolder(folder); err != nil {
			return Answer{}, fmt.Errorf("%w: %w", ErrFailed, err)
		}
	}
	options, err := arguments(original, blocked)
	if err != nil {
		return Answer{}, err
	}
	copied := exec.Command("claude", options...) //nolint:gosec,noctx // No shell reads the rules, and run stops the whole group.
	copied.Dir = original.Folder
	copied.Stdin = strings.NewReader(preface + question)
	output, err := run(ctx, copied, r.timeout)
	if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
		return Answer{}, ErrTimeout
	}
	if err != nil && ctx.Err() != nil {
		return Answer{}, ctx.Err()
	}
	answer, parseErr := parse(output)
	if err != nil || parseErr != nil {
		return Answer{}, fmt.Errorf("%w: %w", ErrFailed, errors.Join(err, parseErr))
	}
	return answer, nil
}

func arguments(original session.Session, blocked privacy.Blocked) ([]string, error) {
	var settings struct {
		Permissions struct {
			Deny []string `json:"deny"`
		} `json:"permissions"`
	}
	settings.Permissions.Deny = blocked.Rules()
	encoded, err := json.Marshal(settings)
	if err != nil {
		return nil, fmt.Errorf("%w: write the settings of the copy: %w", ErrFailed, err)
	}
	return []string{
		"--print", "--resume", original.ID.String(), "--fork-session",
		"--restricted",
		"--tools", "Read,Grep,Glob",
		"--strict-mcp-config",
		"--permission-mode", "dontAsk", "--permission-prompts", "none",
		"--settings", string(encoded),
		"--no-session-persistence",
		"--output-format", "json",
	}, nil
}

func parse(output []byte) (Answer, error) {
	// With its verbose setting, Claude Code prints every message, and the result last.
	var messages []jsontext.Value
	if json.Unmarshal(output, &messages, jsontext.AllowInvalidUTF8(true)) == nil && len(messages) > 0 {
		output = messages[len(messages)-1]
	}
	var result struct {
		Type    string `json:"type"`
		Subtype string `json:"subtype"`
		IsError bool   `json:"is_error"`
		Result  string `json:"result"`
		Usage   Tokens `json:"usage"`
	}
	if err := json.Unmarshal(output, &result, jsontext.AllowInvalidUTF8(true)); err != nil {
		return Answer{}, fmt.Errorf("read the answer of claude: %w: %s", err, shorten(output))
	}
	if result.Type != "result" || result.Subtype != "success" || result.IsError {
		return Answer{}, fmt.Errorf("claude answered %s: %s", result.Subtype, shorten([]byte(result.Result)))
	}
	if strings.TrimSpace(result.Result) == "" {
		return Answer{}, errors.New("claude answered nothing")
	}
	return Answer{Text: result.Result, Tokens: result.Usage}, nil
}

var versionFormat = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)\b`)

// checkVersion runs in the folder of the copy, because some tools that install claude
// choose its version from the folder.
func checkVersion(ctx context.Context, folder string) error {
	command := exec.Command("claude", "--version") //nolint:noctx // run stops the whole group.
	command.Dir = folder
	output, err := run(ctx, command, versionTimeout)
	if errors.Is(err, exec.ErrNotFound) {
		return session.ErrNotInstalled
	}
	if err != nil {
		return fmt.Errorf("%w: read the version of claude: %w", ErrFailed, err)
	}
	found := versionFormat.FindStringSubmatch(string(output))
	if found == nil {
		return fmt.Errorf("%w: unknown version of claude: %s", ErrFailed, shorten(output))
	}
	var version []int
	for _, part := range found[1:] {
		number, err := strconv.Atoi(part)
		if err != nil {
			return fmt.Errorf("%w: unknown version of claude: %w", ErrFailed, err)
		}
		version = append(version, number)
	}
	if slices.Compare(version, minVersion) < 0 {
		return fmt.Errorf("%w, not %s", ErrTooOld, found[0])
	}
	return nil
}

// run returns what a command prints. It stops the command, with every process that it
// started, after a time limit, when ctx is done or when it prints too much.
func run(ctx context.Context, command *exec.Cmd, timeout time.Duration) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	stdout, stderr := &limited{stop: stop}, &limited{stop: stop}
	command.Stdout, command.Stderr = stdout, stderr
	// The token of the machine concerns nobody else.
	command.Env = slices.DeleteFunc(command.Environ(), func(variable string) bool {
		return strings.HasPrefix(strings.ToUpper(variable), "MIKOSHI_")
	})
	command.WaitDelay = leftoverDelay
	startGroup(command)
	if err := command.Start(); err != nil {
		return nil, err
	}
	// Also after a success, for a process that the command left behind.
	defer killGroup(command.Process)
	done := context.AfterFunc(ctx, func() { killGroup(command.Process) })
	defer done()
	err := command.Wait()
	// The command succeeded, but left such a process.
	if errors.Is(err, exec.ErrWaitDelay) {
		err = nil
	}
	// A command that ended just before the limit has a complete output.
	if cause := context.Cause(ctx); cause != nil && (err != nil || errors.Is(cause, errTooLong)) {
		return nil, cause
	}
	if err != nil {
		return stdout.buffer.Bytes(), fmt.Errorf("claude: %w: %s", err, shorten(stderr.buffer.Bytes()))
	}
	return stdout.buffer.Bytes(), nil
}

// limited keeps an output, and stops the command when there is too much of it.
type limited struct {
	// Not embedded: io.Copy would find its ReadFrom method, which has no limit.
	buffer bytes.Buffer
	stop   context.CancelCauseFunc
}

var errTooLong = errors.New("claude printed too much")

func (l *limited) Write(p []byte) (int, error) {
	if l.buffer.Len()+len(p) > maxOutput {
		l.stop(errTooLong)
		return 0, errTooLong
	}
	return l.buffer.Write(p)
}

// shorten limits what goes to the logs.
func shorten(output []byte) string {
	const limit = 500
	text := strings.TrimSpace(string(output))
	if len(text) > limit {
		text = text[:limit] + "..."
	}
	return strings.ToValidUTF8(text, "")
}
