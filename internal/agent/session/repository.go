package session

import (
	"context"
	"errors"
	"net/url"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// Repository is the Git repository of a folder. Neither field contains a path,
// but both can come from a cloned repository, so they are not safe in a command,
// a path or a page.
type Repository struct {
	// Name comes from the address of "origin", so that it is the same for the
	// whole team. Without one, or with one that is not understood, it is the name
	// of the main folder.
	Name string
	// Branch is empty when no branch is checked out.
	Branch string
}

// ErrNoRepository means that a folder is not in a Git repository.
var ErrNoRepository = errors.New("this folder is not in a Git repository")

// ReadRepository reads the repository of a folder, which can be a worktree.
func ReadRepository(ctx context.Context, folder string) (Repository, error) {
	// Worktrees share this folder, which is in the main one.
	shared, err := git(ctx, folder, "rev-parse", "--path-format=absolute", "--git-common-dir")
	// A worktree that lost its repository gives a different message.
	if failure, ok := errors.AsType[*commandError](err); ok && strings.Contains(failure.stderr, "not a git repository (or any") {
		return Repository{}, ErrNoRepository
	}
	if err != nil {
		return Repository{}, err
	}
	origins, err := git(ctx, folder, "config", "--get-all", "remote.origin.url")
	// The status 1 means that there is no origin.
	if exit, ok := errors.AsType[*exec.ExitError](err); ok && exit.ExitCode() == 1 {
		origins, err = "", nil
	}
	if err != nil {
		return Repository{}, err
	}
	branch, err := git(ctx, folder, "branch", "--show-current")
	if err != nil {
		return Repository{}, err
	}

	// Git fetches from the first address, and only pushes to the others.
	origin, _, _ := strings.Cut(origins, "\n")
	name := nameFromAddress(origin)
	if name == "" {
		// The shared folder is payments/.git, payments/.bare or payments.git.
		if base := filepath.Base(shared); base == ".git" || base == ".bare" {
			shared = filepath.Dir(shared)
		}
		name = strings.TrimSuffix(filepath.Base(shared), ".git")
	}
	return Repository{Name: name, Branch: branch}, nil
}

func git(ctx context.Context, folder string, args ...string) (string, error) {
	output, err := run(ctx, "git", append([]string{"-C", folder}, args...)...)
	return strings.TrimSuffix(string(output), "\n"), err
}

// notInName matches what the name of a repository never contains. It means that
// the address was not understood, and that the name may hold a password.
var notInName = regexp.MustCompile(`[@?/\\\pC]`)

// nameFromAddress returns the last part of the address of a repository, or
// nothing when it is not clearly a name.
func nameFromAddress(address string) string {
	if strings.Contains(address, "://") {
		parsed, err := url.Parse(address)
		if err != nil {
			return ""
		}
		address = parsed.EscapedPath()
	} else if strings.Contains(address, "?") || strings.Contains(address, "::") {
		// Neither the parameters of a page nor a command, as in "ext::ssh host",
		// have a name at the end.
		return ""
	}
	address = strings.TrimRight(address, "/")
	address = strings.TrimSuffix(strings.TrimSuffix(address, "/.git"), "/.bare")
	name, err := url.PathUnescape(address[strings.LastIndexAny(address, `/:\`)+1:])
	name = strings.TrimSuffix(name, ".git")
	if err != nil || name == "." || name == ".." || notInName.MatchString(name) {
		return ""
	}
	return name
}
