package link

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

// place is the address of a folder, which may be missing: a folder of a repository
// is not on all its branches.
type place struct {
	// closest is the closest folder that exists at this address, and rest is what is
	// missing after it.
	closest fs.FileInfo
	rest    string
}

// placeOf never follows a symbolic link: what is behind one is somewhere else.
func placeOf(path string) place {
	for closest := path; ; closest = filepath.Dir(closest) {
		if info := infoOf(closest); info != nil || closest == filepath.Dir(closest) {
			rest, err := filepath.Rel(closest, path)
			if err != nil {
				rest = path
			}
			return place{closest: info, rest: rest}
		}
	}
}

func (p place) exists() bool { return p.closest != nil && p.rest == "." }

// is compares the folders and not their names, for the disks that ignore case.
func (p place) is(other place) bool {
	return p.closest != nil && other.closest != nil && os.SameFile(p.closest, other.closest) && strings.EqualFold(p.rest, other.rest)
}

// places lists the folders whose link applies to a folder, the closest first.
type places struct {
	list []place
	// same is the folder itself, then its place in the repository when it is in a worktree.
	same []place
	// problem says why the list stops too early. The links before it still count.
	problem error
	// worktree is when the last worktree on the way was created or repaired.
	worktree time.Time
}

// placesOf lists a folder and the ones above it. At the root of a worktree, the
// same place in its repository comes before the folders around it.
func placesOf(folder string) (places, error) {
	folder, err := resolve(folder)
	if err != nil {
		return places{}, err
	}
	var found places
	// Two repositories that each contain a worktree of the other would never end.
	seen := map[string]bool{}
	var add func(folder string)
	add = func(folder string) {
		found.same = append(found.same, placeOf(folder))
		for current := folder; !seen[current] && found.problem == nil; current = filepath.Dir(current) {
			seen[current] = true
			here := placeOf(current)
			found.list = append(found.list, here)
			if !here.exists() {
				continue
			}
			repository, created, err := repositoryOf(current)
			if err != nil {
				found.problem = err
				return
			}
			if repository == "" {
				continue
			}
			if created.After(found.worktree) {
				found.worktree = created
			}
			inside, err := filepath.Rel(current, folder)
			if err != nil {
				found.problem = err
				return
			}
			add(filepath.Join(repository, inside))
		}
	}
	add(folder)
	return found, nil
}

// replacedPlacesOf lists the places that a folder had before a symbolic link
// replaced one of them. It is empty when there is no such link on the way.
func replacedPlacesOf(folder string) places {
	folder = filepath.Clean(folder)
	if resolved, err := resolve(folder); err != nil || resolved == folder {
		return places{}
	}
	var found places
	for current := folder; ; current = filepath.Dir(current) {
		found.list = append(found.list, placeOf(current))
		if current == filepath.Dir(current) {
			return found
		}
	}
}

// infoOf describes what is at an address, or nothing when a symbolic link on the
// way leads somewhere else.
func infoOf(path string) fs.FileInfo {
	if resolved, err := filepath.EvalSymlinks(path); err != nil || resolved != path {
		return nil
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil
	}
	return info
}

// These settings say where the folder of a repository is.
var (
	bare      = regexp.MustCompile(`(?mi)^\s*bare\s*=\s*true\s*$`)
	elsewhere = regexp.MustCompile(`(?mi)^\s*worktree\s*=`)
)

// repositoryOf returns the main folder of the repository when a folder is the root
// of one of its worktrees, with the date of the worktree, and nothing otherwise.
//
// It reads the files that gitrepository-layout(5) describes, instead of asking git,
// which follows the settings of the folder. The folder says that it is a worktree,
// but only what its repository says is trusted: otherwise, any folder could claim
// the team of another one.
func repositoryOf(folder string) (repository string, created time.Time, err error) {
	path := filepath.Join(folder, ".git")
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
		return "", time.Time{}, nil
	}
	if err != nil {
		return "", time.Time{}, fmt.Errorf("the Git files of %q cannot be read", folder)
	}
	if !info.Mode().IsRegular() {
		return "", time.Time{}, nil // The repository itself.
	}
	unknown := fmt.Errorf("%q is a worktree, but its repository does not know it. If one of them was moved, "+
		"run \"git worktree repair\". Otherwise, link this folder itself", folder)
	pointer, err := readSmall(path)
	target, ok := strings.CutPrefix(pointer, "gitdir: ")
	if err != nil || !ok {
		return "", time.Time{}, unknown
	}
	// Such as payments/.git/worktrees/fix.
	entry, err := filepath.EvalSymlinks(from(folder, target))
	if err != nil {
		return "", time.Time{}, unknown
	}
	// Only a worktree has this file. A submodule follows the folder that contains it.
	if _, err := os.Lstat(filepath.Join(entry, "commondir")); errors.Is(err, fs.ErrNotExist) {
		return "", time.Time{}, nil
	}
	back, err := readSmall(filepath.Join(entry, "gitdir"))
	known := infoOf(filepath.Dir(from(entry, back)))
	itself := infoOf(folder)
	if err != nil || known == nil || itself == nil || !os.SameFile(known, itself) || filepath.Base(filepath.Dir(entry)) != "worktrees" {
		return "", time.Time{}, unknown
	}
	shared := filepath.Dir(filepath.Dir(entry))
	settings, err := readSmall(filepath.Join(shared, "config"))
	if err != nil {
		return "", time.Time{}, unknown
	}
	// Some commands, such as git sparse-checkout, move settings to this file.
	if more, err := readSmall(filepath.Join(shared, "config.worktree")); err == nil {
		settings += "\n" + more
	}
	normal := filepath.Base(shared) == ".git"
	if elsewhere.MatchString(settings) || !normal && !bare.MatchString(settings) {
		// A submodule, or a repository made with --separate-git-dir.
		return "", time.Time{}, fmt.Errorf("the repository of %q keeps its Git files in another folder, "+
			"so its link cannot be found. Link this folder itself", folder)
	}
	if normal {
		shared = filepath.Dir(shared)
	}
	return shared, info.ModTime(), nil
}

// maxSmall is far above the size of the files of Git that are read here.
const maxSmall = 1024 * 1024

// readSmall reads a normal file. Anything else, such as a pipe, could block.
func readSmall(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Size() > maxSmall {
		return "", errors.New("this is not a file of Git")
	}
	content, err := os.ReadFile(path) //nolint:gosec // Only used to find a repository, never shown.
	return string(content), err
}

// from reads a path in a file of Git, which can be relative to a folder.
func from(folder, path string) string {
	path = strings.TrimRight(path, "\r\n")
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(folder, path)
}
