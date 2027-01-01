// Package config declares every environment variable Mikoshi reads, except the
// ones that the Go standard library handles, such as HTTPS_PROXY.
//
// It is the only package that knows variable names. The environment reference
// in the docs and the .env.example file are generated from Variables.
package config

import (
	"fmt"
	"net"
	"net/mail"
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

var publicURL = Variable{
	Name:        "MIKOSHI_PUBLIC_URL",
	Description: "Address where people open the web app of this server, such as https://mikoshi.example.com. Without it, only this machine can reach the server, and the sign-in codes are written in its logs.",
}

var resendKey = Variable{
	Name:        "RESEND_API_KEY",
	Description: "Key of [Resend](https://resend.com) that sends the sign-in codes by email. A server with a public address needs it. One that can only send is enough.",
}

var emailFrom = Variable{
	Name:        "MIKOSHI_EMAIL_FROM",
	Description: "Sender of the emails, such as `Mikoshi <login@example.com>`, with quotes around it in a `.env` file. Its domain must be verified in Resend.",
}

var clientIPHeader = Variable{
	Name:        "MIKOSHI_CLIENT_IP_HEADER",
	Description: "Header where your reverse proxy writes the address of the visitor, such as X-Real-IP on Railway. It limits the sign-in codes that one network can ask for. Without a proxy, leave it empty, because visitors could write anything in it.",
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
	return []Variable{
		port, databaseURL, publicURL, resendKey, emailFrom, clientIPHeader, questionExpiry,
		serverURL, token, answerTimeout,
	}
}

// Server holds the environment of the server.
type Server struct {
	Port           uint16
	DatabaseURL    string
	QuestionExpiry time.Duration
	// PublicURL is where people open the web app. It is never empty.
	PublicURL url.URL
	// IsLocal tells that only this machine can reach the server.
	IsLocal bool
	// ResendKey and EmailFrom are both empty when the server sends no email, which only
	// a local one can do.
	ResendKey, EmailFrom string
	// ClientIPHeader is empty without a reverse proxy.
	ClientIPHeader string
}

// LoadServer reads the configuration through getenv, usually os.Getenv. Its errors never
// contain the values, which can be secret.
func LoadServer(getenv func(string) string) (Server, error) {
	parsedPort, err := strconv.ParseUint(port.value(getenv), 10, 16)
	if err != nil || parsedPort == 0 {
		return Server{}, fmt.Errorf("%s must be a port number between 1 and 65535", port.Name)
	}
	expiry, err := time.ParseDuration(questionExpiry.value(getenv))
	if err != nil || expiry < time.Minute {
		return Server{}, fmt.Errorf("%s must be a duration of at least one minute, such as 72h", questionExpiry.Name)
	}
	server := Server{
		Port: uint16(parsedPort), DatabaseURL: databaseURL.value(getenv), QuestionExpiry: expiry,
		ResendKey: resendKey.value(getenv), EmailFrom: emailFrom.value(getenv), ClientIPHeader: clientIPHeader.value(getenv),
	}
	address := publicURL.value(getenv)
	if address == "" {
		address = fmt.Sprintf("http://localhost:%d", parsedPort)
	}
	public, err := parseAddress(publicURL, address, "read the sessions")
	if err != nil {
		return Server{}, err
	}
	if public.Path != "" && public.Path != "/" {
		return Server{}, fmt.Errorf("%s must not contain a path", publicURL.Name)
	}
	server.PublicURL, server.IsLocal = *public, IsLoopback(public)
	return server, checkEmails(server)
}

// checkEmails refuses a server that could not send the codes, or that would write them in
// the logs while others can reach it.
func checkEmails(server Server) error {
	if server.ResendKey == "" && server.EmailFrom == "" && server.IsLocal {
		return nil
	}
	if server.ResendKey == "" {
		return fmt.Errorf("%s is missing: people sign in with a code that the server sends by email", resendKey.Name)
	}
	if strings.ContainsFunc(server.ResendKey, isNotPrintable) {
		return fmt.Errorf("%s must not contain spaces or special characters", resendKey.Name)
	}
	if _, err := mail.ParseAddress(server.EmailFrom); err != nil {
		return fmt.Errorf("%s must be a sender such as Mikoshi <login@example.com>", emailFrom.Name)
	}
	return nil
}

func isNotPrintable(r rune) bool { return r <= ' ' || r > '~' }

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
	if _, err := parseAddress(serverURL, agent.ServerURL, "read the token"); err != nil {
		return Agent{}, err
	}
	if agent.Token == "" {
		return Agent{}, fmt.Errorf("%s is missing", token.Name)
	}
	if strings.ContainsFunc(agent.Token, isNotPrintable) {
		return Agent{}, fmt.Errorf("%s must not contain spaces or special characters", token.Name)
	}
	timeout, err := time.ParseDuration(answerTimeout.value(getenv))
	if err != nil || timeout < time.Second {
		return Agent{}, fmt.Errorf("%s must be a duration of at least one second, such as 5m", answerTimeout.Name)
	}
	agent.AnswerTimeout = timeout
	return agent, nil
}

// parseAddress reads the address of a server, and refuses the ones that would let anyone
// on the network do what risk says.
func parseAddress(variable Variable, address, risk string) (*url.URL, error) {
	parsed, err := url.Parse(address)
	if err != nil || parsed.Hostname() == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		return nil, fmt.Errorf("%s must be an address such as https://mikoshi.example.com", variable.Name)
	}
	if port := parsed.Port(); port != "" {
		if number, err := strconv.ParseUint(port, 10, 16); err != nil || number == 0 {
			return nil, fmt.Errorf("the port of %s must be between 1 and 65535", variable.Name)
		}
	}
	if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, fmt.Errorf("%s must not contain a password, a query or a fragment", variable.Name)
	}
	if parsed.Scheme == "http" && !IsLoopback(parsed) {
		return nil, fmt.Errorf("%s must use HTTPS, or anyone on the network could %s", variable.Name, risk)
	}
	return parsed, nil
}

// IsLoopback tells whether the host of an address is the machine itself.
func IsLoopback(address *url.URL) bool {
	return address.Hostname() == "localhost" || net.ParseIP(address.Hostname()).IsLoopback()
}

func (v Variable) value(getenv func(string) string) string {
	if value := getenv(v.Name); value != "" {
		return value
	}
	return v.Default
}
