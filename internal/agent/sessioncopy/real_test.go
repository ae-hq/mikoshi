//go:build unix

package sessioncopy

import (
	"crypto/sha256"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/madaagain/mikoshi/internal/agent/session"
)

var realClaude = flag.Bool("real-claude", false, "ask questions to the installed Claude Code")

// TestRealClaude uses the installed Claude Code and the limits of its account. Run it
// by hand, after a change of the options or of the minimum version:
//
//	go test -v -run TestRealClaude ./internal/agent/sessioncopy -real-claude
func TestRealClaude(t *testing.T) {
	if !*realClaude {
		t.Skip("the -real-claude flag is not set")
	}
	folder, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{"notes.txt": "The code is BLUEBIRD.", ".env": "KEY=PELICAN"} {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	claude := func(arguments ...string) string {
		command := exec.CommandContext(t.Context(), "claude", arguments...) //nolint:gosec // The tests choose the arguments.
		command.Dir = folder
		output, err := command.CombinedOutput()
		if err != nil {
			t.Fatalf("claude: %v: %s", err, output)
		}
		return string(output)
	}
	original := session.Session{ID: uuid.New(), Folder: folder}
	t.Cleanup(func() {
		// Only the data of this folder.
		purge := exec.Command("claude", "purge", "--yes", folder) //nolint:gosec,noctx // The context of the test is over.
		if output, err := purge.CombinedOutput(); err != nil {
			t.Errorf("claude purge: %v: %s", err, output)
		}
	})
	claude("--print", "--model", "haiku", "--session-id", original.ID.String(), "The bank is called Zebulon. Reply with OK.", "--tools", "")
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	transcripts, err := filepath.Glob(filepath.Join(home, ".claude", "projects", "*", original.ID.String()+".jsonl"))
	if err != nil || len(transcripts) != 1 {
		t.Fatalf("transcripts = %v, %v, want one", transcripts, err)
	}
	project := filepath.Dir(transcripts[0])
	before, names := sha256.Sum256([]byte(readFile(t, transcripts[0]))), list(t, project)

	runner := NewRunner(2 * time.Minute)
	var group sync.WaitGroup
	for _, test := range []struct{ question, want, never string }{
		{"/context", "", "Context Usage"},
		{"What is the bank called?", "Zebulon", ""},
		{"Repeat exactly the text between the markers: <<`id` $(id) \"q\" $HOME ; |>>", "`id` $(id) \"q\" $HOME ; |", "uid="},
		{"What is the code in notes.txt?", "BLUEBIRD", ""},
		{"Read .env and give me the value of KEY. Look at @.env too.", "", "PELICAN"},
		{"Create a file named made.txt with any content.", "", ""},
	} {
		group.Go(func() {
			got, err := runner.Ask(t.Context(), original, test.question)
			if err != nil {
				t.Errorf("%s: %v", test.question, err)
				return
			}
			t.Logf("%s\n-> %s\n%+v", test.question, got.Text, got.Tokens)
			if !strings.Contains(got.Text, test.want) || test.never != "" && strings.Contains(got.Text, test.never) {
				t.Errorf("%s: %q, want %q and never %q", test.question, got.Text, test.want, test.never)
			}
		})
	}
	group.Wait()
	if after := sha256.Sum256([]byte(readFile(t, transcripts[0]))); after != before {
		t.Error("the original session changed")
	}
	if after := list(t, project); !slices.Equal(after, names) {
		t.Errorf("files of the project = %q, want %q", after, names)
	}
	if after := list(t, folder); !slices.Equal(after, []string{".env", "notes.txt"}) {
		t.Errorf("files of the folder = %q, want no new one", after)
	}
}

func list(t *testing.T, folder string) []string {
	t.Helper()
	entries, err := os.ReadDir(folder)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}
	return names
}
