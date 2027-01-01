package privacy

import (
	"regexp"
	"slices"
	"strings"
)

// Format is a kind of secret that is recognized without knowing its value.
type Format struct {
	Title string
	find  func(text string) []span
}

// Formats returns the secrets that are always removed from a message.
func Formats() []Format { return formats }

var formats = []Format{
	{"Private keys", privateKeys},
	{"AGE keys", matches(`\bAGE-SECRET-KEY-1[A-Z0-9]{20,}`)},
	{"AWS", matches(`\b(?:AKIA|ASIA|ABIA|ACCA)[A-Z2-7]{16}\b`)},
	{"GitHub", matches(`\b(?:gh[pousr]_[A-Za-z0-9]{30,}|github_pat_\w{30,})`)},
	{"GitLab", matches(`\bgl(?:pat|dt|rt|cbt|ptt|ft|soat|agent|oas|rtr|imt|feed|ffct)-[\w.-]{20,}`)},
	{"Google", matches(`\b(?:AIza[\w-]{35}|GOCSPX-[\w-]{20,}|ya29\.[\w-]{20,})`)},
	{"OpenAI, Anthropic and compatible services", keep(matches(`\bsk-[\w-]{20,}`), hasDigit)},
	{"Groq, xAI, Perplexity, Replicate and Hugging Face", matches(`\b(?:gsk_|xai-|pplx-|r8_|hf_)[A-Za-z0-9]{30,}`)},
	{"Stripe", matches(`\b(?:[srp]k_(?:live|test)_[A-Za-z0-9]{10,}|whsec_[A-Za-z0-9+/=]{20,})`)},
	{"Slack", matches(`\b(?:xox[a-z]|xapp)-[\w.-]{10,}|https://hooks\.slack\.com/(?:services|workflows|triggers)/[\w/-]+`)},
	{"Discord", matches(`https://(?:\w+\.)?discord(?:app)?\.com/api/webhooks/\d+/[\w-]+`)},
	{"Telegram", matches(`\b\d{8,10}:AA[\w-]{33}`)},
	{"Twilio", matches(`\bSK[0-9a-f]{32}\b`)},
	{"SendGrid", matches(`\bSG\.[\w-]{16,}\.[\w-]{20,}`)},
	{"Resend", matches(`\bre_[A-Za-z0-9]{6,}_[A-Za-z0-9]{16,}`)},
	{"npm, PyPI and Docker Hub", matches(`\b(?:npm_[A-Za-z0-9]{36}|pypi-[\w-]{50,}|dckr_(?:pat|oat)_[\w-]{20,})`)},
	{"Supabase", matches(`\b(?:sb[pa]_[a-z0-9]{40}|sb_secret_[\w-]{20,})`)},
	{"DigitalOcean, Databricks, Grafana, Tailscale and Vault", matches(`\b(?:do[oprt]_v1_[a-f0-9]{64}|dapi[a-f0-9]{32}|gl(?:sa|c)_[\w+/=]{30,}|tskey-[\w-]{20,}|hv[sbr]\.[\w-]{20,})`)},
	{"Shopify, Linear, Figma, Notion, Postman and Sentry", matches(`\b(?:shp(?:at|ca|pa|ss)_[a-fA-F0-9]{32}|lin_(?:api|oauth)_[A-Za-z0-9]{32,}|figd_[\w-]{30,}|ntn_[A-Za-z0-9]{40,}|secret_[A-Za-z0-9]{40,}|PMAK-[a-f0-9-]{40,}|sntry[su]_[\w+/=.-]{40,})`)},
	{"JSON Web Tokens", matches(`\beyJ[\w-]{8,}\.[\w-]{8,}(?:\.[\w-]*){1,3}`)},
	{"`Authorization` headers", authorizations},
	{"Passwords in an address", keep(matches(`[a-zA-Z][\w+.-]*://[^\s/:@"'<>`+"`"+`]*:([^\s"'<>`+"`"+`]+)@`), isAddressPassword)},
	{"Values next to a name such as `password`, `secret`, `token` or `api_key`", namedValues},
}

// knownSecrets finds the secrets that have a known form.
func knownSecrets(text string) []span {
	// A line break written "\n" must not hide the start of a word.
	text = escapedBreak.ReplaceAllString(text, "  ")
	var found []span
	for _, format := range formats {
		found = append(found, format.find(text)...)
	}
	return found
}

var escapedBreak = regexp.MustCompile(`\\[nrt]`)

// matches finds a pattern. When it has a group, only the group is secret.
func matches(pattern string) func(string) []span {
	compiled := regexp.MustCompile(pattern)
	return func(text string) []span {
		var found []span
		for _, match := range compiled.FindAllStringSubmatchIndex(text, -1) {
			found = append(found, span{match[len(match)-2], match[len(match)-1]})
		}
		return found
	}
}

func keep(find func(string) []span, accepts func(string) bool) func(string) []span {
	return func(text string) []span {
		return slices.DeleteFunc(find(text), func(s span) bool { return !accepts(text[s.start:s.end]) })
	}
}

var (
	keyStart = regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY(?: BLOCK)?-----`)
	keyEnd   = regexp.MustCompile(`-----END [A-Z0-9 ]*PRIVATE KEY(?: BLOCK)?-----`)
	keyBody  = regexp.MustCompile(`^(?:[\s>|]*(?:(?:Proc-Type|DEK-Info|Version|Comment): [^\n]*|[A-Za-z0-9+/=]{16,}))*`)
)

// privateKeys finds the keys, even when their end was cut.
func privateKeys(text string) []span {
	var found []span
	for from := 0; ; {
		start := keyStart.FindStringIndex(text[from:])
		if start == nil {
			return found
		}
		end := from + start[1]
		if stop := keyEnd.FindStringIndex(text[end:]); stop != nil {
			end += stop[1]
		} else {
			// Without any other end, each key is read once.
			for _, start := range keyStart.FindAllStringIndex(text[from:], -1) {
				body := keyBody.FindStringIndex(text[from+start[1]:])
				found = append(found, span{from + start[0], from + start[1] + body[1]})
			}
			return found
		}
		found = append(found, span{from + start[0], end})
		from = end
	}
}

var (
	header = matches(`(?i)\bauthorization\\?["'` + "`" + `]?\s*[:=]\s*["'` + "`" + `]?\w+\s+([\w.~+/=-]{8,})`)
	scheme = matches(`(?i)\b(?:bearer|basic)\s+([\w.~+/=-]{16,})`)
)

func authorizations(text string) []span {
	isCredential := func(value string) bool {
		return !isCode(value) && (isRandom(value) || !strings.ContainsAny(value, "-_.") && irregular.MatchString(value))
	}
	return keep(func(text string) []span { return append(header(text), scheme(text)...) }, isCredential)(text)
}

// irregular is what Base64 looks like when it has no digit.
var irregular = regexp.MustCompile(`(?:[a-z][A-Z].*){3}`)

func hasDigit(text string) bool { return strings.ContainsAny(text, "0123456789") }

// isAddressPassword refuses what is not a password in "http://localhost:80/@name", and
// the examples.
func isAddressPassword(text string) bool {
	port := strings.TrimLeft(text, "0123456789")
	return (port == text || !strings.ContainsAny(port[:min(1, len(port))], "/?#")) && !isReference(text) &&
		!strings.EqualFold(text, "password") && !strings.EqualFold(text, "pass")
}

const quotes = "\"'`"

var assignment = regexp.MustCompile(`(?i)([\w.-]*(?:password|passwd|passphrase|pwd|secret|token|credential|(?:api|access|private|account|encryption|signing)[ _-]?key)[\w-]*)` +
	`(?:["'*` + "`" + `\\\])]*[ \t]*(?:=>|:=|==?|:|\bis\b:?|\||>)[ \t]*|[ \t]+)[*` + "`" + `\\]*`)

// namedValues finds the values written next to the name of a secret.
func namedValues(text string) []span {
	var found []span
	stop := 0
	for _, match := range assignment.FindAllStringSubmatchIndex(text, -1) {
		name, separator, start := text[match[2]:match[3]], text[match[3]:match[1]], match[1]
		if strings.TrimSpace(separator) == "" && !strings.HasPrefix(name, "--") {
			continue // Two words of a sentence.
		}
		before := text[max(0, match[0]-maxLine):match[0]]
		if strings.Contains(before[strings.LastIndexAny(before, " \n")+1:], "arn:") {
			continue // The address of a secret at AWS.
		}
		ends := quotes + " \t\r\n,;<>|"
		isQuoted := start < len(text) && strings.ContainsRune(quotes, rune(text[start]))
		end := stop
		if isQuoted {
			ends = text[start:start+1] + "\n"
			start++
		}
		// The names of a long word all have the same end, which is read once. The end of a
		// quote is only the one of its own name: others can be inside.
		if isQuoted || stop <= start {
			if end = strings.IndexAny(text[start:], ends); end < 0 {
				end = len(text)
			} else {
				end += start
			}
			if !isQuoted {
				stop = end
			}
		}
		value := text[start:end]
		if next := parameter.FindStringIndex(value[:min(len(value), maxLine)]); next != nil {
			value = value[:next[0]]
		}
		value = strings.TrimRight(value, `)]}.:\*_`)
		if isNamedSecret(name, separator, value[:min(len(value), maxLine)], isQuoted) {
			found = append(found, span{start, start + len(value)})
		}
	}
	return found
}

// parameter is the next value in an address, as in "?token=a&page=b".
var parameter = regexp.MustCompile(`&[\w.-]+=`)

// isNamedSecret says if a value is a secret, and not code or an ordinary word. A wrong
// answer hides a part of an ordinary message.
func isNamedSecret(name, separator, value string, isQuoted bool) bool {
	if len(value) < shortValue || isSettingName(name) || isReference(value) || address.MatchString(value) || placeholder.MatchString(value) ||
		strings.ContainsAny(value, " \t") {
		return false
	}
	isVariable := separator == "=" && strings.ToUpper(name) == name // As in a file of variables.
	// Code is rarely there, and a password such as "Blue.Sky2024" can be.
	if (isQuoted || isVariable) && isPasswordName(name) && hasDigit(value) && !term.MatchString(value) && chosen.MatchString(value) {
		return true
	}
	if isCode(value) {
		return false
	}
	if isRandom(value) {
		return true
	}
	if isVariable {
		return isBlockedSecret(name, value)
	}
	return isPasswordName(name) && !term.MatchString(value) && simplePassword.MatchString(value)
}

// isCode recognizes "client.token" and "read(name)".
func isCode(value string) bool { return code.MatchString(value) && !isLongRandom(value) }

var (
	code = regexp.MustCompile(`^&?[A-Za-z_$][\w$]*(?:[?!]?\.[A-Za-z_$]|\((?:[^0-9]|$))`)
	// chosen is words that start with a capital letter, or that contain a sign.
	chosen = regexp.MustCompile(`^(?:[A-Z][\w.!?@#$%^&*+-]*[a-z][\w.!?@#$%^&*+-]*|[\w.-]+[!#%^*+@][\w.!#%^*+@-]*)$`)
	// simplePassword is a number, a word with a number, or a sign inside a word.
	simplePassword = regexp.MustCompile(`^(?:\d+|[A-Za-z]+\d+[!?@#$%^&*+]*|[^/\\.]*\w[!?@#$%^&+*]\w[^/\\]*)$`)
)
