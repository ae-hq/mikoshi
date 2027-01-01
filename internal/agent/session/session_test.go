package session

import (
	"context"
	"crypto/sha256"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"uuid"
)

var (
	first  = uuid.MustParse("0197a3c2-0000-7000-8000-000000000001")
	second = uuid.MustParse("0197a3c2-0000-7000-8000-000000000002")
	third  = uuid.MustParse("0197a3c2-0000-7000-8000-000000000003")
	now    = time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
)

// machine is a fake machine, with a claude command that prints a list.
type machine struct {
	t       *testing.T
	finder  Finder
	entries []map[string]any
}

func newMachine(t *testing.T) *machine {
	t.Helper()
	m := &machine{t: t, finder: Finder{ConfigDir: t.TempDir()}, entries: []map[string]any{}}
	m.list()
	return m
}

// open adds a session to the list, with a conversation that changed at a time.
func (m *machine) open(id uuid.UUID, folder string, changed time.Time) {
	m.t.Helper()
	m.openWithoutConversation(id.String(), folder)
	m.converse(id, "-a-project", changed)
}

func (m *machine) openWithoutConversation(id, folder string) {
	m.t.Helper()
	m.entries = append(m.entries, map[string]any{
		"pid": 1, "kind": "interactive", "status": "busy", "startedAt": now.UnixMilli(),
		"sessionId": id, "cwd": folder, "name": "Fix the retries",
	})
	m.list()
}

func (m *machine) converse(id uuid.UUID, project string, changed time.Time) {
	m.t.Helper()
	path := filepath.Join(m.finder.ConfigDir, "projects", project, id.String()+".jsonl")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		m.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"type":"user"}`), 0o600); err != nil {
		m.t.Fatal(err)
	}
	if err := os.Chtimes(path, changed, changed); err != nil {
		m.t.Fatal(err)
	}
}

func (m *machine) list() {
	m.t.Helper()
	list, err := json.Marshal(m.entries)
	if err != nil {
		m.t.Fatal(err)
	}
	file := filepath.Join(m.t.TempDir(), "list.json")
	if err := os.WriteFile(file, list, 0o600); err != nil {
		m.t.Fatal(err)
	}
	fakeClaude(m.t, fmt.Sprintf(`[ "$*" = "agents --json" ] && cat '%s'`, file))
}

// fakeClaude puts a claude command first in the PATH.
func fakeClaude(t *testing.T, script string) {
	t.Helper()
	folder := t.TempDir()
	//nolint:gosec // A command has to be executable.
	if err := os.WriteFile(filepath.Join(folder, "claude"), []byte("#!/bin/sh\n"+script+"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", folder+string(os.PathListSeparator)+"/usr/bin"+string(os.PathListSeparator)+"/bin")
}

func anywhere(Session) bool { return true }

func TestActive(t *testing.T) {
	ours, theirs := t.TempDir(), t.TempDir()
	inOurs := func(s Session) bool { return s.Folder == ours }
	tests := map[string]struct {
		setup  func(m *machine)
		accept func(Session) bool
		want   uuid.UUID
	}{
		"no session": {setup: func(*machine) {}, accept: anywhere},
		"one session": {
			setup:  func(m *machine) { m.open(first, ours, now) },
			accept: anywhere, want: first,
		},
		"the latest activity wins, whatever the order": {
			setup: func(m *machine) {
				m.open(first, ours, now.Add(-time.Hour))
				m.open(second, ours, now)
				m.open(third, ours, now.Add(-time.Minute))
			},
			accept: anywhere, want: second,
		},
		"a more recent session in another folder": {
			setup: func(m *machine) {
				m.open(first, ours, now.Add(-time.Hour))
				m.open(second, theirs, now)
			},
			accept: inOurs, want: first,
		},
		"only sessions in other folders": {
			setup:  func(m *machine) { m.open(first, theirs, now) },
			accept: inOurs,
		},
		"a copy, which has no conversation": {
			setup: func(m *machine) {
				m.open(first, ours, now.Add(-time.Hour))
				m.openWithoutConversation(second.String(), ours)
			},
			accept: anywhere, want: first,
		},
		"a conversation in two projects": {
			setup: func(m *machine) {
				m.open(first, ours, now.Add(-time.Hour))
				m.open(second, ours, now.Add(-time.Minute))
				// Read before the other one, so that the last one read is not the latest.
				m.converse(first, "-0-project", now)
			},
			accept: anywhere, want: first,
		},
		"a folder that was deleted": {
			setup:  func(m *machine) { m.open(first, filepath.Join(ours, "deleted"), now) },
			accept: anywhere,
		},
		"an ID that is not one": {
			setup: func(m *machine) {
				m.openWithoutConversation("", ours)
				m.converse(first, "-a-project", now)
				outside := filepath.Join(m.finder.ConfigDir, "outside.jsonl")
				if err := os.WriteFile(outside, nil, 0o600); err != nil {
					m.t.Fatal(err)
				}
				m.openWithoutConversation("../../outside", ours)
			},
			accept: anywhere,
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			m := newMachine(t)
			test.setup(m)
			got, err := m.finder.Active(t.Context(), test.accept)
			if test.want == uuid.Nil() {
				if !errors.Is(err, ErrNotFound) {
					t.Fatalf("got %+v, %v, want ErrNotFound", got, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.ID != test.want {
				t.Errorf("got session %s, want %s", got.ID, test.want)
			}
		})
	}
}

func TestActiveDescribesTheSession(t *testing.T) {
	folder := t.TempDir()
	m := newMachine(t)
	m.open(first, folder, now)
	got, err := m.finder.Active(t.Context(), anywhere)
	if err != nil {
		t.Fatal(err)
	}
	if got.Folder != folder || got.Name != "Fix the retries" || !got.LastActivity.Equal(now) {
		t.Errorf("got %+v", got)
	}
}

func TestNameCutInAnEmoji(t *testing.T) {
	folder := t.TempDir()
	m := newMachine(t)
	m.converse(first, "-a-project", now)
	fakeClaude(t, fmt.Sprintf(`cat <<'END'
[{"sessionId": "%s", "cwd": "%s", "name": "Fix \ud83d"}]
END`, first, folder))
	got, err := m.finder.Active(t.Context(), anywhere)
	if err != nil || got.ID != first {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestWrongConfigDirIsReported(t *testing.T) {
	m := newMachine(t)
	m.open(first, t.TempDir(), now)
	m.finder.ConfigDir = filepath.Join(t.TempDir(), "missing")
	if _, err := m.finder.Active(t.Context(), anywhere); err == nil || errors.Is(err, ErrNotFound) {
		t.Errorf("got %v, want an error about the folder", err)
	}
}

func TestFind(t *testing.T) {
	m := newMachine(t)
	m.open(first, t.TempDir(), now.Add(-time.Hour))
	m.open(second, t.TempDir(), now)
	got, err := m.finder.Find(t.Context(), first)
	if err != nil || got.ID != first {
		t.Errorf("got %+v, %v", got, err)
	}
	if _, err := m.finder.Find(t.Context(), third); !errors.Is(err, ErrNotFound) {
		t.Errorf("got %v, want ErrNotFound", err)
	}
}

func TestSessionFilesAreNotChanged(t *testing.T) {
	m := newMachine(t)
	m.open(first, t.TempDir(), now)
	before := snapshot(t, m.finder.ConfigDir)
	if _, err := m.finder.Active(t.Context(), anywhere); err != nil {
		t.Fatal(err)
	}
	if after := snapshot(t, m.finder.ConfigDir); after != before {
		t.Errorf("before:\n%s\nafter:\n%s", before, after)
	}
}

func snapshot(t *testing.T, folder string) string {
	t.Helper()
	var lines strings.Builder
	files := os.DirFS(folder)
	err := fs.WalkDir(files, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		var content []byte
		if !entry.IsDir() {
			if content, err = fs.ReadFile(files, path); err != nil {
				return err
			}
		}
		fmt.Fprintf(&lines, "%s %s %s %x\n", path, info.Mode(), info.ModTime(), sha256.Sum256(content))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return lines.String()
}

func TestClaudeThatFails(t *testing.T) {
	t.Run("not installed", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		if _, err := (Finder{}).Active(t.Context(), anywhere); !errors.Is(err, ErrNotInstalled) {
			t.Errorf("got %v, want ErrNotInstalled", err)
		}
	})
	t.Run("too old for the command", func(t *testing.T) {
		fakeClaude(t, `echo "error: unknown option '--json'" >&2; exit 1`)
		_, err := (Finder{}).Active(t.Context(), anywhere)
		if err == nil || errors.Is(err, ErrNotFound) || !strings.Contains(err.Error(), "unknown option") {
			t.Errorf("got %v, want what claude said", err)
		}
	})
	t.Run("not JSON", func(t *testing.T) {
		fakeClaude(t, `echo "No sessions"`)
		if _, err := (Finder{}).Active(t.Context(), anywhere); err == nil || errors.Is(err, ErrNotFound) {
			t.Errorf("got %v, want an error about the answer", err)
		}
	})
	t.Run("never ends, and leaves a process behind", func(t *testing.T) {
		started := filepath.Join(t.TempDir(), "started")
		fakeClaude(t, fmt.Sprintf(`sleep 12 & touch '%s'; wait`, started))
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		go func() {
			for ctx.Err() == nil {
				if _, err := os.Stat(started); err == nil {
					cancel()
				}
				time.Sleep(10 * time.Millisecond)
			}
		}()
		start := time.Now()
		_, err := (Finder{}).Active(ctx, anywhere)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("got %v, want Canceled", err)
		}
		if took := time.Since(start); took > 8*time.Second {
			t.Errorf("it took %s", took)
		}
	})
}

func TestClaudeThatLeavesAProcessBehind(t *testing.T) {
	fakeClaude(t, `echo '[]'; sleep 3 &`)
	if _, err := (Finder{}).Active(t.Context(), anywhere); !errors.Is(err, ErrNotFound) {
		t.Errorf("got %v, want the answer to be read", err)
	}
}

func TestTokenIsNotGivenToClaude(t *testing.T) {
	t.Setenv("MIKOSHI_TOKEN", "a-token")
	fakeClaude(t, `[ -z "$MIKOSHI_TOKEN" ] && echo '[]'`)
	if _, err := (Finder{}).Active(t.Context(), anywhere); !errors.Is(err, ErrNotFound) {
		t.Errorf("got %v, want ErrNotFound: claude received the token", err)
	}
}

func TestTheStartOfAConversation(t *testing.T) {
	const (
		title  = `{"type":"custom-title"}`
		queued = `{"type":"queue-operation","timestamp":"2026-12-30T11:00:00Z"}`
		early  = `{"type":"user","timestamp":"2026-12-30T09:00:00Z","cwd":"/first"}`
		late   = `{"type":"user","timestamp":"2026-12-30T10:00:00Z","cwd":"/second"}`
	)
	nine := time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	for name, test := range map[string]struct {
		projects []string
		started  time.Time
		folder   string
	}{
		"resumed, so older than its program":     {[]string{title + "\n" + early + "\n" + late + "\n"}, nine, "/first"},
		"duplicated, so with a newer line first": {[]string{queued + "\n" + early + "\n"}, nine, "/first"},
		"a last line without an end":             {[]string{early}, nine, "/first"},
		"damaged, so maybe older than it seems":  {[]string{early[:40] + "\n" + late + "\n"}, time.Time{}, ""},
		"damaged in one of two projects":         {[]string{late[:40], early + "\n"}, time.Time{}, ""},
		"in two projects":                        {[]string{late + "\n", early + "\n"}, nine, "/first"},
		"no message":                             {[]string{title + "\n" + queued + "\n"}, time.Time{}, ""},
		"empty":                                  {[]string{""}, time.Time{}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			m := newMachine(t)
			m.openWithoutConversation(first.String(), t.TempDir())
			for i, content := range test.projects {
				folder := filepath.Join(m.finder.ConfigDir, "projects", fmt.Sprint(i))
				if err := os.MkdirAll(folder, 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(folder, first.String()+".jsonl"), []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			got, err := m.finder.Find(t.Context(), first)
			if err != nil || !got.Started.Equal(test.started) || got.FirstFolder != test.folder {
				t.Errorf("began %v in %q, %v, want %v in %q", got.Started, got.FirstFolder, err, test.started, test.folder)
			}
		})
	}
}

func TestAConversationThatCannotBeReadDoesNotHideTheOthers(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root can read everything")
	}
	m := newMachine(t)
	m.open(first, t.TempDir(), now)
	m.open(second, t.TempDir(), now.Add(-time.Hour))
	if err := os.Chmod(filepath.Join(m.finder.ConfigDir, "projects", "-a-project", second.String()+".jsonl"), 0); err != nil {
		t.Fatal(err)
	}
	if got, err := m.finder.Find(t.Context(), first); err != nil || got.ID != first {
		t.Errorf("Find() = %+v, %v, want the session that can be read", got, err)
	}
}
