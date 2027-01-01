// Package link decides which team a folder works for, from the links that the
// person made with "mikoshi use".
//
// Nothing in a folder can choose its team: the links are in the settings of the
// user, and what a repository contains is never trusted.
package link

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"
	"uuid"

	"github.com/madaagain/mikoshi/internal/agent/session"
	"github.com/madaagain/mikoshi/internal/protocol"
)

// These errors all mean that a folder or a session stays outside of Mikoshi.
var (
	ErrNoLink       = errors.New("this folder is linked to no team")
	ErrOtherTeam    = errors.New("this session began when its folder belonged to another team")
	ErrUnknownStart = errors.New("this session does not say when and where it began")
	ErrNewWorktree  = errors.New("the worktree of this session was created or repaired after the session began")
)

// ErrHome refuses a link that would cover every project of a person.
var ErrHome = errors.New("a link here would cover your whole home folder. Go to the folder of a project first")

// Link gives a folder, and what is under it, to a team.
type Link struct {
	Folder string
	Team   protocol.Team
}

// File keeps the links of a person. It is a history: each line is a change, and
// the last one of a folder counts. The past is needed to know the team of a folder
// when a session began.
type File struct {
	home, path string
}

// change is a line of the file.
type change struct {
	At     time.Time `json:"at"`
	Folder string    `json:"folder"`
	// Team is nil when the link was removed.
	Team *protocol.Team `json:"team"`

	// place is where the folder was when the file was read.
	place place
}

// In returns the file of links of the person who has this home folder. No variable
// can move it, because a repository can set variables for an agent.
func In(home string) File {
	return File{home: home, path: filepath.Join(home, ".mikoshi", "links.jsonl")}
}

// Links is what the file contained when it was read.
type Links struct {
	changes []change
}

// Read returns the links. A file that is damaged is an error, because a missing
// line could give a folder to the wrong team.
func (f File) Read() (Links, error) {
	data, err := os.ReadFile(f.path)
	if errors.Is(err, fs.ErrNotExist) {
		return Links{}, nil
	}
	if err != nil {
		return Links{}, err
	}
	var links Links
	number := 0
	known := map[string]place{}
	for line := range bytes.Lines(data) {
		number++
		var read change
		err := json.Unmarshal(line, &read)
		// A line that was cut could be joined to the next one.
		if err == nil && (read.At.IsZero() || !filepath.IsAbs(read.Folder) || !bytes.HasSuffix(line, []byte("\n"))) {
			err = errors.New("it is not complete")
		}
		if err != nil {
			return Links{}, fmt.Errorf("line %d of %s is damaged: %w", number, f.path, err)
		}
		if _, ok := known[read.Folder]; !ok {
			known[read.Folder] = placeOf(read.Folder)
		}
		read.place = known[read.Folder]
		links.changes = append(links.changes, read)
	}
	return links, nil
}

// Use links a folder to a team, instead of the one it had, and returns the link.
func (f File) Use(folder string, team protocol.Team) (Link, error) {
	folder, err := resolve(folder)
	if err != nil {
		return Link{}, err
	}
	home, err := resolve(f.home)
	if err != nil {
		return Link{}, err
	}
	if inside, err := isInside(home, folder); err != nil || inside {
		return Link{}, errors.Join(err, ErrHome)
	}
	return Link{Folder: folder, Team: team}, f.add(change{Folder: folder, Team: &team})
}

// Remove removes a link that Find returned.
func (f File) Remove(link Link) error {
	return f.add(change{Folder: link.Folder})
}

// add writes a line at once, so that two commands at the same time cannot lose the
// change of the other.
func (f File) add(added change) error {
	// Nothing can be added after a damaged line.
	if _, err := f.Read(); err != nil {
		return err
	}
	added.At = time.Now()
	line, err := json.Marshal(added)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(f.path), 0o700); err != nil {
		return err
	}
	file, err := os.OpenFile(f.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = file.Write(append(line, '\n'))
	return errors.Join(err, file.Close())
}

// Find returns the link of a folder: its own, or the closest one above it. A
// worktree follows its repository before the folders around it.
func (l Links) Find(folder string) (Link, error) {
	found, err := placesOf(folder)
	if err != nil {
		return Link{}, err
	}
	return l.of(found).now()
}

// HadOtherTeam tells whether the folder of a link belonged to another team before.
func (l Links) HadOtherTeam(link Link) (bool, error) {
	found, err := placesOf(link.Folder)
	return l.of(found).hadOther(link.Team, 0), err
}

// FindForSession returns the link of a session: the one of its folder, unless that
// folder, or the one where the session began, had another team since then.
//
// The past comes from the changes of the links, not of the disk. So this misses a
// project that took the address of another one, and the folders that the session
// went through in between.
func (l Links) FindForSession(s session.Session) (Link, error) {
	link, err := l.Find(s.Folder)
	if err != nil {
		return Link{}, err
	}
	if s.Started.IsZero() || s.FirstFolder == "" {
		return Link{}, ErrUnknownStart
	}
	start := slices.IndexFunc(l.changes, func(c change) bool { return !c.At.Before(s.Started) })
	if start < 0 {
		start = len(l.changes)
	}
	for _, folder := range []string{s.Folder, s.FirstFolder} {
		found, err := placesOf(folder)
		if err != nil {
			return Link{}, err
		}
		// Otherwise, another repository could have taken the place of the first one.
		if folder == s.FirstFolder && found.worktree.After(s.Started) {
			return Link{}, ErrNewWorktree
		}
		past := l.of(found)
		if past.hadOther(link.Team, start) || l.of(replacedPlacesOf(folder)).hadOther(link.Team, start) {
			return Link{}, ErrOtherTeam
		}
		if past.problem != nil && past.after(start) == nil {
			return Link{}, past.problem
		}
	}
	return link, nil
}

// OtherTeamsIn returns the folders inside another one that do not belong to a team, with
// their relative paths. In a worktree, the links inside its repository count too. The
// worktrees inside the folder are left out, unless they have links of their own.
func (l Links) OtherTeamsIn(folder string, team uuid.UUID) ([]string, error) {
	folder, err := resolve(folder)
	if err != nil {
		return nil, err
	}
	places, err := placesOf(folder)
	if err != nil {
		return nil, err
	}
	var found []string
	for _, c := range l.changes {
		if c.Team == nil || c.Team.ID == team {
			continue
		}
		for _, same := range places.same {
			inside := pathFrom(same, c.Folder)
			if inside == "" || slices.Contains(found, inside) {
				continue
			}
			// When the team of a folder is not certain, nobody reads it.
			if now, err := l.Find(filepath.Join(folder, inside)); err != nil || now.Team.ID != team {
				found = append(found, inside)
			}
		}
	}
	return found, nil
}

// pathFrom returns the path that leads from a folder to another one under it, or nothing.
func pathFrom(top place, folder string) string {
	inside := ""
	for current := folder; ; current = filepath.Dir(current) {
		if placeOf(current).is(top) {
			return inside
		}
		if current == filepath.Dir(current) {
			return ""
		}
		inside = filepath.Join(filepath.Base(current), inside)
	}
}

// history is the changes that concern a folder.
type history struct {
	changes []change
	// distances says how far the folder of each change is. It is negative when the
	// change does not concern the folder.
	distances []int
	problem   error
}

func (l Links) of(found places) history {
	h := history{changes: l.changes, distances: make([]int, len(l.changes)), problem: found.problem}
	for i, c := range l.changes {
		h.distances[i] = slices.IndexFunc(found.list, func(p place) bool { return p.is(c.place) })
	}
	return h
}

// now returns the link that applies today.
func (h history) now() (Link, error) {
	if link := h.after(len(h.changes)); link != nil {
		return *link, nil
	}
	if h.problem != nil {
		return Link{}, h.problem
	}
	return Link{}, ErrNoLink
}

// hadOther tells whether another team had the folder at some point, from the state
// after the first changes until today.
func (h history) hadOther(team protocol.Team, first int) bool {
	for count := first; count <= len(h.changes); count++ {
		// Only a change of this folder can make a difference.
		if count > first && h.distances[count-1] < 0 {
			continue
		}
		if past := h.after(count); past != nil && past.Team.ID != team.ID {
			return true
		}
	}
	return false
}

// after returns the link of the folder after the first changes, or nil.
func (h history) after(count int) *Link {
	last := map[int]change{}
	for i, c := range h.changes[:count] {
		if h.distances[i] >= 0 {
			last[h.distances[i]] = c
		}
	}
	var closest *Link
	nearest := 0
	for distance, c := range last {
		if c.Team != nil && (closest == nil || distance < nearest) {
			closest, nearest = &Link{Folder: c.Folder, Team: *c.Team}, distance
		}
	}
	return closest
}

// isInside tells whether a folder is another one, or somewhere under it.
func isInside(folder, other string) (bool, error) {
	info, err := os.Stat(other)
	if err != nil {
		return false, err
	}
	for {
		current, err := os.Stat(folder)
		if err != nil || os.SameFile(current, info) {
			return err == nil, err
		}
		if folder == filepath.Dir(folder) {
			return false, nil
		}
		folder = filepath.Dir(folder)
	}
}

func resolve(folder string) (string, error) {
	folder, err := filepath.Abs(folder)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(folder)
}

// IsOf tells whether this is the own link of a folder, and not one that it follows.
func (l Link) IsOf(folder string) (bool, error) {
	folder, err := resolve(folder)
	return placeOf(folder).is(placeOf(l.Folder)), err
}
