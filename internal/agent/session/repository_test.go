package session

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// newRepository creates a repository with one commit, on the branch main.
func newRepository(t *testing.T, name string) string {
	t.Helper()
	folder := filepath.Join(t.TempDir(), name)
	runGit(t, ".", "init", "--quiet", "--initial-branch", "main", folder)
	runGit(t, folder, "-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false",
		"commit", "--quiet", "--allow-empty", "--message", "First")
	return folder
}

func runGit(t *testing.T, folder string, args ...string) {
	t.Helper()
	//nolint:gosec // The arguments come from the tests.
	output, err := exec.CommandContext(t.Context(), "git", append([]string{"-C", folder}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, output)
	}
}

func TestReadRepository(t *testing.T) {
	tests := map[string]struct {
		folder func(t *testing.T) string
		want   Repository
	}{
		"a branch": {
			folder: func(t *testing.T) string { return newRepository(t, "payments") },
			want:   Repository{Name: "payments", Branch: "main"},
		},
		"a subfolder of a repository with an origin": {
			folder: func(t *testing.T) string {
				folder := newRepository(t, "my-copy")
				runGit(t, folder, "remote", "add", "origin", "git@github.com:acme/payments.git")
				subfolder := filepath.Join(folder, "src")
				if err := os.Mkdir(subfolder, 0o700); err != nil {
					t.Fatal(err)
				}
				return subfolder
			},
			want: Repository{Name: "payments", Branch: "main"},
		},
		"a worktree": {
			folder: func(t *testing.T) string {
				worktree := filepath.Join(t.TempDir(), "worktree-1")
				runGit(t, newRepository(t, "payments"), "worktree", "add", "--quiet", "-b", "fix/retries", worktree)
				return worktree
			},
			want: Repository{Name: "payments", Branch: "fix/retries"},
		},
		"a worktree of a bare repository": {
			folder: func(t *testing.T) string {
				parent := t.TempDir()
				bare, worktree := filepath.Join(parent, "payments.git"), filepath.Join(parent, "main")
				runGit(t, ".", "clone", "--quiet", "--bare", newRepository(t, "source"), bare)
				runGit(t, bare, "remote", "remove", "origin")
				runGit(t, bare, "worktree", "add", "--quiet", worktree, "main")
				return worktree
			},
			want: Repository{Name: "payments", Branch: "main"},
		},
		"a detached HEAD": {
			folder: func(t *testing.T) string {
				folder := newRepository(t, "payments")
				runGit(t, folder, "checkout", "--quiet", "--detach")
				return folder
			},
			want: Repository{Name: "payments"},
		},
		"a repository without a commit": {
			folder: func(t *testing.T) string {
				folder := filepath.Join(t.TempDir(), "payments")
				runGit(t, ".", "init", "--quiet", "--initial-branch", "main", folder)
				return folder
			},
			want: Repository{Name: "payments", Branch: "main"},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, err := ReadRepository(t.Context(), test.folder(t))
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Errorf("got %+v, want %+v", got, test.want)
			}
		})
	}
}

func TestReadRepositoryRefuses(t *testing.T) {
	if _, err := ReadRepository(t.Context(), t.TempDir()); !errors.Is(err, ErrNoRepository) {
		t.Errorf("a plain folder: got %v, want ErrNoRepository", err)
	}
	if _, err := ReadRepository(t.Context(), filepath.Join(t.TempDir(), "missing")); err == nil || errors.Is(err, ErrNoRepository) {
		t.Errorf("a missing folder: got %v, want another error", err)
	}
}

func TestReadRepositoryIgnoresTheEnvironment(t *testing.T) {
	folder, other := newRepository(t, "payments"), newRepository(t, "other")
	t.Setenv("GIT_DIR", filepath.Join(other, ".git"))
	got, err := ReadRepository(t.Context(), folder)
	if err != nil || got.Name != "payments" {
		t.Errorf("got %+v, %v, want payments", got, err)
	}
}

func TestNameFromAddress(t *testing.T) {
	for address, want := range map[string]string{
		"git@github.com:acme/payments.git":            "payments",
		"payments.git":                                "payments",
		"host:payments":                               "payments",
		"https://github.com/acme/payments":            "payments",
		"https://github.com/acme/payments.git/":       "payments",
		"https://user:password@example.com/a/pay.git": "pay",
		"https://user:password@example.com":           "",
		"https://user:pass%zz@example.com/pay":        "",
		"ssh://git@example.com:22/acme/pay.me.git":    "pay.me",
		"/Users/ada/payments/.git":                    "payments",
		`C:\code\payments`:                            "payments",
		"":                                            "",
	} {
		if got := nameFromAddress(address); got != want {
			t.Errorf("%s: got %q, want %q", address, got, want)
		}
	}
}
