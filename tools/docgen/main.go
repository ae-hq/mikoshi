// Command docgen writes the files that are generated from the code: the
// reference pages of the docs, their contributing guide and .env.example. Run it with "make generate".
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"uuid"

	"github.com/madaagain/mikoshi/internal/agent/privacy"
	"github.com/madaagain/mikoshi/internal/cli"
	"github.com/madaagain/mikoshi/internal/config"
	"github.com/madaagain/mikoshi/internal/protocol"
	"github.com/madaagain/mikoshi/internal/server"
)

const (
	referenceDir     = "docs/content/reference"
	contributingPage = "docs/content/contributing/index.md"
	repository       = "https://github.com/madaagain/mikoshi"
	filePerm         = 0o600
)

var (
	exampleID    = uuid.MustParse("0197a3c2-8d40-7f16-b7c5-2e9f4a6b8d03")
	title        = regexp.MustCompile(`\A# .*\n+`)
	relativeLink = regexp.MustCompile(`\]\(([\w/.-]+)\)`)
)

func main() {
	api, err := apiPage(server.Routes())
	if err != nil {
		log.Fatal(err)
	}
	messages, err := protocolPage(protocol.Definitions(), protocol.States(), protocol.Codes())
	if err != nil {
		log.Fatal(err)
	}
	guide, err := os.ReadFile("CONTRIBUTING.md")
	if err != nil {
		log.Fatal(err)
	}
	files := map[string]string{
		contributingPage:                                contributing(string(guide)),
		filepath.Join(referenceDir, "cli.md"):           cliPage(cli.Commands()),
		filepath.Join(referenceDir, "api.md"):           api,
		filepath.Join(referenceDir, "environment.md"):   environmentPage(config.Variables()),
		filepath.Join(referenceDir, "protocol.md"):      messages,
		filepath.Join(referenceDir, "blocked-files.md"): blockedFilesPage(privacy.Defaults()),
		filepath.Join(referenceDir, "secret-filter.md"): secretFilterPage(privacy.Formats()),
		".env.example": envExample(config.Variables()),
	}
	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), filePerm); err != nil {
			log.Fatal(err)
		}
	}
}

func header(title, description, source string) string {
	return fmt.Sprintf("---\ntitle: %s\ndescription: %s\neditUrl: false\n---\n\n"+
		"<!-- Generated from %s by \"make generate\". Do not edit. -->\n",
		title, description, source)
}

// contributing turns the guide that GitHub shows into a page of the docs, where
// the links to other files of the repository have to be absolute.
func contributing(guide string) string {
	body := title.ReplaceAllLiteralString(guide, "")
	body = relativeLink.ReplaceAllString(body, "]("+repository+"/blob/develop/$1)")
	return "---\ntitle: Contributing guide\n" +
		"description: From a fresh clone to a merged pull request.\n" +
		"editUrl: " + repository + "/edit/develop/CONTRIBUTING.md\n---\n\n" +
		"<!-- Generated from CONTRIBUTING.md by \"make generate\". Do not edit. -->\n\n" + body
}

func cliPage(commands []cli.Command) string {
	var b strings.Builder
	b.WriteString(header("CLI commands", "Every command of the mikoshi binary.", "internal/cli"))
	for _, command := range commands {
		usage := strings.TrimSpace(command.Name + " " + command.Arguments)
		fmt.Fprintf(&b, "\n## mikoshi %s\n\n%s\n\n```sh\nmikoshi %s\n```\n", command.Name, command.Description, usage)
	}
	b.WriteString("\n## Exit codes\n\nA command that succeeds returns 0. Otherwise, it prints what to do next and returns:\n\n| Code | Meaning |\n| --- | --- |\n")
	for _, code := range cli.ExitCodes() {
		fmt.Fprintf(&b, "| %d | %s |\n", code.Code, code.Description)
	}
	return b.String()
}

func apiPage(routes []server.Route) (string, error) {
	var b strings.Builder
	b.WriteString(header("HTTP API", "Every HTTP endpoint of the Mikoshi server.", "internal/server"))
	for _, route := range routes {
		fmt.Fprintf(&b, "\n## %s %s\n\n%s\n", route.Method, route.Path, route.Summary)
		if route.Details != "" {
			fmt.Fprintf(&b, "\n%s\n", route.Details)
		}
		if route.Response == nil {
			continue
		}
		example, err := json.MarshalIndent(route.Response, "", "  ")
		if err != nil {
			return "", fmt.Errorf("example response of %s: %w", route.Path, err)
		}
		fmt.Fprintf(&b, "\nExample response:\n\n```json\n%s\n```\n", example)
	}
	return b.String(), nil
}

func protocolPage(definitions []protocol.Definition, states []protocol.StateDescription, codes []protocol.CodeDescription) (string, error) {
	var b strings.Builder
	b.WriteString(header("Protocol", "Every message between the server and the local program.", "internal/protocol"))
	fmt.Fprintf(&b, `
The server and the local program talk with these messages, over the connection of
[GET /api/connect](../api/#get-apiconnect). The server handles all of
them. The local program answers the questions it receives, but no command asks one
yet, its copies never ask for a `+"`detail`"+`, and it sends no `+"`status`"+`.

## Format

Every message is a JSON object with four required fields:

| Field | Description |
| --- | --- |
| `+"`version`"+` | Version of the protocol, now %d. |
| `+"`type`"+` | One of the types below. |
| `+"`id`"+` | Unique ID of the message, a UUID. A message sent again keeps its ID, so the receiver can recognize it. |
| `+"`body`"+` | An object whose fields depend on the type. |

A message is at most %d KiB. Unknown fields are ignored.

## Versions

Both sides must use the same version. The receiver must answer any other one with
the %s error and close the connection. The side with the lower
version has to be updated. An `+"`error`"+` is read whatever its version, so each side
can always know why it was refused.

## Delivery

The server stores every `+"`question`, `detail` and `update`"+` before it confirms it
with an `+"`ack`"+`. A sender that gets no `+"`ack`"+` sends the same message again, with
the same ID: it is stored once, and confirmed again.

The server then delivers the message:

- It waits for the machine of the recipient to be online. A question or a detail
  waits for as long as the question is open, and an answer waits without a limit.
- Messages leave in order and one at a time. The next one leaves once the machine
  confirmed the previous one with an `+"`ack`"+`.
- A message without an `+"`ack`"+` is sent again on the next connection. The machine
  must recognize its ID, confirm it again, and do nothing else.
- An `+"`error`"+` about a message counts as an `+"`ack`"+`, so that a message the machine
  cannot read does not block the others.

A person can have several machines, but only one of them answers a question. It
goes to the last one that connected, and the first one that confirms it keeps it.
What follows goes to the same machine, and an answer from another one is refused.
The answers go to the machine that asked.

A question that nobody answers in time, as set by
[MIKOSHI_QUESTION_EXPIRY](../environment/), becomes `+"`failed`"+`. The one who asked
receives this as an `+"`update`"+`. The time counts from the moment the question is
stored, whatever its state since then. The machine that was answering is not told:
its answer is refused with `+"`refused_state`"+`. The same happens after a
cancellation, if the machine never confirmed the question.
`, protocol.Version, protocol.MaxSize/1024, "`"+protocol.CodeUnsupportedVersion+"`")

	for _, definition := range definitions {
		data, err := protocol.Encode(protocol.Message{ID: exampleID, Body: definition.Example})
		if err != nil {
			return "", err
		}
		var example bytes.Buffer
		if err := json.Indent(&example, data, "", "  "); err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "\n## %s\n\n%s\n\nSent by: %s.\n\n| Field | Required | Description |\n| --- | --- | --- |\n",
			definition.Type, definition.Summary, strings.ToLower(definition.Sender))
		writeFields(&b, "", reflect.TypeOf(definition.Example))
		fmt.Fprintf(&b, "\n```json\n%s\n```\n", &example)
	}

	b.WriteString(`
## States of a question

Every question ends in a final state, which never changes. The server must refuse
a change that is not in this table.

| State | Meaning | Comes after | Final |
| --- | --- | --- | --- |
`)
	for _, state := range states {
		from := make([]string, len(state.From))
		for i, previous := range state.From {
			from[i] = "`" + string(previous) + "`"
		}
		final := "No"
		if state.State.Final() {
			final = "Yes"
		}
		fmt.Fprintf(&b, "| `%s` | %s | %s | %s |\n", state.State, state.Description, strings.Join(from, ", "), final)
	}

	b.WriteString("\n## Error codes\n\n| Code | Meaning |\n| --- | --- |\n")
	for _, code := range codes {
		fmt.Fprintf(&b, "| `%s` | %s |\n", code.Code, code.Description)
	}
	return b.String(), nil
}

// writeFields documents the fields of a message from their tags.
func writeFields(b *strings.Builder, prefix string, fields reflect.Type) {
	for i := range fields.NumField() {
		field := fields.Field(i)
		name, options, _ := strings.Cut(field.Tag.Get("json"), ",")
		required := "Yes"
		if options == "omitzero" {
			required = "No"
		}
		fmt.Fprintf(b, "| `%s%s` | %s | %s |\n", prefix, name, required, field.Tag.Get("doc"))
		switch field.Type.Kind() {
		case reflect.Pointer:
			writeFields(b, prefix+name+".", field.Type.Elem())
		case reflect.Slice:
			writeFields(b, prefix+name+"[].", field.Type.Elem())
		}
	}
}

func blockedFilesPage(groups []privacy.Group) string {
	var b strings.Builder
	b.WriteString(header("Blocked files", "What a copy of a session can never read, and how to add your own files.", "internal/agent/privacy"))
	b.WriteString(`
A copy of a session only reads the folder of that session. In this folder, the files
below stay blocked, whatever the question says. Claude Code applies these rules
itself, to its Read, Grep and Glob tools. They are not instructions that a question
could change.

## Always blocked

A name matches at any depth and in any letter case. When it is the name of a folder,
everything in it is blocked. A ` + "`*`" + ` stands for any part of a name, and a ` + "`**`" + ` for any
number of folders.

| Kind | Files |
| --- | --- |
`)
	for _, group := range groups {
		fmt.Fprintf(&b, "| %s | `%s` |\n", group.Title, strings.Join(group.Patterns, "`, `"))
	}
	fmt.Fprintf(&b, `
An example without any secret, such as `+"`.env.example`"+`, is blocked too.

A symbolic link that leads to a blocked file or out of the folder is refused, and so
is a path that leaves the folder with `+"`..`"+`.

## Add your own files

Write a `+"`%[1]s`"+` file at the root of the project, with one pattern per line:

`+"```text"+`
# Contracts with the banks
contracts/
/config/production.yml
*.sqlite
`+"```"+`

- A pattern without a slash, or with only one at its end, matches at any depth. The
  others start from the folder of the file. Claude Code may also block the same name
  deeper in the project when a pattern is a single name, such as `+"`/contracts`"+`.
- Blocking a folder blocks everything in it.
- Only `+"`*`, `**` and `?`"+` are special, and `+"`**`"+` must be alone between two slashes. Write
  `+"`?`"+` in place of a bracket, a brace, a parenthesis, a colon or a backslash.
- Nothing can unblock a file: a name that starts with `+"`!`"+` is an error.
- The file must be a text in UTF-8, of 16 KiB at most.
- The files in the folder of the session and in all the folders above it count. One in a
  subfolder does not.

When a line is not understood, no copy starts, because ignoring it would show the
files that it hides.

## What this does not protect

- **What the session has already read.** A copy knows everything its session knows. If
  the session has read a blocked file, the copy can repeat it without opening
  anything. The [filter of secrets](../secret-filter/) exists for this.
- **A secret in another file**, such as a key written in the code.
- **The same content under another name**: a copy of a blocked file, a hard link to it,
  or an ordinary file that a blocked link such as `+"`.env`"+` leads to.
`, privacy.ProjectFile)
	return b.String()
}

func secretFilterPage(formats []privacy.Format) string {
	var b strings.Builder
	b.WriteString(header("Secret filter", "What the filter removes from a message, and what it cannot catch.", "internal/agent/privacy"))
	fmt.Fprintf(&b, `
A session knows everything it has read, secrets included, and its copy can repeat
them. The filter replaces the secrets of a text with `+"`%s`"+`. It runs on the
machine, on each question and each answer, before the text leaves it.

When the filter fails, for example because a blocked file is too large to be read, the
text is not sent at all.

## Known forms

These are removed wherever they come from:

`, privacy.Marker)
	for _, format := range formats {
		fmt.Fprintf(&b, "- %s\n", format.Title)
	}
	b.WriteString(`
Commit hashes and UUIDs stay, except right after a name such as ` + "`token:`" + `.

## Values of the blocked files

The filter also reads the [blocked files](../blocked-files/) of the project, on the
machine, each time it cleans a text. The project is the Git repository, or the
worktree, that holds the folder of the session. It removes:

- the values that follow a name such as ` + "`password`, `secret`, `token` or `key`" + `;
- the passwords in an address;
- the long values that mix letters and digits, whatever their name;
- the same values, once written for an address, for XML or for JSON.

Ordinary settings stay in the messages, such as ` + "`production`, `3000` or `oauth2`" + `. So
do commit hashes and the names of branches.

The filter does not read ` + "`node_modules`" + `, the virtual environments of Python, the folders
that a link leads to, binary files, and the files that Mikoshi has no permission to
read. It fails in a project of more than 500,000 files, when the blocked files hold
more than 32 MiB of text, and for a session in the home folder.

## What it cannot catch

The filter lowers the risk, and cannot remove it. It misses:

- **a password that is an ordinary word**, such as ` + "`postgres`" + `, or that has less than 6
  characters;
- **a value that was changed**: cut in pieces, translated, spelled or encoded, for
  example in Base64;
- **a secret without a known form** that comes from anywhere else than a blocked file
  of the project, such as another folder, an old version of the file, or a database;
- **private information that is not a secret**, such as a name or a contract.

It can also remove a text that only looks like a secret. The safest secret is the one
that no session ever reads.

## Why our own list

The rules of gitleaks were tried as a library on 31 December 2026, with 23 fake
secrets. They know more services, but they are made for code: they missed 8 of them,
such as a password in an address, an ` + "`Authorization`" + ` header, ` + "`DB_PASSWORD=`" + ` with a
short password, and a private key without its end. They would also add about 60
modules to the program that people run on their machine, which has 10. A short list
is easier to check, and the values of the blocked files do not depend on any list.
`)
	return b.String()
}

func environmentPage(variables []config.Variable) string {
	var b strings.Builder
	b.WriteString(header("Environment variables", "Every environment variable Mikoshi reads.", "internal/config"))
	b.WriteString("\n| Name | Default | Description |\n| --- | --- | --- |\n")
	for _, variable := range variables {
		value := "None"
		if variable.Default != "" {
			value = "`" + variable.Default + "`"
		}
		fmt.Fprintf(&b, "| `%s` | %s | %s |\n", variable.Name, value, variable.Description)
	}
	b.WriteString("\n`mikoshi connect` and `mikoshi use` also go through the proxy given by the\nstandard `HTTPS_PROXY` and `NO_PROXY` variables. They also read\n`CLAUDE_CODE_SESSION_ID`, which Claude Code gives to its commands, to\nstop an agent from connecting the machine or changing a link.\n")
	return b.String()
}

func envExample(variables []config.Variable) string {
	var b strings.Builder
	b.WriteString("# Generated from internal/config by \"make generate\". Do not edit.\n")
	b.WriteString("# Never commit a real secret. Copy this file to .env, which Git ignores.\n")
	for _, variable := range variables {
		fmt.Fprintf(&b, "\n# %s\n%s=%s\n", variable.Description, variable.Name, variable.Default)
	}
	return b.String()
}
