package privacy

import (
	"encoding/json/v2"
	"html"
	"iter"
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// A file with a single long line must stay fast to read.
const (
	maxValue = 8 << 10
	maxLine  = 256
)

var (
	secretName = regexp.MustCompile(`(?i)[\w.-]*(?:pass|pwd|secret|token|key|credential|auth|private|salt|dsn|webhook|cert|_pw\b)[\w.-]*`)
	// passwordName is a name whose value is a secret even when it looks ordinary.
	passwordName = regexp.MustCompile(`(?i)pass(?:w|phrase|code|[_-]|$)|pwd|secret|_pw$`)
	// keyName is the name of a secret that a program made, or that looks like it.
	keyName   = regexp.MustCompile(`(?i)(?:key|token|salt|auth|credentials?)$`)
	loginName = regexp.MustCompile(`(?i)auth$`)
	// settingName is the last word of a name that is about a secret, and does not hold it.
	settingName = regexp.MustCompile(`(?:^|[_.-])(?i:url|uri|host|port|path|file|dir|ttl|expir\w*|timeout|seconds|minutes|days|at|id|name|region|type|algorithm|alg|hash|version|enabled|mode|provider|strategy|prefix|suffix|realm|length|size|limit|count|min|max|issuer|audience|endpoint)$|[a-z](?:Url|Uri|Host|Port|Path|File|Dir|Ttl|Expir\w*|Timeout|At|Id|Name|Type|Algorithm|Hash|Version|Enabled|Mode|Provider|Prefix|Length|Size|Limit|Count)$`)
	inAddress   = regexp.MustCompile(`://[^\s/:@"'<>]*:([^\s"'<>]+)@`)
	address     = regexp.MustCompile(`^(?:jdbc:)?[a-zA-Z][\w+.-]*://`)
	// between is what can separate a name from its value: a sign, the start of a block
	// of YAML or of a list, or another name, as in {"password": {"value": "..."}}. An
	// empty value must not lead to the next line, except in XML and after "<<EOT".
	between    = regexp.MustCompile(`^(?:>[ \t]*\r?\n\s*|["'` + "`" + `]?[ \t]*(?:=>|:=|[=:>,])?[ \t]*(?:<<[-~]?["']?\w+["']?[ \t]*\r?\n[ \t]*|[|>][-+]?[ \t]*\r?\n[ \t]+|[{\s]*["']?value["']?[ \t]*[:=][ \t]*|\r?\n[ \t]*-[ \t]+|\[\s*)?)`)
	separators = regexp.MustCompile("[\\s\"'`,;<>()\\[\\]{}\\\\]+")
	parts      = regexp.MustCompile(`[:=@/?&#]+`)
	words      = regexp.MustCompile(`[A-Za-z0-9]+`)
	// term is a word with a number that everyone uses.
	term        = regexp.MustCompile(`(?i)^(?:sha-?\d+|md5|base-?\d+|argon2|oauth2|pbkdf2|bcrypt2|u?int\d+|float\d+|utf-?\d+|[rhep]s\d{3}|ed25519|x509|x?chacha20|poly1305|pkcs\d+|secp\d+|aes-?\d+)`)
	placeholder = regexp.MustCompile(`(?i)^[a-z_. -]*(?:replace|change|your|example|placeholder|insert|dummy)[a-z_. -]*\d?$|^(?:password|secret|token|key)\d?$`)
	reference   = regexp.MustCompile(`^(?:\$[A-Z_][A-Z0-9_]*|\$[a-zA-Z_]+|\$\(.*|<.*|%[A-Z_]+%|%[a-z]|\{\w*\}|[*x.]+|#[0-9a-fA-F]{3,8})$|\$?\{\{|\$\{`)
	commitHash  = regexp.MustCompile(`^[0-9a-f]{40}$`)
	uuid        = regexp.MustCompile(`(?i)^[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)
)

func isPasswordName(name string) bool { return passwordName.MatchString(name) }
func isSettingName(name string) bool  { return settingName.MatchString(name) }

// isAssigned says if a line gives a value to a name, unlike a sentence in a comment.
func isAssigned(before, after string) bool {
	before = before[strings.LastIndexByte(before, '\n')+1:]
	before = strings.TrimSpace(before)
	return !strings.HasPrefix(before, "#") && !strings.HasPrefix(before, "//") || strings.HasPrefix(strings.TrimLeft(after, " "), "=")
}

// isReference recognizes the name of a value, such as $TOKEN or <token>.
func isReference(text string) bool { return reference.MatchString(text) }

// secretsOf returns the values of a blocked file that are worth hiding. Most of them
// are not: "production" or "3000" must stay in the messages. The names are the places
// that secretName finds.
func secretsOf(path, text string, named [][]int) iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, match := range named {
			name := text[match[0]:match[1]]
			if isSettingName(name) || !isAssigned(text[max(0, match[0]-maxLine):match[0]], text[match[1]:]) {
				continue
			}
			after := text[match[1]:min(len(text), match[1]+maxValue)]
			// "rg secret src/main.go" in the list of allowed commands gives no value.
			next := strings.TrimLeft(after, " \t")
			isWords := next != after && !strings.HasPrefix(next, "=") && !strings.HasPrefix(next, ":") && !strings.Contains(path, "netrc")
			for _, candidate := range valuesAfter(after) {
				if isWords && (!hasDigit(candidate) || strings.Contains(candidate, "/")) {
					continue
				}
				// As in BASIC_AUTH=user:password.
				if at := strings.IndexAny(candidate, ":/"); at > 0 && loginName.MatchString(name) && !address.MatchString(candidate) {
					if password := candidate[at+1:]; isBlockedSecret("password", password) && !yield(password) {
						return
					}
				}
				if isBlockedSecret(name, candidate) && !yield(candidate) {
					return
				}
			}
		}
		for _, match := range inAddress.FindAllStringSubmatch(text, -1) {
			if isBlockedSecret("password", match[1]) && !yield(match[1]) {
				return
			}
		}
		for _, candidate := range valuesWithoutName(path, text) {
			if isBlockedSecret("password", candidate) && !yield(candidate) {
				return
			}
		}
		if strings.EqualFold(filepath.Base(path), "config") && !strings.Contains(path, ".bundle") {
			return // The one of Git, where the long names are branches.
		}
		for _, token := range separators.Split(text, -1) {
			for _, part := range append(parts.Split(token, -1), token) {
				if isLongRandom(part) && !yield(part) {
					return
				}
			}
		}
	}
}

// valuesWithoutName reads the files where the place of a value says what it is.
func valuesWithoutName(path, text string) []string {
	var found []string
	switch file := strings.ToLower(filepath.Base(path)); {
	case file == ".pgpass":
		for line := range strings.Lines(text) {
			found = append(found, strings.TrimSpace(line[strings.LastIndexByte(line, ':')+1:]))
		}
	case strings.HasSuffix(file, ".csv"):
		for field := range strings.FieldsFuncSeq(text, func(r rune) bool { return r == ',' || r == '\n' }) {
			found = append(found, strings.Trim(strings.TrimSpace(field), `"`))
		}
	default: // Such as the password of a vault.
		if whole := strings.TrimSpace(text); !strings.ContainsFunc(whole, unicode.IsSpace) {
			found = append(found, whole)
		}
	}
	return found
}

// valuesAfter returns the ways to read the value that follows a name.
func valuesAfter(text string) []string {
	var found []string
	skipped := between.FindString(text)
	// A password can start with a sign that YAML or PHP would use.
	strict := strings.TrimLeft(strings.TrimLeft(text, quotes+" \t"), "=: \t")
	for _, start := range []string{strict, text[len(skipped):]} {
		line, _, _ := strings.Cut(start, "\n")
		line = strings.TrimSpace(line)
		if inside, ok := quoted(line); ok {
			found = append(found, inside, strings.Trim(inside, quotes))
		}
		// A value stops at a space, or at a sign when it is inside another text.
		word, _, _ := strings.Cut(line, " ")
		for from, cuts := 0, 0; cuts < 4; cuts++ {
			stop := strings.IndexAny(word[from:], "&,;<>)}]"+quotes)
			if stop < 0 {
				found = append(found, word)
				break
			}
			found = append(found, word[:from+stop])
			from += stop + 1
		}
		if len(word) <= maxLine {
			found = append(found, word, strings.TrimRight(word, ",;"))
		}
		if len(line) <= maxLine {
			withoutComment, _, _ := strings.Cut(line, " #")
			found = append(found, line, strings.TrimSpace(withoutComment), strings.TrimRight(line, ",;"))
		}
	}
	if strings.Contains(skipped, "[") { // The other values of a list.
		list, _, _ := strings.Cut(text[len(skipped):], "]")
		found = append(found, strings.FieldsFunc(list, func(r rune) bool { return unicode.IsSpace(r) || strings.ContainsRune(quotes+",", r) })...)
	}
	slices.Sort(found)
	return slices.Compact(found)
}

// quoted returns what is between the quotes at the start of a line.
func quoted(line string) (string, bool) {
	if line == "" || !strings.ContainsRune(quotes, rune(line[0])) {
		return "", false
	}
	for i := 1; i < len(line); i++ {
		switch {
		case line[i] == '\\' && line[0] == '"':
			i++
		case line[i] == line[0] && line[0] == '\'' && i+1 < len(line) && line[i+1] == '\'':
			i++ // YAML writes a quote twice.
		case line[i] == line[0]:
			return line[1:i], true
		}
	}
	return "", false
}

// isBlockedSecret says if a named value of a blocked file can be hidden. Hiding a
// password such as "postgres" would hide an ordinary word everywhere.
func isBlockedSecret(name, value string) bool {
	if len(value) < shortValue || isReference(value) || address.MatchString(value) || term.MatchString(value) || placeholder.MatchString(value) {
		return false
	}
	letters := !strings.ContainsFunc(value, func(r rune) bool { return !unicode.IsLetter(r) })
	digits := strings.Trim(value, "0123456789") == ""
	switch {
	case isRandom(value) || letters && len(value) >= longValue:
		return true
	case digits:
		return isPasswordName(name) || len(value) >= 10
	case !isPasswordName(name) && keyName.MatchString(name) && len(value) >= 12 && hasDigit(value) && !strings.ContainsAny(value, " /"):
		return true
	case !isPasswordName(name):
		return strings.ContainsAny(value, "!#$%^&*") && !strings.ContainsAny(value, " /")
	case letters: // "Postgres" is ordinary, and "kXqZvT" is not.
		return strings.ToLower(value[1:]) != value[1:] && strings.ToUpper(value) != value
	case strings.HasPrefix(value, "./") || strings.HasPrefix(value, "~/") || strings.HasPrefix(value, "/"):
		return false
	default: // Words together are a secret only when they are many.
		return len(value) >= 12 || strings.ContainsFunc(value, func(r rune) bool { return !unicode.IsLetter(r) && !strings.ContainsRune("-_. ", r) })
	}
}

// changes counts how many times a word goes from letters to digits, or back. It is how
// a random value differs from "oauth2" or "v2".
func changes(word string) int {
	if term.MatchString(word) {
		return 0
	}
	count := 0
	for i := 1; i < len(word); i++ {
		if (word[i] <= '9') != (word[i-1] <= '9') {
			count++
		}
	}
	return count
}

// isRandom recognizes the values that nobody would write by hand.
func isRandom(text string) bool {
	for _, word := range words.FindAllString(text, -1) {
		if count := changes(word); count >= 3 || count == 2 && len(word) >= 8 {
			return true
		}
	}
	return false
}

// isLongRandom is for the values without a name, so it is stricter.
func isLongRandom(text string) bool {
	if len(text) < 12 || commitHash.MatchString(text) || uuid.MatchString(text) || isReference(text) || strings.Contains(text, "://") {
		return false
	}
	size, total := 0, 0
	for _, word := range words.FindAllString(text, -1) {
		count := changes(word)
		if len(word) >= longValue && count >= 3 {
			return true
		}
		if size += len(word); count >= 2 {
			total += count
		}
	}
	return size >= 20 && total >= 6
}

// javaScript leaves some signs as they are in an address.
var javaScript = strings.NewReplacer("+", "%20", "%21", "!", "%27", "'", "%28", "(", "%29", ")", "%2A", "*")

// writings returns a value with the other forms that it can take.
func writings(text string) []string {
	forms := []string{text, html.UnescapeString(text), strings.ReplaceAll(text, "''", "'")}
	if strings.Contains(text, `\`) {
		var unescaped string
		if json.Unmarshal([]byte(`"`+text+`"`), &unescaped) == nil {
			forms = append(forms, unescaped)
		}
		forms = append(forms, strings.ReplaceAll(text, `\`, ""))
	}
	if strings.Contains(text, "$") { // In a shell, and in Docker Compose.
		forms = append(forms, strings.ReplaceAll(text, "$", `\$`), strings.ReplaceAll(text, "$", "$$"))
	}
	if strings.Contains(text, " ") {
		forms = append(forms, strings.ReplaceAll(text, " ", ""))
	}
	if decoded, err := url.PathUnescape(text); err == nil {
		forms = append(forms, decoded)
	}
	for _, form := range forms {
		query := url.QueryEscape(form)
		forms = append(forms, query, url.PathEscape(form), javaScript.Replace(query), html.EscapeString(form))
		if escaped, err := json.Marshal(form); err == nil {
			forms = append(forms, string(escaped[1:len(escaped)-1]))
		}
	}
	return forms
}
