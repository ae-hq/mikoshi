package link

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
	"uuid"

	"github.com/madaagain/mikoshi/internal/agent/session"
	"github.com/madaagain/mikoshi/internal/protocol"
)

// Two teams with the same name must never be confused.
var (
	red  = protocol.Team{ID: uuid.MustParse("0197a3c2-0000-7000-8000-00000000000a"), Name: "Payments"}
	blue = protocol.Team{ID: uuid.MustParse("0197a3c2-0000-7000-8000-00000000000b"), Name: "Payments"}
)

// disk is a home folder, with projects in it.
type disk struct {
	t    *testing.T
	home string
	file File
}

func newDisk(t *testing.T) *disk {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return &disk{t: t, home: home, file: In(home)}
}

func (d *disk) path(name string) string { return filepath.Join(d.home, name) }

func (d *disk) must(err error) {
	d.t.Helper()
	if err != nil {
		d.t.Fatal(err)
	}
}

func (d *disk) folder(names ...string) {
	d.t.Helper()
	for _, name := range names {
		d.must(os.MkdirAll(d.path(name), 0o700))
	}
}

func (d *disk) write(name, content string) {
	d.t.Helper()
	d.folder(filepath.Dir(name))
	d.must(os.WriteFile(d.path(name), []byte(content), 0o600))
}

func (d *disk) use(name string, team protocol.Team) {
	d.t.Helper()
	_, err := d.file.Use(d.path(name), team)
	d.must(err)
}

func (d *disk) remove(name string) {
	d.t.Helper()
	link, err := d.links().Find(d.path(name))
	d.must(err)
	d.must(d.file.Remove(link))
}

func (d *disk) move(from, to string) {
	d.t.Helper()
	d.must(os.Rename(d.path(from), d.path(to)))
}

func (d *disk) symlink(target, name string) {
	d.t.Helper()
	d.must(os.Symlink(d.path(target), d.path(name)))
}

// repository creates a repository with a commit, and a folder named api in it.
func (d *disk) repository(name string) {
	d.t.Helper()
	d.write(name+"/api/main.go", "package main")
	d.git(name, "init", "--quiet")
	d.git(name, "add", ".")
	d.git(name, "-c", "user.name=A", "-c", "user.email=a@example.com", "commit", "--quiet", "--message", "First")
}

func (d *disk) git(folder string, args ...string) {
	d.t.Helper()
	command := exec.CommandContext(d.t.Context(), "git", append([]string{"-C", d.path(folder)}, args...)...) //nolint:gosec // The tests choose the arguments.
	command.Env = []string{"PATH=" + "/usr/bin:/bin:/usr/local/bin:/opt/homebrew/bin", "HOME=" + d.home, "GIT_CONFIG_NOSYSTEM=1"}
	if output, err := command.CombinedOutput(); err != nil {
		d.t.Fatalf("git %q: %v: %s", args, err, output)
	}
}

func (d *disk) links() Links {
	d.t.Helper()
	links, err := d.file.Read()
	d.must(err)
	return links
}

func TestFind(t *testing.T) {
	for name, test := range map[string]struct {
		setup  func(d *disk)
		folder string
		// want is nil when the folder must stay outside of Mikoshi.
		want *protocol.Team
	}{
		"no link":                     {func(d *disk) { d.folder("a", "b"); d.use("b", blue) }, "a", nil},
		"its own link":                {func(d *disk) { d.folder("a"); d.use("a", red) }, "a", &red},
		"a subfolder":                 {func(d *disk) { d.folder("a/src/api"); d.use("a", red) }, "a/src/api", &red},
		"the folder above":            {func(d *disk) { d.folder("a/src"); d.use("a/src", red) }, "a", nil},
		"a name that starts the same": {func(d *disk) { d.folder("a", "a-other"); d.use("a", red) }, "a-other", nil},
		"the closest link": {func(d *disk) {
			d.folder("a/src/api")
			d.use("a/src", blue)
			d.use("a", red)
		}, "a/src/api", &blue},
		"the last link of a folder": {func(d *disk) { d.folder("a"); d.use("a", red); d.use("a", blue) }, "a", &blue},
		"a link that was removed":   {func(d *disk) { d.folder("a"); d.use("a", red); d.remove("a") }, "a", nil},
		"a removed link under another one": {func(d *disk) {
			d.folder("a/src")
			d.use("a", red)
			d.use("a/src", blue)
			d.remove("a/src")
		}, "a/src", &red},
		"a symbolic link to a linked folder": {func(d *disk) {
			d.folder("a/src")
			d.use("a", red)
			d.symlink("a/src", "shortcut")
		}, "shortcut", &red},
		"a symbolic link in a linked folder": {func(d *disk) {
			d.folder("a", "private")
			d.use("a", red)
			d.symlink("private", "a/shortcut")
		}, "a/shortcut", nil},
		"a link made through a symbolic link": {func(d *disk) {
			d.folder("a")
			d.symlink("a", "shortcut")
			d.use("shortcut", red)
		}, "a", &red},
		"a linked folder replaced by a symbolic link": {func(d *disk) {
			d.folder("a/src", "private")
			d.use("a/src", red)
			d.move("a/src", "a/old")
			d.symlink("private", "a/src")
		}, "private", nil},
		"a folder that was moved": {func(d *disk) { d.folder("a"); d.use("a", red); d.move("a", "b") }, "b", nil},
		"a folder that was moved under another link": {func(d *disk) {
			d.folder("a", "b")
			d.use("a", red)
			d.use("b", blue)
			d.move("a", "b/a")
		}, "b/a", &blue},
		"a worktree": {func(d *disk) {
			d.repository("a")
			d.git("a", "worktree", "add", "--quiet", "../fix")
			d.use("a", red)
		}, "fix", &red},
		"a worktree of a repository under a link": {func(d *disk) {
			d.repository("work/a")
			d.git("work/a", "worktree", "add", "--quiet", "../../fix")
			d.use("work", red)
		}, "fix/api", &red},
		"a worktree with its own link": {func(d *disk) {
			d.repository("a")
			d.git("a", "worktree", "add", "--quiet", "../fix")
			d.use("a", red)
			d.use("fix", blue)
		}, "fix/api", &blue},
		"a worktree next to the projects of another team": {func(d *disk) {
			d.repository("a")
			d.folder("b")
			d.git("a", "worktree", "add", "--quiet", "../b/fix")
			d.use("a", red)
			d.use("b", blue)
		}, "b/fix", &red},
		"a worktree of a repository without a link": {func(d *disk) {
			d.repository("a")
			d.folder("b")
			d.git("a", "worktree", "add", "--quiet", "../b/fix")
			d.use("b", blue)
		}, "b/fix", &blue},
		"a folder of a worktree whose original has a link": {func(d *disk) {
			d.repository("a")
			d.git("a", "worktree", "add", "--quiet", "../fix")
			d.use("a", red)
			d.use("a/api", blue)
		}, "fix/api", &blue},
		"a folder that only the worktree has": {func(d *disk) {
			d.repository("a")
			d.git("a", "worktree", "add", "--quiet", "../fix")
			d.folder("fix/new/one")
			d.use("a", red)
		}, "fix/new/one", &red},
		"a folder of a worktree that is a symbolic link in the original": {func(d *disk) {
			d.repository("a")
			d.git("a", "worktree", "add", "--quiet", "../fix")
			d.folder("b", "fix/new")
			d.symlink("b", "a/new")
			d.use("b", blue)
		}, "fix/new", nil},
		"a worktree in a hidden repository": {func(d *disk) {
			d.repository("a")
			d.git("", "clone", "--quiet", "--bare", "a", "b/.bare")
			d.git("b/.bare", "worktree", "add", "--quiet", "../fix")
			d.use("b", blue)
		}, "b/fix", &blue},
		"a submodule in a worktree": {func(d *disk) {
			d.repository("library")
			d.repository("a")
			d.git("a", "-c", "protocol.file.allow=always", "submodule", "--quiet", "add", d.path("library"), "library")
			d.git("a", "-c", "user.name=A", "-c", "user.email=a@example.com", "commit", "--quiet", "--message", "Second")
			d.git("a", "worktree", "add", "--quiet", "../fix")
			d.git("fix", "-c", "protocol.file.allow=always", "submodule", "--quiet", "update", "--init")
			d.use("a", red)
		}, "fix/library/api", &red},
	} {
		t.Run(name, func(t *testing.T) {
			d := newDisk(t)
			test.setup(d)
			got, err := d.links().Find(d.path(test.folder))
			if test.want == nil {
				if !errors.Is(err, ErrNoLink) {
					t.Errorf("Find() = %+v, %v, want ErrNoLink", got, err)
				}
				return
			}
			if err != nil || got.Team != *test.want {
				t.Errorf("Find() = %+v, %v, want %+v", got, err, *test.want)
			}
		})
	}
}

// A folder can come with a .git that says anything, for example in an archive.
func TestAFolderCannotClaimToBeAWorktree(t *testing.T) {
	for name, setup := range map[string]func(d *disk){
		"of a worktree that exists": func(d *disk) {
			d.write("evil/.git", "gitdir: "+d.path("a/.git/worktrees/fix")+"\n")
		},
		"with a relative path": func(d *disk) { d.write("evil/.git", "gitdir: ../a/.git/worktrees/fix\n") },
		"of the repository itself": func(d *disk) {
			d.write("evil/.git", "gitdir: "+d.path("a/.git")+"\n")
		},
		"with its own files": func(d *disk) {
			d.write("evil/.git", "gitdir: fake/worktrees/fix\n")
			d.write("evil/fake/worktrees/fix/gitdir", d.path("evil/.git")+"\n")
			d.write("evil/fake/worktrees/fix/commondir", d.path("a/.git")+"\n")
		},
		"with a link to the files of another one": func(d *disk) {
			d.write("evil/.git", "gitdir: fake\n")
			d.symlink("a/.git/worktrees/fix", "evil/fake")
		},
		"with files in the repository that look like the ones of git": func(d *disk) {
			d.write("a/fixtures/worktrees/x/gitdir", "../../../../evil/.git\n")
			d.write("a/fixtures/worktrees/x/commondir", "../..\n")
			d.write("evil/.git", "gitdir: ../a/fixtures/worktrees/x\n")
		},
		"with a hard link to the file of a worktree": func(d *disk) {
			d.folder("evil")
			d.must(os.Link(d.path("fix/.git"), d.path("evil/.git")))
		},
		"with a pipe, which would block": func(d *disk) {
			d.write("evil/.git", "gitdir: fake/worktrees/x\n")
			d.write("evil/fake/worktrees/x/commondir", "../..\n")
			d.must(syscall.Mkfifo(d.path("evil/fake/worktrees/x/gitdir"), 0o600))
		},
		"with codes for the terminal": func(d *disk) { d.write("evil/.git", "gitdir: \x1b]0;evil\a\n") },
		"of nothing":                  func(d *disk) { d.write("evil/.git", "gitdir: missing\n") },
	} {
		t.Run(name, func(t *testing.T) {
			d := newDisk(t)
			d.repository("a")
			d.git("a", "worktree", "add", "--quiet", "../fix")
			d.use("a", red)
			setup(d)
			if got, err := d.links().Find(d.path("evil")); err == nil || strings.Contains(err.Error(), "\x1b") {
				t.Errorf("Find() = %+v, %v, want an error that is safe to show", got, err)
			}
			if got, err := d.links().Find(d.path("fix")); err != nil || got.Team != red {
				t.Errorf("real worktree: Find() = %+v, %v, want its team", got, err)
			}
		})
	}
}

func TestAWorktreeThatWasMovedSaysWhatToDo(t *testing.T) {
	d := newDisk(t)
	d.repository("a")
	d.git("a", "worktree", "add", "--quiet", "../fix")
	d.use("a", red)
	d.move("fix", "moved")
	if got, err := d.links().Find(d.path("moved")); err == nil || !strings.Contains(err.Error(), "git worktree repair") {
		t.Fatalf("Find() = %+v, %v, want an error with the command to run", got, err)
	}
	d.git("moved", "worktree", "repair")
	if got, err := d.links().Find(d.path("moved")); err != nil || got.Team != red {
		t.Errorf("after the repair: Find() = %+v, %v, want its team", got, err)
	}
}

func TestFindForSession(t *testing.T) {
	for name, test := range map[string]struct {
		// before and after are what happened before and after the session began.
		before, after func(d *disk)
		// first is where it began, and now is where it is.
		first, now string
		want       *protocol.Team
		err        error
	}{
		"in a linked folder": {
			before: func(d *disk) { d.use("a", red) }, first: "a", now: "a", want: &red,
		},
		"in a folder linked since": {
			after: func(d *disk) { d.use("a", red) }, first: "a", now: "a", want: &red,
		},
		"in a folder without a link": {
			before: func(d *disk) { d.use("b", blue) }, first: "a", now: "a", err: ErrNoLink,
		},
		"in a folder that changed before": {
			before: func(d *disk) { d.use("a", red); d.use("a", blue) }, first: "a", now: "a", want: &blue,
		},
		"in a folder that changed since": {
			before: func(d *disk) { d.use("a", red) },
			after:  func(d *disk) { d.use("a", blue) }, first: "a", now: "a", err: ErrOtherTeam,
		},
		"in a folder that had another team for a while": {
			before: func(d *disk) { d.use("a", red) },
			after:  func(d *disk) { d.use("a", blue); d.use("a", red) }, first: "a", now: "a", err: ErrOtherTeam,
		},
		"in a folder that changed through a removal": {
			before: func(d *disk) { d.use("a", red) },
			after:  func(d *disk) { d.remove("a"); d.use("a", blue) }, first: "a", now: "a", err: ErrOtherTeam,
		},
		"in a folder that got a closer link since": {
			before: func(d *disk) { d.use("a", red) },
			after:  func(d *disk) { d.use("a/src", blue) }, first: "a/src", now: "a/src", err: ErrOtherTeam,
		},
		"in a folder linked again to the same team": {
			before: func(d *disk) { d.use("a", red) },
			after:  func(d *disk) { d.remove("a"); d.use("a", red) }, first: "a", now: "a", want: &red,
		},
		"moved to the folder of another team": {
			before: func(d *disk) { d.use("a", red); d.use("b", blue) }, first: "a", now: "b", err: ErrOtherTeam,
		},
		"moved to a folder without a link": {
			before: func(d *disk) { d.use("a", red) }, first: "a", now: "b", err: ErrNoLink,
		},
		"moved in the same team": {
			before: func(d *disk) { d.use("a", red) }, first: "a", now: "a/src", want: &red,
		},
	} {
		t.Run(name, func(t *testing.T) {
			d := newDisk(t)
			d.folder("a/src", "b")
			if test.before != nil {
				test.before(d)
			}
			time.Sleep(time.Millisecond)
			began := time.Now()
			if test.after != nil {
				test.after(d)
			}
			got, err := d.links().FindForSession(session.Session{Folder: d.path(test.now), FirstFolder: d.path(test.first), Started: began})
			if !errors.Is(err, test.err) || test.want != nil && got.Team != *test.want {
				t.Errorf("FindForSession() = %+v, %v, want %+v, %v", got, err, test.want, test.err)
			}
		})
	}
}

func TestASessionThatDoesNotSayHowItBegan(t *testing.T) {
	d := newDisk(t)
	d.folder("a")
	d.use("a", red)
	for name, s := range map[string]session.Session{
		"no date":   {Folder: d.path("a"), FirstFolder: d.path("a")},
		"no folder": {Folder: d.path("a"), Started: time.Now()},
	} {
		if got, err := d.links().FindForSession(s); !errors.Is(err, ErrUnknownStart) {
			t.Errorf("%s: FindForSession() = %+v, %v, want ErrUnknownStart", name, got, err)
		}
	}
	if got, err := d.links().FindForSession(session.Session{Folder: d.path("a"), FirstFolder: d.path("deleted"), Started: time.Now()}); err == nil {
		t.Errorf("first folder deleted: FindForSession() = %+v, want an error", got)
	}
}

func TestALinkNeverCoversTheHomeFolder(t *testing.T) {
	d := newDisk(t)
	for _, folder := range []string{d.home, filepath.Dir(d.home), "/"} {
		if _, err := d.file.Use(folder, red); !errors.Is(err, ErrHome) {
			t.Errorf("Use(%s) = %v, want ErrHome", folder, err)
		}
	}
	if len(d.links().changes) != 0 {
		t.Error("a link was made")
	}
}

func TestADamagedFileStopsEverything(t *testing.T) {
	d := newDisk(t)
	d.folder("a")
	d.use("a", red)
	good, err := os.ReadFile(d.file.path)
	d.must(err)
	for name, content := range map[string]string{
		"not JSON":              string(good) + "{\n",
		"empty line":            string(good) + "\n",
		"cut":                   string(good[:len(good)-5]),
		"without its end":       strings.TrimSuffix(string(good), "\n"),
		"without a folder":      string(good) + `{"at":"2026-12-30T09:00:00Z","team":null}` + "\n",
		"with a relative path":  string(good) + `{"at":"2026-12-30T09:00:00Z","folder":"a","team":null}` + "\n",
		"with an ID of no team": string(good) + `{"at":"2026-12-30T09:00:00Z","folder":"/a","team":{"id":"payments"}}` + "\n",
	} {
		d.must(os.WriteFile(d.file.path, []byte(content), 0o600))
		if _, err := d.file.Read(); err == nil || !strings.Contains(err.Error(), d.file.path) {
			t.Errorf("%s: Read() = %v, want an error that names the file", name, err)
		}
		if _, err := d.file.Use(d.path("a"), blue); err == nil {
			t.Errorf("%s: Use() succeeded", name)
		}
		if after, err := os.ReadFile(d.file.path); err != nil || string(after) != content {
			t.Errorf("%s: the file changed", name)
		}
	}
}

func TestOnlyThePersonCanReadTheLinks(t *testing.T) {
	d := newDisk(t)
	d.folder("a")
	d.use("a", red)
	for path, want := range map[string]os.FileMode{d.file.path: 0o600, filepath.Dir(d.file.path): 0o700} {
		info, err := os.Stat(path)
		d.must(err)
		if got := info.Mode().Perm(); got != want {
			t.Errorf("mode of %s = %o, want %o", path, got, want)
		}
	}
}

func TestOtherTeamsIn(t *testing.T) {
	for name, test := range map[string]struct {
		setup func(d *disk)
		want  []string
	}{
		"no other link":       {func(d *disk) { d.folder("a/b"); d.use("a", red) }, nil},
		"the same team":       {func(d *disk) { d.folder("a/b"); d.use("a", red); d.use("a/b", red) }, nil},
		"a folder next to it": {func(d *disk) { d.folder("a", "a-other"); d.use("a", red); d.use("a-other", blue) }, nil},
		"the folder itself":   {func(d *disk) { d.folder("a"); d.use("a", blue); d.use("a", red) }, nil},
		"another team":        {func(d *disk) { d.folder("a/b/c"); d.use("a", red); d.use("a/b/c", blue) }, []string{"b/c"}},
		"a removed link":      {func(d *disk) { d.folder("a/b"); d.use("a", red); d.use("a/b", blue); d.remove("a/b") }, nil},
		"a link that changed": {func(d *disk) { d.folder("a/b"); d.use("a", red); d.use("a/b", blue); d.use("a/b", red) }, nil},
		"linked twice":        {func(d *disk) { d.folder("a/b"); d.use("a", red); d.use("a/b", blue); d.use("a/b", blue) }, []string{"b"}},
		"a worktree": {func(d *disk) {
			d.repository("repo")
			d.git("repo", "worktree", "add", "-q", d.path("a"))
			d.folder("repo/b", "a/b", "repo/c", "a/c")
			d.use("repo", red)
			d.use("repo/b", blue)
			d.use("repo/c", blue)
			d.use("a/c", red)
		}, []string{"b"}},
		"a worktree with its own link": {func(d *disk) {
			d.repository("repo")
			d.git("repo", "worktree", "add", "-q", d.path("a"))
			d.folder("repo/b", "a/b")
			d.use("repo/b", blue)
			d.use("a", red)
		}, nil},
		"a missing folder": {func(d *disk) {
			d.folder("a/b", "c")
			d.use("a", red)
			d.use("a/b", blue)
			d.move("a/b", "c/b")
		}, []string{"b"}},
	} {
		t.Run(name, func(t *testing.T) {
			d := newDisk(t)
			test.setup(d)
			got, err := d.links().OtherTeamsIn(d.path("a"), red.ID)
			for i := range got {
				got[i] = filepath.ToSlash(got[i])
			}
			if err != nil || !slices.Equal(got, test.want) {
				t.Errorf("OtherTeamsIn() = %q, %v, want %q", got, err, test.want)
			}
		})
	}
}
