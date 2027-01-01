// Package privacy keeps the secrets of a machine on it.
//
// Its errors can contain paths: they are for the logs of this machine only.
package privacy

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

// ProjectFile is where a project adds its own patterns.
const ProjectFile = ".mikoshiignore"

const (
	maxProjectFile = 16 << 10
	// maxRules is less than what every system accepts for a command.
	maxRules = 24 << 10
	// maxForms allows six folders with accents in one pattern.
	maxForms = 64
)

// Group is a kind of files that no copy of a session may read.
type Group struct {
	Title string
	// Patterns match at any depth.
	Patterns []string
}

// Defaults lists the files that are always blocked. The page of the docs is generated
// from it.
func Defaults() []Group {
	return []Group{
		{"Environment", []string{".env", ".env*", "*.env", "*.env.*", ".dev.vars", ".dev.vars.*", "local.settings.json"}},
		{"Private keys", []string{
			"*.pem", "*.key", "*.p8", "*.p12", "*.pkcs12", "*.pfx", "*.ppk", "*.jks", "*.keystore", "*.kdb", "*.kdbx",
			"id_rsa*", "id_dsa*", "id_ecdsa*", "id_ed25519*", ".ssh", ".gnupg", "*.ovpn",
			"key.properties", "keystore.properties",
		}},
		{"Cloud and infrastructure", []string{
			".aws", "*accessKeys.csv", "rootkey.csv", ".azure", ".config/gcloud", "application_default_credentials.json", "*service-account*.json",
			"*service_account*.json", "*serviceaccount*.json", "*firebase-adminsdk*.json", "client_secret*.json",
			".kube", "kubeconfig", "kubeconfig.yaml", "kubeconfig.yml", "*.kubeconfig", ".docker/config.json", ".dockercfg",
			".s3cfg", ".boto", "*.tfstate", "*.tfstate.*", "*.tfvars", "*.tfvars.json", ".terraformrc", "terraform.rc",
			"credentials.tfrc.json", ".vault-token", ".vault_pass*", ".databrickscfg", "rclone.conf",
		}},
		{"Package managers", []string{
			".npmrc", ".yarnrc", ".yarnrc.yml", ".pypirc", "pip.conf", ".gem/credentials", ".bundle/config",
			".cargo/credentials", ".cargo/credentials.toml", ".m2/settings.xml", "nuget.config", ".composer/auth.json",
			".gradle/gradle.properties",
		}},
		{"Accounts and passwords", []string{
			".netrc", "_netrc", ".git-credentials", ".git/**/config", ".config/git/credentials", ".config/gh", ".htpasswd",
			".pgpass", ".my.cnf", "credentials.json", "credentials.yml", "credentials.yaml", "credentials.toml",
			"credentials.csv", "secret.json", "secret.yml", "secret.yaml", "secrets.json", "secrets.yml", "secrets.yaml", "secrets.toml", "wp-config.php",
			".sentryclirc", "kaggle.json",
		}},
		{"Agents", []string{
			".credentials.json", ".claude.json", ".claude/settings.local.json", ".codex/auth.json", ".gemini/oauth_creds.json",
			".mcp.json", ".mikoshi",
		}},
	}
}

// Blocked is what a copy of a session in one folder may not read.
type Blocked struct {
	// rules are patterns relative to the folder, in the form that the permissions of
	// Claude Code expect.
	rules []string
	size  int
}

var errTooMany = fmt.Errorf("the %s files have too many patterns", ProjectFile)

// ReadBlocked returns the default patterns, with the ones of the project files in a
// folder and above it. A project file that is not understood is an error, because
// ignoring it would show what it hides.
func ReadBlocked(folder string) (Blocked, error) {
	folder, err := filepath.EvalSymlinks(folder)
	if err != nil {
		return Blocked{}, err
	}
	if !filepath.IsAbs(folder) {
		return Blocked{}, fmt.Errorf("%s is not an absolute path", folder)
	}
	var blocked Blocked
	seen := map[string]bool{}
	for _, group := range Defaults() {
		for _, pattern := range group.Patterns {
			// The whole path counts, so nothing is readable in a folder such as ~/.ssh.
			blocked.add(seen, "**/"+pattern, split(folder))
		}
	}
	for above, below := folder, []string(nil); ; {
		patterns, err := readProjectFile(filepath.Join(above, ProjectFile))
		if err != nil {
			return Blocked{}, err
		}
		for _, pattern := range patterns {
			blocked.add(seen, pattern, below)
			if blocked.size > maxRules {
				return Blocked{}, errTooMany
			}
		}
		parent := filepath.Dir(above)
		if parent == above {
			return blocked, nil
		}
		above, below = parent, append([]string{filepath.Base(above)}, below...)
	}
}

// AddFolder also blocks a folder inside the one of the session, from its relative path.
func (b *Blocked) AddFolder(inside string) error {
	segments := []string{"."}
	for _, segment := range split(inside) {
		segments = append(segments, strings.Map(func(r rune) rune {
			// A pattern would read these characters in another way.
			if r == utf8.RuneError || strings.ContainsRune(`\[](){}:*!#`, r) || unicode.IsControl(r) || unicode.IsSpace(r) {
				return '?'
			}
			return r
		}, segment))
	}
	written := forms(segments)
	for _, form := range written {
		rule := "Read(" + form + ")"
		b.rules = append(b.rules, rule)
		b.size += len(rule) + len(`"",`)
	}
	if written == nil || b.size > maxRules {
		return fmt.Errorf("the folder %q cannot be blocked: there are too many patterns", inside)
	}
	return nil
}

// add keeps what is left of a pattern once the path that leads to the folder is
// removed from it.
func (b *Blocked) add(seen map[string]bool, pattern string, below []string) {
	for _, left := range remainders(names(split(pattern)), names(below)) {
		segments := make([]string, len(left))
		for i, segment := range left {
			segments[i] = segment.text
		}
		switch {
		case len(left) == 0: // The folder itself is blocked.
			segments = []string{"**"}
		case left[0].text != "**":
			segments = append([]string{"."}, segments...) // Otherwise, "~" would be the home folder.
		}
		written := forms(segments)
		if written == nil {
			b.size = maxRules + 1
			return
		}
		for _, form := range written {
			rule := "Read(" + form + ")"
			if !seen[rule] {
				seen[rule] = true
				b.rules = append(b.rules, rule)
				b.size += len(rule) + len(`"",`)
			}
		}
	}
}

// forms returns the ways to write a path: the same accent can be one character or two,
// and each folder of a disk can use its own way. Claude Code sees different names.
// It returns nothing when there are too many.
func forms(segments []string) []string {
	var paths []string
	for i, segment := range segments {
		ways := []string{segment}
		for _, form := range []norm.Form{norm.NFC, norm.NFD} {
			if way := form.String(segment); !slices.Contains(ways, way) {
				ways = append(ways, way)
			}
		}
		if i == 0 {
			paths = ways
			continue
		}
		if len(paths)*len(ways) > maxForms {
			return nil
		}
		longer := make([]string, 0, len(paths)*len(ways))
		for _, start := range paths {
			for _, way := range ways {
				longer = append(longer, start+"/"+way)
			}
		}
		paths = longer
	}
	return paths
}

// Rules returns the rules that refuse these files. A rule also covers what is under
// the folders that it matches.
func (b Blocked) Rules() []string { return b.rules }

// remainders matches the start of a pattern with a whole path, and returns every way
// to continue. An empty one means that the pattern matches the path or a folder above
// it.
func remainders(pattern, below []name) [][]name {
	// Each position is what is left of the pattern. Following all of them at once stays
	// fast, whatever the pattern.
	positions := make([]bool, len(pattern)+1)
	reach := func(positions []bool, i int) {
		for positions[i] = true; i < len(pattern) && pattern[i].text == "**"; i++ {
			positions[i+1] = true // It can cover no folder.
		}
	}
	reach(positions, 0)
	for _, folder := range below {
		if positions[len(pattern)] {
			break
		}
		next := make([]bool, len(pattern)+1)
		for i, segment := range pattern {
			if !positions[i] {
				continue
			}
			if segment.text == "**" {
				reach(next, i)
				continue
			}
			if segment.matches(folder) {
				reach(next, i+1)
			}
		}
		positions = next
	}
	if positions[len(pattern)] {
		return [][]name{nil}
	}
	var left [][]name
	for i := range pattern {
		// What follows a "**" is already covered by it.
		if positions[i] && (i == 0 || pattern[i-1].text != "**" || !positions[i-1]) {
			left = append(left, pattern[i:])
		}
	}
	return left
}

// name is a part of a path or of a pattern. The other fields compare it as the disks of
// most laptops do, without the letter case and the form of the accents.
type name struct {
	text, lower, folded string
}

func newName(text string) name {
	composed := norm.NFC.String(text)
	return name{text, strings.ToLower(composed), cases.Fold().String(composed)}
}

// matches says if a name is the one of a pattern, which was checked when it was read.
func (pattern name) matches(other name) bool {
	if matched, _ := path.Match(pattern.lower, other.lower); matched {
		return true
	}
	if pattern.lower == pattern.folded && other.lower == other.folded {
		return false
	}
	matched, _ := path.Match(pattern.folded, other.folded)
	return matched
}

func names(texts []string) []name {
	names := make([]name, len(texts))
	for i, text := range texts {
		names[i] = newName(text)
	}
	return names
}

func split(path string) []string {
	return strings.FieldsFunc(filepath.ToSlash(path), func(r rune) bool { return r == '/' })
}

// readProjectFile returns the patterns of a file, or none when it does not exist.
func readProjectFile(name string) ([]string, error) {
	if _, err := os.Lstat(name); errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	// A link that leads nowhere is an error. Opening a pipe could wait forever.
	if info, err := os.Stat(name); err != nil {
		return nil, err
	} else if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a file", name)
	}
	file, err := os.Open(name) //nolint:gosec // The name is fixed, in a folder that a session uses.
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	content, err := io.ReadAll(io.LimitReader(file, maxProjectFile+1))
	if err != nil {
		return nil, err
	}
	if len(content) > maxProjectFile {
		return nil, fmt.Errorf("%s is over %d KiB", name, maxProjectFile>>10)
	}
	var patterns []string
	number := 0
	for line := range strings.Lines(strings.TrimPrefix(string(content), "\ufeff")) {
		number++
		line = strings.TrimRight(line, " \t\r\n")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		pattern, err := parsePattern(line)
		if err != nil {
			return nil, fmt.Errorf("%s, line %d: %w", name, number, err)
		}
		patterns = append(patterns, pattern)
	}
	return patterns, nil
}

// parsePattern reads a line in the form of .gitignore. A pattern without a slash
// matches at any depth, and the others start from the folder of the file.
//
// It refuses everything that Claude Code or .gitignore could read in another way. A
// "!" even unblocks a file when it comes after "./".
func parsePattern(line string) (string, error) {
	if !utf8.ValidString(line) {
		return "", errors.New("the file must be in UTF-8")
	}
	if strings.ContainsAny(line, `\[](){}:`) || strings.ContainsFunc(line, unicode.IsControl) {
		return "", errors.New(`the characters \ [ ] ( ) { } : are not supported: write ? instead`)
	}
	segments := split(line)
	if len(segments) == 0 {
		return "", errors.New("a pattern must name a file or a folder")
	}
	for _, segment := range segments {
		switch {
		case segment == "." || segment == "..":
			return "", errors.New("a pattern must be a path inside the folder of the file")
		case strings.HasPrefix(segment, "!"):
			return "", errors.New(`a pattern cannot unblock a file: write ? instead of a name that starts with "!"`)
		case strings.HasPrefix(segment, "#"):
			return "", errors.New(`write ? instead of a name that starts with "#"`)
		case strings.TrimSpace(segment) != segment:
			return "", errors.New("write ? instead of a space at the start or the end of a name")
		case strings.Contains(segment, "**") && segment != "**":
			return "", errors.New("** must be alone between two slashes")
		}
	}
	pattern := strings.Join(segments, "/")
	if !strings.Contains(strings.TrimSuffix(line, "/"), "/") {
		pattern = "**/" + pattern
	}
	return pattern, nil
}
