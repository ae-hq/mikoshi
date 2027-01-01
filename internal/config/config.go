// Package config declares every environment variable Mikoshi reads, except the
// ones that the Go standard library handles, such as HTTPS_PROXY.
//
// It is the only package that knows variable names. The environment reference
// in the docs and the .env.example file are generated from Variables.
package config

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Variable describes one environment variable.
type Variable struct {
	Name        string
	Default     string
	Description string
}

var port = Variable{
	Name:        "PORT",
	Default:     "8080",
	Description: "TCP port the server listens on.",
}

var databaseURL = Variable{
	Name:        "DATABASE_URL",
	Default:     "postgres://mikoshi@localhost:5480/mikoshi",
	Description: "Address of the Postgres database. The default is the one that `make db` starts.",
}

var serverURL = Variable{
	Name:        "MIKOSHI_SERVER_URL",
	Description: "Address of the server for `mikoshi connect` and `mikoshi use`, for example https://mikoshi.example.com. It must use HTTPS, except on the same machine.",
}

var token = Variable{
	Name:        "MIKOSHI_TOKEN",
	Description: "Secret token of this machine for `mikoshi connect` and `mikoshi use`. Nothing creates tokens yet.",
}

var answerTimeout = Variable{
	Name:        "MIKOSHI_ANSWER_TIMEOUT",
	Default:     "5m",
	Description: "How long a copy of a session can take to answer a question, such as 90s or 5m. At least one second.",
}

var questionExpiry = Variable{
	Name:        "MIKOSHI_QUESTION_EXPIRY",
	Default:     "72h",
	Description: "How long a question can stay without an answer before the server ends it, such as 90m or 72h. At least one minute.",
}

// claudeSession is not one of Variables, because people never set it: Claude Code
// gives it to the commands that it runs. CLAUDECODE is also in the terminal of some
// editors, where a person types.
const claudeSession = "CLAUDE_CODE_SESSION_ID"

// claudeFolder is not one of Variables either: it belongs to Claude Code.
const claudeFolder = "CLAUDE_CONFIG_DIR"

// RunByAgent tells whether an agent runs this command.
func RunByAgent(getenv func(string) string) bool { return Session(getenv) != "" }

// Session returns the ID of the Claude Code session that runs this command, or nothing
// when a person does.
func Session(getenv func(string) string) string { return getenv(claudeSession) }

// Variables lists every environment variable Mikoshi reads.
func Variables() []Variable {
	return []Variable{port, databaseURL, questionExpiry, serverURL, token, answerTimeout}
}

// Server holds the environment of the server.
type Server struct {
	Port           uint16
	DatabaseURL    string
	QuestionExpiry time.Duration
}

// LoadServer reads the configuration through getenv, usually os.Getenv.
func LoadServer(getenv func(string) string) (Server, error) {
	parsedPort, err := strconv.ParseUint(port.value(getenv), 10, 16)
	if err != nil || parsedPort == 0 {
		return Server{}, fmt.Errorf("%s must be a port number between 1 and 65535", port.Name)
	}
	expiry, err := time.ParseDuration(questionExpiry.value(getenv))
	if err != nil || expiry < time.Minute {
		return Server{}, fmt.Errorf("%s must be a duration of at least one minute, such as 72h", questionExpiry.Name)
	}
	return Server{Port: uint16(parsedPort), DatabaseURL: databaseURL.value(getenv), QuestionExpiry: expiry}, nil
}

// Agent holds the environment of the local program.
type Agent struct {
	ServerURL string
	Token     string
	// AnswerTimeout is how long a copy of a session can run.
	AnswerTimeout time.Duration
	// ClaudeFolder is where Claude Code keeps its files, when it is not in ~/.claude.
	ClaudeFolder string
}

// LoadAgent reads the configuration through getenv, usually os.Getenv. Its
// errors never contain the values, which can be secret.
func LoadAgent(getenv func(string) string) (Agent, error) {
	agent := Agent{ServerURL: serverURL.value(getenv), Token: token.value(getenv), ClaudeFolder: getenv(claudeFolder)}
	// A default address could send the token to another program of this machine.
	if agent.ServerURL == "" {
		return Agent{}, fmt.Errorf("%s is missing", serverURL.Name)
	}
	if err := checkServerURL(agent.ServerURL); err != nil {
		return Agent{}, err
	}
	if agent.Token == "" {
		return Agent{}, fmt.Errorf("%s is missing", token.Name)
	}
	if strings.ContainsFunc(agent.Token, func(r rune) bool { return r <= ' ' || r > '~' }) {
		return Agent{}, fmt.Errorf("%s must not contain spaces or special characters", token.Name)
	}
	timeout, err := time.ParseDuration(answerTimeout.value(getenv))
	if err != nil || timeout < time.Second {
		return Agent{}, fmt.Errorf("%s must be a duration of at least one second, such as 5m", answerTimeout.Name)
	}
	agent.AnswerTimeout = timeout
	return agent, nil
}

// checkServerURL refuses the addresses that would expose the token.
func checkServerURL(address string) error {
	parsed, err := url.Parse(address)
	if err != nil || parsed.Hostname() == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		return fmt.Errorf("%s must be an address such as https://mikoshi.example.com", serverURL.Name)
	}
	if port := parsed.Port(); port != "" {
		if number, err := strconv.ParseUint(port, 10, 16); err != nil || number == 0 {
			return fmt.Errorf("the port of %s must be between 1 and 65535", serverURL.Name)
		}
	}
	if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return fmt.Errorf("%s must not contain a password, a query or a fragment", serverURL.Name)
	}
	if parsed.Scheme == "http" && parsed.Hostname() != "localhost" && !net.ParseIP(parsed.Hostname()).IsLoopback() {
		return fmt.Errorf("%s must use HTTPS, or anyone on the network could read the token", serverURL.Name)
	}
	return nil
}

func (v Variable) value(getenv func(string) string) string {
	if value := getenv(v.Name); value != "" {
		return value
	}
	return v.Default
}
