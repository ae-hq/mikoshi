package session

import (
	"context"
	"errors"
	"net/url"
	"os/exec"
	"path/filepath"
	"strings"
)

// Repository is the Git repository of a folder. Neither field contains a path.
type Repository struct {
	// Name comes from the address of "origin", so that it is the same for the
	// whole team. Without one, it is the name of the main folder.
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
	if failure, ok := errors.AsType[*commandError](err); ok && strings.Contains(failure.stderr, "not a git repository") {
		return Repository{}, ErrNoRepository
	}
	if err != nil {
		return Repository{}, err
	}
	origin, err := optional(git(ctx, folder, "config", "--get", "remote.origin.url"))
	if err != nil {
		return Repository{}, err
	}
	branch, err := optional(git(ctx, folder, "symbolic-ref", "--quiet", "--short", "HEAD"))
	if err != nil {
		return Repository{}, err
	}

	name := nameFromAddress(origin)
	if name == "" {
		name = strings.TrimSuffix(filepath.Base(strings.TrimSuffix(shared, "/.git")), ".git")
	}
	return Repository{Name: name, Branch: branch}, nil
}

func git(ctx context.Context, folder string, args ...string) (string, error) {
	output, err := run(ctx, "git", append([]string{"-C", folder}, args...)...)
	return strings.TrimSuffix(string(output), "\n"), err
}

// optional accepts the status 1, with which git says that a value is not set.
func optional(value string, err error) (string, error) {
	if exit, ok := errors.AsType[*exec.ExitError](err); ok && exit.ExitCode() == 1 {
		return "", nil
	}
	return value, err
}

// nameFromAddress returns the last part of the address of a repository. The rest
// can contain a password.
func nameFromAddress(address string) string {
	if strings.Contains(address, "://") {
		parsed, err := url.Parse(address)
		if err != nil {
			return ""
		}
		address = parsed.Path
	}
	address = strings.TrimSuffix(strings.TrimRight(address, "/"), "/.git")
	return strings.TrimSuffix(address[strings.LastIndexAny(address, `/:\`)+1:], ".git")
}
