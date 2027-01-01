package privacy

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

const (
	// maxEntries is far more than a large repository, once its dependencies are left out.
	maxEntries     = 500_000
	maxBlockedFile = 8 << 20
	maxBlocked     = 32 << 20
	maxNames       = 50_000
	maxValues      = 32 << 20
	// shortValue is the smallest value that is hidden.
	shortValue = 6
	// longValue is enough to recognize a value inside a longer word.
	longValue = 16
)

// value is a secret found in a blocked file.
type value string

func (v value) find(text string) []span {
	var found []span
	for from := 0; ; {
		at := strings.Index(text[from:], string(v))
		if at < 0 {
			return found
		}
		at += from
		end := at + len(v)
		if len(v) >= longValue || !continues(firstRune(text[end:]), lastRune(text[:end])) &&
			(!continues(lastRune(text[:at]), firstRune(text[at:])) || separated.MatchString(text[max(0, at-maxSeparator):at])) {
			found = append(found, span{at, end})
		}
		from = at + 1
	}
}

func lastRune(text string) rune  { r, _ := utf8.DecodeLastRuneInString(text); return r }
func firstRune(text string) rune { r, _ := utf8.DecodeRuneInString(text); return r }

// separated is what ends with a letter or a digit without being a part of a word: a
// character that code or an address writes in another way, or "mysql -p".
var separated = regexp.MustCompile(`(?:\\[abfnrtv]|\\x[0-9a-fA-F]{2}|\\u[0-9a-fA-F]{4}|%[0-9a-fA-F]{2}| -p)$`)

const maxSeparator = len(`\u0000`)

// continues tells whether a character next to a value makes a longer word with its edge.
// Many languages put no space around a word in Latin letters, as in Chinese or Korean.
func continues(next, edge rune) bool {
	if next == utf8.RuneError || !unicode.IsLetter(next) && !unicode.IsDigit(next) {
		return false
	}
	return isLatin(next) || unicode.IsLetter(edge) && !isLatin(edge)
}

func isLatin(r rune) bool { return unicode.IsDigit(r) || unicode.Is(unicode.Latin, r) }

// blockedValues reads the blocked files of the project that a folder belongs to.
func blockedValues(ctx context.Context, folder string) ([]value, error) {
	folder, err := filepath.EvalSymlinks(folder)
	if err != nil {
		return nil, err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	if home, err = filepath.EvalSymlinks(home); err != nil {
		return nil, err
	}
	if contains(folder, home) {
		return nil, fmt.Errorf("%s holds a whole account, not a project", folder)
	}
	s := search{ctx: ctx, folder: folder, values: map[value]bool{}}
	root := repository(folder, home)
	patterns, err := s.patternsAbove(root)
	if err != nil {
		return nil, err
	}
	if err := s.visit(root, patterns, false); err != nil {
		return nil, err
	}
	values := make([]value, 0, len(s.values))
	for v := range s.values {
		values = append(values, v)
	}
	return values, nil
}

// repository returns the Git repository that holds a folder, or the folder itself.
func repository(folder, home string) string {
	for above := folder; !contains(above, home); above = filepath.Dir(above) {
		if _, err := os.Lstat(filepath.Join(above, ".git")); err == nil {
			return above
		}
		if above == filepath.Dir(above) {
			break
		}
	}
	return folder
}

func contains(folder, path string) bool {
	relative, err := filepath.Rel(folder, path)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

// search goes through a project.
type search struct {
	ctx     context.Context //nolint:containedctx // A search lives as long as one call.
	folder  string
	entries int
	size    int
	names   int
	kept    int
	values  map[value]bool
}

// patternsAbove returns what is left of the default patterns and of the project files
// above a folder, once inside it.
func (s *search) patternsAbove(root string) ([][]name, error) {
	var left [][]name
	for _, group := range Defaults() {
		for _, pattern := range group.Patterns {
			// Unlike the rules, this ignores the folders above: when a project is in a
			// blocked folder, all its files are not secrets.
			left = append(left, names(split("**/"+pattern)))
		}
	}
	for above, below := filepath.Dir(root), []string{filepath.Base(root)}; ; {
		patterns, err := readProjectFile(filepath.Join(above, ProjectFile))
		if err != nil {
			return nil, err
		}
		for _, pattern := range patterns {
			left = append(left, remainders(names(split(pattern)), names(below))...)
		}
		parent := filepath.Dir(above)
		if parent == above {
			return left, nil
		}
		above, below = parent, append([]string{filepath.Base(above)}, below...)
	}
}

// visit reads the blocked files of a folder. In a blocked folder, there are no patterns
// and every file is read.
func (s *search) visit(folder string, patterns [][]name, blocked bool) error {
	if !blocked && contains(folder, s.folder) {
		added, err := readProjectFile(filepath.Join(folder, ProjectFile))
		if err != nil {
			return err
		}
		patterns = append([][]name(nil), patterns...)
		for _, pattern := range added {
			patterns = append(patterns, names(split(pattern)))
		}
	}
	entries, err := os.ReadDir(folder)
	if err != nil {
		if s.entries == 0 {
			return err // Nothing of the project can be read.
		}
		return ignoreUnreadable(err)
	}
	if blocked && slices.ContainsFunc(entries, func(entry fs.DirEntry) bool { return entry.Name() == "pyvenv.cfg" }) {
		return nil // The programs of Python, in a folder that is often named .env.
	}
	for _, entry := range entries {
		if err := s.ctx.Err(); err != nil {
			return err
		}
		if s.entries++; s.entries > maxEntries {
			return fmt.Errorf("the project has more than %d files", maxEntries)
		}
		path := filepath.Join(folder, entry.Name())
		left, blocked := follow(patterns, newName(entry.Name()), blocked)
		switch {
		case entry.IsDir() && isGenerated(folder, entry.Name()):
		case entry.IsDir():
			err = s.visit(path, left, blocked)
		case blocked:
			err = s.read(path)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// isGenerated recognizes the folders with many files and no secret of the project.
func isGenerated(folder, name string) bool {
	return name == "node_modules" || name == "objects" && filepath.Base(folder) == ".git"
}

// follow returns what is left of the patterns inside an entry, and whether it is blocked.
func follow(patterns [][]name, entry name, blocked bool) ([][]name, bool) {
	if blocked {
		return nil, true
	}
	left := make([][]name, 0, len(patterns))
	seen := map[*name]bool{}
	for _, pattern := range patterns {
		if len(pattern) == 2 && pattern[0].text == "**" && pattern[1].text != "**" { // Most patterns.
			if pattern[1].matches(entry) {
				return nil, true
			}
			left = append(left, pattern)
			continue
		}
		for _, remaining := range remainders(pattern, []name{entry}) {
			if len(remaining) == 0 {
				return nil, true
			}
			// Without this, a pattern with many "**" would double at each level.
			if !seen[&remaining[0]] {
				seen[&remaining[0]] = true
				left = append(left, remaining)
			}
		}
	}
	return left, false
}

// ignoreUnreadable accepts what is gone, and what belongs to another user, such as the
// certificates of a container.
func ignoreUnreadable(err error) error {
	if errors.Is(err, fs.ErrPermission) || errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ELOOP) {
		return nil
	}
	return err
}

func (s *search) read(path string) error {
	info, err := os.Stat(path) // A blocked name can be a link to the real file.
	if err != nil {
		return ignoreUnreadable(err)
	}
	if !info.Mode().IsRegular() {
		return nil // Opening a pipe could wait forever.
	}
	file, err := os.Open(path) //nolint:gosec // The files of the project are read on purpose, and never shown.
	if err != nil {
		return ignoreUnreadable(err)
	}
	defer func() { _ = file.Close() }()
	start := make([]byte, 8<<10)
	read, err := io.ReadFull(file, start)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return err
	}
	if isBinary(start[:read]) {
		return nil // Nobody writes its content in a message.
	}
	rest, err := io.ReadAll(io.LimitReader(file, maxBlockedFile))
	if err != nil {
		return err
	}
	if s.size += read + len(rest); read+len(rest) > maxBlockedFile || s.size > maxBlocked {
		return fmt.Errorf("the blocked files are too large, at %s", path)
	}
	text := decode(append(start[:read], rest...))
	named := secretName.FindAllStringIndex(text, -1)
	if s.names += len(named); s.names > maxNames {
		return fmt.Errorf("the blocked files have too many values, at %s", path)
	}
	for found := range secretsOf(path, text, named) {
		for _, form := range writings(found) {
			if len(form) < shortValue || s.values[value(form)] {
				continue
			}
			s.values[value(form)] = true
			if s.kept += len(form); s.kept > maxValues {
				return fmt.Errorf("the blocked files have too many values, at %s", path)
			}
		}
		if err := s.ctx.Err(); err != nil {
			return err
		}
	}
	return nil
}

func isBinary(start []byte) bool {
	return bytes.ContainsRune(start, 0) && !utf8.Valid(start) && !bytes.HasPrefix(start, littleEndian) && !bytes.HasPrefix(start, bigEndian)
}

var littleEndian, bigEndian = []byte{0xff, 0xfe}, []byte{0xfe, 0xff}

// decode returns the text of a file, in UTF-8 or as Windows writes it.
func decode(content []byte) string {
	var order binary.ByteOrder
	switch {
	case bytes.HasPrefix(content, littleEndian):
		order = binary.LittleEndian
	case bytes.HasPrefix(content, bigEndian):
		order = binary.BigEndian
	case utf8.Valid(content):
		return strings.ReplaceAll(string(content), "\x00", "")
	default: // An old encoding, where each byte is a character.
		characters := make([]rune, len(content))
		for i, b := range content {
			characters[i] = rune(b)
		}
		return strings.ToValidUTF8(string(content), "\n") + "\n" + string(characters)
	}
	units := make([]uint16, 0, len(content)/2)
	for i := 2; i+1 < len(content); i += 2 {
		units = append(units, order.Uint16(content[i:]))
	}
	return string(utf16.Decode(units))
}
