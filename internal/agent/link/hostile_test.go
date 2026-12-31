package link

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/madaagain/mikoshi/internal/agent/session"
	"github.com/madaagain/mikoshi/internal/protocol"
)

// commit records everything in a repository.
func (d *disk) commit(folder string) {
	d.t.Helper()
	d.git(folder, "add", ".")
	d.git(folder, "-c", "user.name=A", "-c", "user.email=a@example.com", "commit", "--quiet", "--message", "Next")
}

// The folder of a client is linked to blue, in a repository of red. No link, an
// error or blue are fine for the same folder in a worktree, but never red.
func TestAWorktreeNeverIgnoresACloserLinkOfItsRepository(t *testing.T) {
	for name, hide := range map[string]func(d *disk){
		"the repository is on a branch without the folder": func(d *disk) {
			d.git("a", "checkout", "--quiet", "-b", "without")
			d.git("a", "rm", "--quiet", "-r", "client")
			d.git("a", "-c", "user.name=A", "-c", "user.email=a@example.com", "commit", "--quiet", "--message", "Without")
		},
		"the repository has a file instead of the folder": func(d *disk) {
			d.must(os.RemoveAll(d.path("a/client")))
			d.write("a/client", "")
		},
	} {
		t.Run(name, func(t *testing.T) {
			d := newDisk(t)
			d.repository("a")
			d.write("a/client/main.go", "package main")
			d.commit("a")
			d.git("a", "worktree", "add", "--quiet", "../fix")
			d.use("a", red)
			d.use("a/client", blue)
			if got, err := d.links().Find(d.path("fix/client")); err != nil || got.Team != blue {
				t.Fatalf("before: Find() = %+v, %v, want blue", got, err)
			}
			hide(d)
			if got, err := d.links().Find(d.path("fix/client")); err == nil && got.Team.ID == red.ID {
				t.Errorf("Find() = red, by the link of %s, but the person linked this folder to blue", got.Folder)
			}
		})
	}
}

// The files of a repository can be away from its folder. Its worktrees must follow
// the folder that the person linked, or say that they cannot.
func TestAWorktreeOfARepositoryWhoseFilesAreElsewhere(t *testing.T) {
	for name, setup := range map[string]func(d *disk){
		"a submodule with its own link": func(d *disk) {
			d.repository("library")
			d.repository("b")
			d.git("b", "-c", "protocol.file.allow=always", "submodule", "--quiet", "add", d.path("library"), "library")
			d.commit("b")
			d.use("b", blue)
			d.use("b/library", red)
			d.git("b/library", "worktree", "add", "--quiet", d.path("fix"))
		},
		"a separate folder for git": func(d *disk) {
			d.write("a/api/main.go", "package main")
			d.folder("gits", "b")
			d.git("a", "init", "--quiet", "--separate-git-dir", d.path("gits/a.git"))
			d.commit("a")
			d.use("a", red)
			d.use("b", blue)
			d.git("a", "worktree", "add", "--quiet", d.path("b/fix"))
			d.symlink("b/fix", "fix")
		},
	} {
		t.Run(name, func(t *testing.T) {
			d := newDisk(t)
			setup(d)
			if got, err := d.links().Find(d.path("fix")); err == nil && got.Team.ID == blue.ID {
				t.Errorf("Find() = blue, by the link of %s, but the repository is linked to red", got.Folder)
			}
		})
	}
}

// Each session begins in a folder of red and knows its code. The disk changes, then
// the same address belongs to blue. The session must stay out of blue.
func TestASessionStaysOutOfTheNewTeamWhenTheDiskChanges(t *testing.T) {
	for name, test := range map[string]struct {
		folder        string
		before, after func(d *disk)
	}{
		"the project moved to blue, with a symbolic link at its old address": {
			folder: "a",
			before: func(d *disk) { d.folder("a", "b"); d.use("a", red); d.use("b", blue) },
			after:  func(d *disk) { d.move("a", "b/a"); d.symlink("b/a", "a") },
		},
		"the repository of the worktree moved to blue": {
			folder: "fix",
			before: func(d *disk) {
				d.repository("a")
				d.folder("b")
				d.git("a", "worktree", "add", "--quiet", "../fix")
				d.use("a", red)
				d.use("b", blue)
			},
			after: func(d *disk) {
				d.move("a", "b/a")
				d.git("b/a", "worktree", "repair", d.path("fix"))
			},
		},
		"a worktree of blue replaced the one of red": {
			folder: "fix",
			before: func(d *disk) {
				d.repository("a")
				d.repository("b")
				d.git("a", "worktree", "add", "--quiet", "../fix")
				d.use("a", red)
				d.use("b", blue)
			},
			after: func(d *disk) {
				d.git("a", "worktree", "remove", "../fix")
				d.git("b", "worktree", "add", "--quiet", "../fix")
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			d := newDisk(t)
			test.before(d)
			time.Sleep(time.Millisecond)
			s := session.Session{Folder: d.path(test.folder), FirstFolder: d.path(test.folder), Started: time.Now()}
			if got, err := d.links().FindForSession(s); err != nil || got.Team != red {
				t.Fatalf("before: FindForSession() = %+v, %v, want red", got, err)
			}
			time.Sleep(time.Millisecond)
			test.after(d)
			if got, err := d.links().FindForSession(s); err == nil && got.Team.ID == blue.ID {
				t.Errorf("FindForSession() = blue, by the link of %s, but the session knows the code of red", got.Folder)
			}
		})
	}
}

// The link of the worktree itself still counts when the rest cannot be found.
func TestABrokenWorktreeCanStillBeLinked(t *testing.T) {
	d := newDisk(t)
	d.repository("a")
	d.git("a", "worktree", "add", "--quiet", "../fix")
	d.must(os.RemoveAll(d.path("a")))
	d.use("fix", red)
	if got, err := d.links().Find(d.path("fix/api")); err != nil || got.Team != red {
		t.Errorf("Find() = %+v, %v, want red", got, err)
	}
	d.remove("fix")
	if got, err := d.links().Find(d.path("fix")); err == nil || errors.Is(err, ErrNoLink) {
		t.Errorf("after the removal: Find() = %+v, %v, want the reason", got, err)
	}
}

func TestUnusualLayouts(t *testing.T) {
	const composed, decomposed = "caf\u00e9", "cafe\u0301"
	for name, test := range map[string]struct {
		setup  func(d *disk)
		folder string
		want   protocol.Team
	}{
		"a hidden repository with settings for each worktree": {func(d *disk) {
			d.repository("a")
			d.git("", "clone", "--quiet", "--bare", "a", "b/.bare")
			d.git("b/.bare", "worktree", "add", "--quiet", "../fix")
			d.git("b/fix", "sparse-checkout", "set", "api")
			d.use("b", blue)
		}, "b/fix/api", blue},
		"relative paths": {func(d *disk) {
			d.repository("a")
			d.folder("b")
			d.git("a", "worktree", "add", "--quiet", "--relative-paths", "../b/fix")
			d.use("a", red)
			d.use("b", blue)
		}, "b/fix/api", red},
		"a worktree in its own repository": {func(d *disk) {
			d.repository("a")
			d.git("a", "worktree", "add", "--quiet", ".claude/worktrees/fix")
			d.use("a", red)
			d.use("a/api", blue)
		}, "a/.claude/worktrees/fix/api", blue},
		"a worktree in a worktree of another repository": {func(d *disk) {
			d.repository("a")
			d.repository("b")
			d.git("a", "worktree", "add", "--quiet", "../fix")
			d.git("b", "worktree", "add", "--quiet", "../fix/inner")
			d.use("a", red)
			d.use("b", blue)
		}, "fix/inner/api", blue},
		"a submodule in a folder named worktrees": {func(d *disk) {
			d.repository("library")
			d.repository("a")
			d.git("a", "-c", "protocol.file.allow=always", "submodule", "--quiet", "add", d.path("library"), "worktrees/library")
			d.use("a", red)
		}, "a/worktrees/library/api", red},
		"two repositories with a worktree of each other": {func(d *disk) {
			d.repository("a")
			d.repository("b")
			d.git("a", "worktree", "add", "--quiet", "../b/of-a")
			d.git("b", "worktree", "add", "--quiet", "../a/of-b")
			d.use("a", red)
			d.use("b", blue)
		}, "b/of-a/api", red},
		"two repositories with a worktree of each other, and one link": {func(d *disk) {
			d.repository("a")
			d.repository("work/b")
			d.git("a", "worktree", "add", "--quiet", "../work/b/of-a")
			d.git("work/b", "worktree", "add", "--quiet", "../../a/of-b")
			d.use("work", blue)
		}, "a/of-b/api", blue},
	} {
		t.Run(name, func(t *testing.T) {
			d := newDisk(t)
			test.setup(d)
			if got, err := d.links().Find(d.path(test.folder)); err != nil || got.Team != test.want {
				t.Errorf("Find() = %+v, %v, want %s", got, err, test.want.ID)
			}
			time.Sleep(time.Millisecond)
			s := session.Session{Folder: d.path(test.folder), FirstFolder: d.path(test.folder), Started: time.Now()}
			if got, err := d.links().FindForSession(s); err != nil || got.Team != test.want {
				t.Errorf("FindForSession() = %+v, %v, want %s", got, err, test.want.ID)
			}
		})
	}

	t.Run("links made with another case, and a folder that is missing in the repository", func(t *testing.T) {
		d := newDisk(t)
		d.repository("Repo")
		d.write("Repo/client/main.go", "package main")
		d.commit("Repo")
		if _, err := os.Stat(d.path("repo")); err != nil {
			t.Skip("this disk makes a difference between the two names")
		}
		d.git("Repo", "worktree", "add", "--quiet", "../fix")
		d.use("repo", red)
		d.use("repo/client", blue)
		d.must(os.RemoveAll(d.path("Repo/client")))
		got, err := d.links().Find(d.path("fix/client"))
		if err != nil || got.Team != blue {
			t.Errorf("Find() = %+v, %v, want blue", got, err)
		}
		if own, err := got.IsOf(d.path("fix/client")); err != nil || own {
			t.Errorf("IsOf() = %t, %v, want false", own, err)
		}
	})

	// Two names of the same folder share a link, and its last change counts.
	for name, names := range map[string][2]string{
		"another case": {"Payments", "PAYMENTS"},
		"accents":      {composed, decomposed},
	} {
		t.Run(name, func(t *testing.T) {
			d := newDisk(t)
			d.folder(names[0] + "/src")
			if _, err := os.Stat(d.path(names[1])); err != nil {
				t.Skip("this disk makes a difference between the two names")
			}
			d.use(names[0], red)
			d.use(names[1], blue)
			for _, folder := range names {
				if got, err := d.links().Find(d.path(folder + "/src")); err != nil || got.Team != blue {
					t.Errorf("Find(%q) = %+v, %v, want blue", folder, got, err)
				}
			}
			d.remove(names[0])
			for _, folder := range names {
				if got, err := d.links().Find(d.path(folder + "/src")); !errors.Is(err, ErrNoLink) {
					t.Errorf("after the removal: Find(%q) = %+v, %v, want ErrNoLink", folder, got, err)
				}
			}
		})
	}
}

// What cannot be read must not be mistaken for something that does not exist.
func TestAFolderThatCannotBeRead(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root can read everything")
	}
	lock := func(d *disk, name string) {
		d.must(os.Chmod(d.path(name), 0))
		d.t.Cleanup(func() { _ = os.Chmod(d.path(name), 0o700) }) //nolint:gosec // A folder has to be executable.
	}
	t.Run("the folder itself", func(t *testing.T) {
		d := newDisk(t)
		d.folder("a/locked")
		d.use("a", red)
		d.use("a/locked", blue)
		lock(d, "a/locked")
		if got, err := d.links().Find(d.path("a/locked")); err == nil && got.Team.ID == red.ID {
			t.Errorf("Find() = %+v, want blue or an error", got)
		}
	})
	t.Run("the same folder in the repository", func(t *testing.T) {
		d := newDisk(t)
		d.repository("a")
		d.write("a/clients/one/main.go", "package main")
		d.commit("a")
		d.git("a", "worktree", "add", "--quiet", "../fix")
		d.use("a", red)
		d.use("a/clients/one", blue)
		lock(d, "a/clients")
		if got, err := d.links().Find(d.path("fix/clients/one")); err == nil && got.Team.ID == red.ID {
			t.Errorf("Find() = red, by the link of %s, want blue or an error", got.Folder)
		}
	})
	t.Run("a link that has nothing to do with it", func(t *testing.T) {
		d := newDisk(t)
		d.folder("a", "secret/b")
		d.use("a", red)
		d.use("secret/b", blue)
		lock(d, "secret")
		if got, err := d.links().Find(d.path("a")); err != nil || got.Team != red {
			t.Errorf("Find() = %+v, %v, want red", got, err)
		}
	})
}

func TestManyCommandsAtTheSameTime(t *testing.T) {
	const commands = 100
	d := newDisk(t)
	for i := range commands {
		d.folder(fmt.Sprint("p", i))
	}
	// Long enough to need several blocks of the disk.
	long := protocol.Team{ID: red.ID, Name: strings.Repeat("é", 5000)}
	var group sync.WaitGroup
	for i := range commands {
		group.Go(func() {
			if _, err := d.file.Use(d.path(fmt.Sprint("p", i)), long); err != nil {
				t.Errorf("Use() = %v", err)
			}
		})
		group.Go(func() {
			if _, err := d.file.Read(); err != nil {
				t.Errorf("Read() = %.200v", err)
			}
		})
	}
	group.Wait()
	links := d.links()
	for i := range commands {
		if got, err := links.Find(d.path(fmt.Sprint("p", i))); err != nil || got.Team != long {
			t.Errorf("the link %d was lost: %v", i, err)
		}
	}
}
