//go:build unix

package sessioncopy

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
	"uuid"

	"github.com/madaagain/mikoshi/internal/agent/privacy"
	"github.com/madaagain/mikoshi/internal/agent/session"
)

const success = `{"type":"result","subtype":"success","is_error":false,"result":"The bank.","total_cost_usd":12,` +
	`"usage":{"input_tokens":2,"cache_creation_input_tokens":69012,"cache_read_input_tokens":64898,"output_tokens":55}}`

// fakeClaude puts first in the PATH a claude command that answers with a script. It
// returns a folder for what the script writes, which the script finds in $OUT.
func fakeClaude(t *testing.T, version, script string) (out string) {
	t.Helper()
	folder, out := t.TempDir(), t.TempDir()
	content := fmt.Sprintf("#!/bin/sh\nOUT='%s'\nif [ \"$1\" = --version ]; then echo '%s'; exit; fi\n%s\n", out, version, script)
	//nolint:gosec // A command has to be executable.
	if err := os.WriteFile(filepath.Join(folder, "claude"), []byte(content), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", folder+string(os.PathListSeparator)+"/usr/bin"+string(os.PathListSeparator)+"/bin")
	return out
}

const current = "2.1.358 (Claude Code)"

func newSession(t *testing.T) session.Session {
	t.Helper()
	return session.Session{ID: uuid.New(), Folder: t.TempDir()}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path) //nolint:gosec // The tests choose the path.
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestAsk(t *testing.T) {
	t.Setenv("MIKOSHI_TOKEN", "s3cret")
	t.Setenv("MIKOSHI_ANYTHING", "s3cret")
	out := fakeClaude(t, current, `cat > "$OUT/question"; printf '%s\n' "$@" > "$OUT/arguments"; env > "$OUT/env"; pwd -P > "$OUT/folder"
echo '`+success+`'`)
	original := newSession(t)
	blockContracts(t, original.Folder, "/contracts")
	question := "/clear `id` $(id) \"q\" 's' \\n $HOME ; | & %s é 😀\n--version\n"
	got, err := ask(t.Context(), NewRunner(time.Minute), original, question)
	if err != nil {
		t.Fatal(err)
	}
	if want := (Answer{"The bank.", Tokens{Input: 2, CacheCreation: 69012, CacheRead: 64898, Output: 55}}); got != want {
		t.Errorf("answer = %+v, want %+v", got, want)
	}
	if asked := readFile(t, filepath.Join(out, "question")); asked != preface+question {
		t.Errorf("the copy received %q, want the question unchanged", asked)
	}
	arguments := strings.Split(strings.TrimSpace(readFile(t, filepath.Join(out, "arguments"))), "\n")
	for _, want := range [][]string{
		{"--resume", original.ID.String(), "--fork-session"},
		{"--restricted"},
		{"--tools", "Read,Grep,Glob"},
		{"--strict-mcp-config"},
		{"--permission-mode", "dontAsk"},
		{"--no-session-persistence"},
	} {
		if i := slices.Index(arguments, want[0]); i < 0 || !slices.Equal(arguments[i:min(i+len(want), len(arguments))], want) {
			t.Errorf("arguments = %q, want %q", arguments, want)
		}
	}
	if env := readFile(t, filepath.Join(out, "env")); strings.Contains(env, "s3cret") {
		t.Errorf("the copy received the token: %s", env)
	}
	for _, rule := range []string{`"Read(**/.env)"`, `"Read(**/*.pem)"`, `"Read(./contracts)"`} {
		if !strings.Contains(arguments[slices.Index(arguments, "--settings")+1], rule) {
			t.Errorf("arguments = %q, want the rule %s", arguments, rule)
		}
	}
	folder, err := filepath.EvalSymlinks(original.Folder)
	if got := strings.TrimSpace(readFile(t, filepath.Join(out, "folder"))); err != nil || got != folder {
		t.Errorf("the copy ran in %s, want %s", got, folder)
	}
}

func blockContracts(t *testing.T, folder, pattern string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(folder, privacy.ProjectFile), []byte(pattern+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestNoCopyStartsWithoutTheListOfBlockedFiles(t *testing.T) {
	out := fakeClaude(t, current, `touch "$OUT/started"; echo '`+success+`'`)
	original := newSession(t)
	blockContracts(t, original.Folder, "!.env")
	if _, err := ask(t.Context(), NewRunner(time.Minute), original, "Why?"); !errors.Is(err, ErrFailed) || !strings.Contains(err.Error(), "line 1") {
		t.Errorf("Ask() = %v, want a failure about the line", err)
	}
	if exists(filepath.Join(out, "started")) {
		t.Error("a copy started")
	}
}

func TestVersionsOfClaude(t *testing.T) {
	for version, want := range map[string]error{
		"2.1.349 (Claude Code)": nil, "2.1.1000 (Claude Code)": nil, "2.2.0": nil, "3.0.0-beta.1": nil,
		"2.1.348 (Claude Code)": ErrTooOld, "2.0.999": ErrTooOld, "1.9.400": ErrTooOld,
		"": ErrFailed, "Claude Code": ErrFailed, "2.1": ErrFailed, "2.1.99999999999999999999": ErrFailed,
	} {
		t.Run(version, func(t *testing.T) {
			out := fakeClaude(t, version, `touch "$OUT/started"; echo '`+success+`'`)
			_, err := ask(t.Context(), NewRunner(time.Minute), newSession(t), "Why?")
			if !errors.Is(err, want) {
				t.Errorf("Ask() = %v, want %v", err, want)
			}
			if _, err := os.Stat(filepath.Join(out, "started")); (err == nil) != (want == nil) {
				t.Errorf("a copy started: %t, want %t", err == nil, want == nil)
			}
		})
	}
	t.Run("not installed", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		if _, err := ask(t.Context(), NewRunner(time.Minute), newSession(t), "Why?"); !errors.Is(err, session.ErrNotInstalled) {
			t.Errorf("Ask() = %v, want %v", err, session.ErrNotInstalled)
		}
	})
}

func TestACopyThatFails(t *testing.T) {
	for name, test := range map[string]struct{ script, want string }{
		"unknown session":   {`echo "No conversation found"; exit 1`, "No conversation found"},
		"error":             {`echo "Not logged in" >&2; exit 1`, "Not logged in"},
		"limit of the plan": {`echo '{"type":"result","subtype":"success","is_error":true,"result":"Limit reached"}'`, "Limit reached"},
		"no result":         {`echo '{"type":"result","subtype":"error_during_execution","is_error":true}'; exit 1`, "exit status 1"},
		"empty answer":      {`echo '{"type":"result","subtype":"success","result":" "}'`, "nothing"},
		"other JSON":        {`echo '{}'`, "claude answered"},
		"no output":         {``, "read the answer"},
		"endless output":    {`yes`, "too much"},
		"endless errors":    {`yes >&2`, "too much"},
	} {
		t.Run(name, func(t *testing.T) {
			fakeClaude(t, current, test.script)
			_, err := ask(t.Context(), NewRunner(time.Minute), newSession(t), "Why?")
			if !errors.Is(err, ErrFailed) || !strings.Contains(err.Error(), test.want) {
				t.Errorf("Ask() = %.300v, want a failure about %q", err, test.want)
			}
		})
	}
	t.Run("folder that disappeared", func(t *testing.T) {
		fakeClaude(t, current, `echo '`+success+`'`)
		gone := session.Session{ID: uuid.New(), Folder: filepath.Join(t.TempDir(), "gone")}
		if _, err := ask(t.Context(), NewRunner(time.Minute), gone, "Why?"); !errors.Is(err, ErrFailed) {
			t.Errorf("Ask() = %v, want %v", err, ErrFailed)
		}
	})
}

// spawns starts processes that never end by themselves, and says which.
const spawns = `sleep 60 & echo $! > "$OUT/pids"; (sleep 60 & echo $! >> "$OUT/pids"; wait) & echo $$ >> "$OUT/pids"; touch "$OUT/ready"; `

func wantNoProcess(t *testing.T, out string) {
	t.Helper()
	for pid := range strings.FieldsSeq(readFile(t, filepath.Join(out, "pids"))) {
		var number int
		if _, err := fmt.Sscan(pid, &number); err != nil {
			t.Fatal(err)
		}
		deadline := time.Now().Add(5 * time.Second)
		for syscall.Kill(number, 0) == nil {
			if time.Now().After(deadline) {
				t.Errorf("the process %d still runs", number)
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
}

func waitFor(t *testing.T, path string) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if _, err := os.Stat(path); err == nil {
			return
		}
	}
	t.Errorf("%s never appeared", path)
}

func TestNoProcessIsLeft(t *testing.T) {
	t.Run("after the time limit", func(t *testing.T) {
		out := fakeClaude(t, current, `trap '' TERM INT HUP; `+spawns+`wait`)
		start := time.Now()
		_, err := ask(t.Context(), NewRunner(time.Second), newSession(t), "Why?")
		if took := time.Since(start); !errors.Is(err, ErrTimeout) || took > 8*time.Second {
			t.Errorf("Ask() = %v after %v, want %v", err, took, ErrTimeout)
		}
		wantNoProcess(t, out)
	})
	t.Run("after a cancellation", func(t *testing.T) {
		out := fakeClaude(t, current, spawns+`wait`)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		go func() { waitFor(t, filepath.Join(out, "ready")); cancel() }()
		if _, err := ask(ctx, NewRunner(time.Minute), newSession(t), "Why?"); !errors.Is(err, context.Canceled) {
			t.Errorf("Ask() = %v, want %v", err, context.Canceled)
		}
		wantNoProcess(t, out)
	})
	t.Run("after an answer", func(t *testing.T) {
		out := fakeClaude(t, current, spawns+`echo '`+success+`'`)
		if got, err := ask(t.Context(), NewRunner(time.Minute), newSession(t), "Why?"); err != nil || got.Text != "The bank." {
			t.Errorf("Ask() = %+v, %v, want the answer", got, err)
		}
		wantNoProcess(t, out)
	})
}

func TestUnusualAnswers(t *testing.T) {
	for name, script := range map[string]string{
		"verbose":           `echo '[{"type":"system","subtype":"init"},` + success + `]'`,
		"cut in an emoji":   `printf '{"type":"result","subtype":"success","result":"The bank.","other":"\360\237"}'`,
		"question not read": `echo '` + success + `'`,
	} {
		t.Run(name, func(t *testing.T) {
			fakeClaude(t, current, script)
			question := strings.Repeat("Why? ", 1<<20)
			if got, err := ask(t.Context(), NewRunner(time.Minute), newSession(t), question); err != nil || got.Text != "The bank." {
				t.Errorf("Ask() = %+v, %v, want the answer", got, err)
			}
		})
	}
}

func TestCopiesAtTheSameTime(t *testing.T) {
	// Each copy counts the ones that run with it.
	out := fakeClaude(t, current, `mkdir "$OUT/running-$$"; ls -d "$OUT"/running-* | wc -l >> "$OUT/counts"; sleep 0.2; rmdir "$OUT/running-$$"; echo '`+success+`'`)
	runner := NewRunner(time.Minute)
	var group sync.WaitGroup
	const count = 6
	for range count {
		group.Go(func() {
			if _, err := ask(t.Context(), runner, newSession(t), "Why?"); err != nil {
				t.Error(err)
			}
		})
	}
	group.Wait()
	counts := strings.Fields(readFile(t, filepath.Join(out, "counts")))
	if len(counts) != count || slices.ContainsFunc(counts, func(running string) bool { return running > fmt.Sprint(maxCopies) }) {
		t.Errorf("copies at once = %v, want %d copies and %d at most", counts, count, maxCopies)
	}
}

func TestAQuestionStopsWaitingWhenItIsCanceled(t *testing.T) {
	runner := NewRunner(time.Minute)
	for range maxCopies {
		runner.slots <- struct{}{}
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()
	if _, err := ask(ctx, runner, newSession(t), "Why?"); !errors.Is(err, context.DeadlineExceeded) || errors.Is(err, ErrTimeout) {
		t.Errorf("Ask() = %v, want %v", err, context.DeadlineExceeded)
	}
}

func ask(ctx context.Context, runner *Runner, original session.Session, question string) (Answer, error) {
	return runner.Ask(ctx, func(context.Context) (session.Session, []string, error) { return original, nil, nil }, question)
}

// plantClaude writes a claude command in a folder, without changing the PATH.
func plantClaude(t *testing.T, folder, script string) {
	t.Helper()
	//nolint:gosec // A command has to be executable.
	if err := os.WriteFile(filepath.Join(folder, "claude"), []byte("#!/bin/sh\n"+script+"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// Version managers such as mise, asdf and Volta put a command in the PATH that starts
// the version chosen by the current folder.
func TestTheVersionCanDependOnTheFolder(t *testing.T) {
	out := fakeClaude(t, current, "")
	plantClaude(t, filepath.SplitList(os.ExpandEnv("$PATH"))[0], `version=2.1.358; [ -f .tool-versions ] && version=$(cat .tool-versions)
if [ "$1" = --version ]; then echo "$version (Claude Code)"; exit; fi
echo "$version" > '`+out+`/started'; echo '`+success+`'`)
	original := newSession(t)
	if err := os.WriteFile(filepath.Join(original.Folder, ".tool-versions"), []byte("2.1.100"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := ask(t.Context(), NewRunner(time.Minute), original, "Why?")
	if !errors.Is(err, ErrTooOld) {
		t.Errorf("Ask() = %v, want %v", err, ErrTooOld)
	}
	if started := filepath.Join(out, "started"); exists(started) {
		t.Errorf("a copy ran with the version %s", readFile(t, started))
	}
}

func TestACancellationIsNotAFailure(t *testing.T) {
	wantCanceled := func(t *testing.T, err, want error) {
		t.Helper()
		if !errors.Is(err, want) || errors.Is(err, ErrFailed) || errors.Is(err, ErrTimeout) {
			t.Errorf("Ask() = %v, want only %v", err, want)
		}
	}
	t.Run("before the start", func(t *testing.T) {
		out := fakeClaude(t, current, `touch "$OUT/started"; echo '`+success+`'`)
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		// A free slot and a canceled context are both ready: the choice is random.
		for range 20 {
			_, err := ask(ctx, NewRunner(time.Minute), newSession(t), "Why?")
			if wantCanceled(t, err, context.Canceled); t.Failed() {
				break
			}
		}
		if exists(filepath.Join(out, "started")) {
			t.Error("a copy started")
		}
	})
	// The version never comes.
	slowVersion := func(t *testing.T) string {
		out := fakeClaude(t, current, "")
		plantClaude(t, filepath.SplitList(os.ExpandEnv("$PATH"))[0], `touch '`+out+`/ready'; sleep 60`)
		return out
	}
	t.Run("during the version check", func(t *testing.T) {
		out := slowVersion(t)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		go func() { waitFor(t, filepath.Join(out, "ready")); cancel() }()
		_, err := ask(ctx, NewRunner(time.Minute), newSession(t), "Why?")
		wantCanceled(t, err, context.Canceled)
	})
	t.Run("deadline of the caller during the version check", func(t *testing.T) {
		slowVersion(t)
		ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
		defer cancel()
		_, err := ask(ctx, NewRunner(time.Minute), newSession(t), "Why?")
		wantCanceled(t, err, context.DeadlineExceeded)
	})
	t.Run("deadline of the caller during the copy", func(t *testing.T) {
		fakeClaude(t, current, `sleep 60`)
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		_, err := ask(ctx, NewRunner(time.Minute), newSession(t), "Why?")
		wantCanceled(t, err, context.DeadlineExceeded)
	})
}
