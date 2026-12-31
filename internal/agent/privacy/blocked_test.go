package privacy

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// project makes folders, with the content of the project files in some of them.
func project(t *testing.T, folder string, files map[string]string) (root string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, folder), 0o700); err != nil {
		t.Fatal(err)
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(root, name, ProjectFile), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// added returns the rules that are not the default ones.
func added(t *testing.T, folder string) []string {
	t.Helper()
	blocked, err := ReadBlocked(folder)
	if err != nil {
		t.Fatal(err)
	}
	rules := blocked.Rules()
	defaults := 0
	for _, group := range Defaults() {
		for _, pattern := range group.Patterns {
			if !slices.Contains(rules, "Read(**/"+pattern+")") {
				t.Errorf("the default pattern %s is missing", pattern)
			}
			defaults++
		}
	}
	return rules[defaults:]
}

func TestThePatternsOfAProject(t *testing.T) {
	for name, test := range map[string]struct {
		folder string
		files  map[string]string
		want   []string
	}{
		"no file":             {"", nil, nil},
		"empty file":          {"", map[string]string{"": "\ufeff\n# a comment\r\n  \n"}, nil},
		"any depth":           {"", map[string]string{"": "*.sqlite\ncontracts/\r\n"}, []string{"**/*.sqlite", "**/contracts"}},
		"from the root":       {"", map[string]string{"": "/a.txt\nb/c.txt\n/d/\ne/**/f\n"}, []string{"./a.txt", "./b/c.txt", "./d", "./e/**/f"}},
		"special names":       {"", map[string]string{"": "/~/a\nmy file.txt\né?x\n"}, []string{"./~/a", "**/my file.txt", "**/\u00e9?x", "**/e\u0301?x"}},
		"a default one again": {"", map[string]string{"": ".env\n"}, nil},
		"file above":          {"app/web", map[string]string{"": "*.sqlite\n/app/web/a.txt\n/app/*/b/c\n/other/d\n/a.txt\n"}, []string{"**/*.sqlite", "./a.txt", "./b/c"}},
		"letter case":         {"app/web", map[string]string{"": "/APP/Web/Secret.txt\n"}, []string{"./Secret.txt"}},
		"blocked folder":      {"app/web", map[string]string{"": "/app\n"}, []string{"**"}},
		"blocked by a name":   {"app/web", map[string]string{"": "web/\n"}, []string{"**"}},
		"blocked by stars":    {"app/web", map[string]string{"": "/app/**\n"}, []string{"**"}},
		"stars in the middle": {"app/web", map[string]string{"": "/app/**/web/x\n"}, []string{"**/web/x", "./x"}},
		"several files":       {"app/web", map[string]string{"": "/app/web/a\n", "app": "/web/b\n", "app/web": "/c\n"}, []string{"./c", "./b", "./a"}},
		"file of a neighbour": {"app/web", map[string]string{"app": ""}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			got := added(t, filepath.Join(project(t, test.folder, test.files), test.folder))
			want := make([]string, len(test.want))
			for i, pattern := range test.want {
				want[i] = "Read(" + pattern + ")"
			}
			if !slices.Equal(got, want) {
				t.Errorf("rules = %q, want %q", got, want)
			}
		})
	}
}

func TestAFolderThatIsBlockedByDefault(t *testing.T) {
	for folder, want := range map[string]string{
		".ssh": "Read(**)", ".AWS/sso/cache": "Read(**)", ".config": "Read(./gcloud)", "a/.git/modules": "Read(./**/config)",
	} {
		root := project(t, folder, nil)
		blocked, err := ReadBlocked(filepath.Join(root, folder))
		if err != nil {
			t.Fatal(err)
		}
		if rules := blocked.Rules(); !slices.Contains(rules, want) && !slices.Contains(rules, strings.Replace(want, "./**", "**", 1)) {
			t.Errorf("rules in %s = %q, want %s", folder, rules, want)
		}
	}
}

func TestASymbolicLinkToAFolder(t *testing.T) {
	root := project(t, "app", map[string]string{"": "/app/a.txt\n"})
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(filepath.Join(root, "app"), link); err != nil {
		t.Skip(err)
	}
	if got := added(t, link); !slices.Equal(got, []string{"Read(./a.txt)"}) {
		t.Errorf("rules = %q, want the ones of the real folder", got)
	}
}

func TestAProjectFileThatIsNotUnderstood(t *testing.T) {
	for name, content := range map[string]string{
		"unblocks a file":      "ok\n!.env\n",
		"unblocks from here":   "ok\n/!.env\n",
		"unblocks below":       "ok\n/app/!.env\n",
		"looks like a comment": "ok\n/#notes#\n",
		"old wildcard":         "ok\n/db:*\n",
		"three stars":          "ok\n/app/***/a\n",
		"stars in a name":      "ok\n/a**\n",
		"space at the end":     "ok\n/contracts /\n",
		"space at the start":   "ok\n contracts/\n",
		"too many accents":     strings.Repeat("\u00e9/", 4000) + "a\n",
		"not in UTF-8":         "ok\n/priv\xe9/\n",
		"leaves the folder":    "ok\n../other\n",
		"dot":                  "ok\n./a\n",
		"no name":              "ok\n/\n",
		"bracket":              "ok\napp/[id]\n",
		"parenthesis":          "ok\na)\n",
		"braces":               "ok\n*.{a,b}\n",
		"backslash":            "ok\na\\b\n",
		"control character":    "ok\na\x00b\n",
		"too large":            strings.Repeat("a\n", maxProjectFile),
		"too large once read":  strings.Repeat("a\n", maxProjectFile/2+1),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ReadBlocked(project(t, "", map[string]string{"": content}))
			if err == nil || !strings.HasPrefix(name, "too") && !strings.Contains(err.Error(), "line 2") {
				t.Errorf("ReadBlocked() = %v, want an error about the line", err)
			}
		})
	}
	t.Run("folder", func(t *testing.T) {
		root := project(t, ProjectFile, nil)
		if _, err := ReadBlocked(root); err == nil {
			t.Error("ReadBlocked() = nil, want an error")
		}
	})
	t.Run("missing folder", func(t *testing.T) {
		if _, err := ReadBlocked(filepath.Join(t.TempDir(), "gone")); err == nil {
			t.Error("ReadBlocked() = nil, want an error")
		}
	})
}

func TestAPatternWithManyStarsIsFast(t *testing.T) {
	folder := strings.Repeat("a/", 60)
	root := project(t, folder, map[string]string{"": strings.Repeat("**/*/", 3000) + "x\n" + strings.Repeat("*a", 500) + "b\n"})
	start := time.Now()
	if _, err := ReadBlocked(filepath.Join(root, folder)); err != nil {
		t.Logf("refused: %v", err)
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("it took %v", took)
	}
}

// A repository can hold a file that was written to hang the program.
func TestAProjectFileThatNeverAnswers(t *testing.T) {
	finishes := func(t *testing.T, folder string, release func()) {
		t.Helper()
		done := make(chan struct{})
		go func() {
			_, _ = ReadBlocked(folder)
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Error("ReadBlocked() still waits after 2 seconds")
			release()
			<-done
		}
	}
	t.Run("named pipe", func(t *testing.T) {
		root := project(t, "", nil)
		file := filepath.Join(root, ProjectFile)
		if err := exec.CommandContext(t.Context(), "mkfifo", file).Run(); err != nil { //nolint:gosec // The path is a temporary one.
			t.Skip(err)
		}
		finishes(t, root, func() {
			writer, err := os.OpenFile(file, os.O_RDWR, 0) //nolint:gosec // The path is a temporary one.
			if err != nil {
				t.Fatal(err)
			}
			_ = writer.Close()
		})
	})
	// Git can store this link: /dev/stdin is the same thing.
	t.Run("link to an open file", func(t *testing.T) {
		reader, writer, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = reader.Close() }()
		defer func() { _ = writer.Close() }()
		target := fmt.Sprintf("/dev/fd/%d", reader.Fd())
		if _, err := os.Stat(target); err != nil {
			t.Skip(err)
		}
		root := project(t, "", nil)
		if err := os.Symlink(target, filepath.Join(root, ProjectFile)); err != nil {
			t.Skip(err)
		}
		finishes(t, root, func() { _ = writer.Close() })
	})
}

// The files of a repository are each under the limit, and are refused together.
func TestManyFullProjectFilesAreRefusedFast(t *testing.T) {
	const folders = 8
	files := map[string]string{}
	folder := ""
	for i := range folders {
		var b strings.Builder
		for j := 0; b.Len() < maxProjectFile-8; j++ {
			fmt.Fprintf(&b, "%c%x\n", 'g'+rune(i), j)
		}
		files[folder] = b.String()
		folder = filepath.Join(folder, "z")
	}
	root := project(t, folder, files)
	start := time.Now()
	_, err := ReadBlocked(filepath.Join(root, folder))
	took := time.Since(start)
	t.Logf("%v after %v", err, took)
	if err == nil {
		t.Error("ReadBlocked() = nil, want an error about the number of patterns")
	}
	if took > time.Second {
		t.Errorf("it took %v to refuse %d files of 16 KiB", took, folders)
	}
}

func TestASpecialProjectFile(t *testing.T) {
	for name, create := range map[string]func(t *testing.T, file string){
		"link to a missing file": func(t *testing.T, file string) {
			if err := os.Symlink("shared-ignore", file); err != nil {
				t.Skip(err)
			}
		},
		"link to itself": func(t *testing.T, file string) {
			if err := os.Symlink(ProjectFile, file); err != nil {
				t.Skip(err)
			}
		},
		"endless": func(t *testing.T, file string) {
			if _, err := os.Stat("/dev/zero"); err != nil {
				t.Skip(err)
			}
			if err := os.Symlink("/dev/zero", file); err != nil {
				t.Skip(err)
			}
		},
		"no permission": func(t *testing.T, file string) {
			if os.Geteuid() <= 0 {
				t.Skip("this user can read everything")
			}
			if err := os.WriteFile(file, []byte("a\n"), 0); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := project(t, "app", nil)
			create(t, filepath.Join(root, ProjectFile))
			if _, err := ReadBlocked(filepath.Join(root, "app")); err == nil {
				t.Error("ReadBlocked() = nil, want an error: the patterns are unknown")
			}
		})
	}
}

// macOS shows "é" as one or two characters, for the same folder.
func TestAFolderInAnotherUnicodeForm(t *testing.T) {
	for name, test := range map[string]struct{ onDisk, written string }{
		"composed pattern":   {"cafe\u0301", "caf\u00e9"},
		"decomposed pattern": {"caf\u00e9", "cafe\u0301"},
		"sharp s":            {"STRASSE", "stra\u00dfe"},
		"greek letter case":  {"ΦΑΚΕΛΟΣ", "φακελος"},
	} {
		t.Run(name, func(t *testing.T) {
			root := project(t, test.onDisk, map[string]string{"": "/" + test.written + "/contract.txt\n"})
			if _, err := os.Stat(filepath.Join(root, test.written)); err != nil {
				t.Skip("this disk sees two different folders")
			}
			if got := added(t, filepath.Join(root, test.onDisk)); len(got) == 0 {
				t.Errorf("no rule for contract.txt in %+q, blocked by %+q", test.onDisk, test.written)
			}
		})
	}
}

func TestASessionAtTheTopOfTheDisk(t *testing.T) {
	if _, err := os.Lstat("/" + ProjectFile); err == nil {
		t.Skip("this machine has its own file")
	}
	if got := added(t, "/"); len(got) != 0 {
		t.Errorf("rules = %q, want only the default ones", got)
	}
}

// ignored returns the paths that git ignores in a folder, whatever their letter case.
// The paths do not have to exist: the .gitignore files do.
func ignored(t *testing.T, root string, paths []string) map[string]bool {
	t.Helper()
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip(err)
	}
	run := func(input string, arguments ...string) []byte {
		command := exec.CommandContext(t.Context(), git, arguments...) //nolint:gosec // The arguments are the ones of the tests.
		command.Dir = root
		command.Env = append(command.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
			"GIT_DIR="+filepath.Join(root, ".git"), "GIT_WORK_TREE="+root)
		command.Stdin = strings.NewReader(input)
		output, err := command.Output()
		var exit *exec.ExitError
		if err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 1) { // 1 means that nothing is ignored.
			t.Fatalf("git %v: %v", arguments, err)
		}
		return output
	}
	run("", "init", "--quiet")
	output := run(strings.Join(paths, "\x00")+"\x00", "-c", "core.ignorecase=true", "check-ignore", "--no-index", "--stdin", "-z")
	found := map[string]bool{}
	for name := range bytes.SplitSeq(output, []byte{0}) {
		found[string(name)] = true
	}
	return found
}

// write creates a file and its folders.
func write(t *testing.T, content string, name ...string) {
	t.Helper()
	file := filepath.Join(name...)
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// asIgnoreFile writes the rules in the form of .gitignore, where "/x" is "./x".
func asIgnoreFile(rules []string) string {
	var b strings.Builder
	for _, rule := range rules {
		pattern := strings.TrimSuffix(strings.TrimPrefix(rule, "Read("), ")")
		b.WriteString(strings.TrimPrefix(pattern, ".") + "\n")
	}
	return b.String()
}

// Git is the reference for the meaning of the patterns.
func TestTheRulesOfASubfolderBlockAsMuchAsThePatterns(t *testing.T) {
	random := rand.New(rand.NewPCG(14, 14)) //nolint:gosec // The same cases each time.
	pick := func(values []string) string { return values[random.IntN(len(values))] }
	names := []string{"a", "b", "A", "ab", "a b", "~", "#a", "!b", "a,b", "a.b"}
	segments := []string{"a", "b", "A", "B", "ab", "*", "**", "**", "?", "a*", "*b", "?b", "a?b", "~", "*.b", "a,b"}
	pattern := func() string {
		var b strings.Builder
		b.WriteString(pick([]string{"", "", "/"}) + pick(segments))
		for range random.IntN(5) {
			b.WriteString("/" + pick(segments))
		}
		return b.String() + pick([]string{"", "", "/"})
	}
	type example struct {
		patterns, rules string
		folder, file    string
	}
	const count = 800
	above, sessions := t.TempDir(), t.TempDir()
	var examples []example
	var fromAbove, fromSession []string
	for i := range count {
		root := fmt.Sprintf("p%d", i)
		folder := ""
		for range random.IntN(4) {
			folder = filepath.Join(folder, pick(names))
		}
		if err := os.MkdirAll(filepath.Join(above, root, folder), 0o700); err != nil {
			t.Fatal(err)
		}
		written := ""
		for _, place := range slices.Compact([]string{"", strings.Split(folder, "/")[0]}) {
			var lines []string
			for len(lines) < 1+random.IntN(2) {
				lines = append(lines, pattern())
			}
			content := strings.Join(lines, "\n") + "\n"
			write(t, content, above, root, place, ProjectFile)
			write(t, content, above, root, place, ".gitignore")
			written += fmt.Sprintf("%q in %q ", lines, place)
		}
		blocked, err := ReadBlocked(filepath.Join(above, root, folder))
		if err != nil {
			t.Fatalf("%s: %v", written, err)
		}
		// The default rules match none of the names.
		rules := asIgnoreFile(blocked.Rules())
		write(t, rules, sessions, root, ".gitignore")
		for range 15 {
			file := pick(names)
			for range random.IntN(3) {
				file = filepath.Join(file, pick(names))
			}
			examples = append(examples, example{written, rules, folder, file})
			fromAbove = append(fromAbove, filepath.Join(root, folder, file))
			fromSession = append(fromSession, filepath.Join(root, file))
		}
	}
	want, got := ignored(t, above, fromAbove), ignored(t, sessions, fromSession)
	expected, failures := 0, 0
	for i, example := range examples {
		if !want[fromAbove[i]] {
			continue
		}
		expected++
		if got[fromSession[i]] {
			continue
		}
		if failures++; failures <= 5 {
			all := strings.Fields(example.rules)
			t.Errorf("patterns %s: %q is readable from %q, last rules %q", example.patterns, example.file, example.folder, all[max(0, len(all)-6):])
		}
	}
	t.Logf("%d of %d files must be blocked, %d are not", expected, len(examples), failures)
	if expected < len(examples)/10 {
		t.Error("too few files must be blocked: the test proves nothing")
	}
}

// readable says if a file stays readable from the folder, with git as the reference.
func readable(t *testing.T, folder, file string) bool {
	t.Helper()
	blocked, err := ReadBlocked(folder)
	if err != nil {
		t.Skipf("refused, which is safe: %v", err)
	}
	session := t.TempDir()
	write(t, asIgnoreFile(blocked.Rules()), session, ".gitignore")
	return !ignored(t, session, []string{file})[file]
}

// Each pattern is the exact name of the file, byte for byte.
func TestThePatternIsTheExactName(t *testing.T) {
	for name, test := range map[string]struct{ pattern, file string }{
		"folder composed, file decomposed": {"/caf\u00e9/re\u0301sume\u0301.txt", "caf\u00e9/re\u0301sume\u0301.txt"},
		"half composed vietnamese":         {"ti\u00ea\u0301ng.txt", "ti\u00ea\u0301ng.txt"},
		"compatibility kanji":              {"\ufa19.txt", "\ufa19.txt"},
	} {
		t.Run(name, func(t *testing.T) {
			reference := t.TempDir()
			write(t, test.pattern+"\n", reference, ".gitignore")
			if !ignored(t, reference, []string{test.file})[test.file] {
				t.Fatal("git does not block it either")
			}
			if readable(t, project(t, "", map[string]string{"": test.pattern + "\n"}), test.file) {
				t.Errorf("%+q is readable, with the pattern %+q", test.file, test.pattern)
			}
		})
	}
}

func TestWellKnownSecretFiles(t *testing.T) {
	root := project(t, "", nil)
	for _, file := range []string{
		"wp-config.php", "android/key.properties", "android/keystore.properties", ".gradle/gradle.properties", ".sentryclirc",
		".databrickscfg", "office.ovpn", "rclone.conf", ".vault_pass", "app.env.production", ".env-production", "k8s/secret.yaml",
		"secret.json", "bot_accessKeys.csv", "credentials.csv", "kaggle.json", ".gemini/oauth_creds.json",
	} {
		t.Run(file, func(t *testing.T) {
			if readable(t, root, file) {
				t.Errorf("%s is readable", file)
			}
		})
	}
}

func TestAddFolder(t *testing.T) {
	for inside, want := range map[string]string{
		filepath.Join("clients", "blue"): "Read(./clients/blue)",
		"a (b) [c]*":                     "Read(./a??b???c??)",
		"!#~":                            "Read(./??~)",
	} {
		var blocked Blocked
		if err := blocked.AddFolder(inside); err != nil || !slices.Equal(blocked.Rules(), []string{want}) {
			t.Errorf("AddFolder(%q) = %v, %q, want %s", inside, err, blocked.Rules(), want)
		}
	}
	var blocked Blocked
	if err := blocked.AddFolder("café"); err != nil || len(blocked.Rules()) != 2 {
		t.Errorf("an accent gives %v, %q, want its two forms", err, blocked.Rules())
	}
	if err := blocked.AddFolder(strings.Repeat("a", maxRules)); err == nil {
		t.Error("a list that is too long is accepted")
	}
}
