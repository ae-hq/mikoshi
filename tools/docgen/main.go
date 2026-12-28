// Command docgen writes the files that are generated from the code: the
// reference pages of the docs, their contributing guide and .env.example. Run it with "make generate".
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/madaagain/mikoshi/internal/cli"
	"github.com/madaagain/mikoshi/internal/config"
	"github.com/madaagain/mikoshi/internal/server"
)

const (
	referenceDir     = "docs/src/content/docs/reference"
	contributingPage = "docs/src/content/docs/contributing/index.md"
	repository       = "https://github.com/madaagain/mikoshi"
	filePerm         = 0o600
)

var (
	title        = regexp.MustCompile(`\A# .*\n+`)
	relativeLink = regexp.MustCompile(`\]\(([\w/.-]+)\)`)
)

func main() {
	api, err := apiPage(server.Routes())
	if err != nil {
		log.Fatal(err)
	}
	guide, err := os.ReadFile("CONTRIBUTING.md")
	if err != nil {
		log.Fatal(err)
	}
	files := map[string]string{
		contributingPage:                              contributing(string(guide)),
		filepath.Join(referenceDir, "cli.md"):         cliPage(cli.Commands()),
		filepath.Join(referenceDir, "api.md"):         api,
		filepath.Join(referenceDir, "environment.md"): environmentPage(config.Variables()),
		".env.example":                                envExample(config.Variables()),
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
		fmt.Fprintf(&b, "\n## mikoshi %s\n\n%s\n\n```sh\nmikoshi %s\n```\n", command.Name, command.Description, command.Name)
	}
	return b.String()
}

func apiPage(routes []server.Route) (string, error) {
	var b strings.Builder
	b.WriteString(header("HTTP API", "Every HTTP endpoint of the Mikoshi server.", "internal/server"))
	for _, route := range routes {
		example, err := json.MarshalIndent(route.Response, "", "  ")
		if err != nil {
			return "", fmt.Errorf("example response of %s: %w", route.Path, err)
		}
		fmt.Fprintf(&b, "\n## %s %s\n\n%s\n\nExample response:\n\n```json\n%s\n```\n", route.Method, route.Path, route.Summary, example)
	}
	return b.String(), nil
}

func environmentPage(variables []config.Variable) string {
	var b strings.Builder
	b.WriteString(header("Environment variables", "Every environment variable Mikoshi reads.", "internal/config"))
	b.WriteString("\n| Name | Default | Description |\n| --- | --- | --- |\n")
	for _, variable := range variables {
		fmt.Fprintf(&b, "| `%s` | `%s` | %s |\n", variable.Name, variable.Default, variable.Description)
	}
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
