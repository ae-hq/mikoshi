package protocol

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"
	"uuid"
)

// Type names a kind of message.
type Type string

// Every type of message.
const (
	TypeHello    Type = "hello"
	TypeStatus   Type = "status"
	TypeQuestion Type = "question"
	TypeDetail   Type = "detail"
	TypeUpdate   Type = "update"
	TypeAck      Type = "ack"
	TypeError    Type = "error"
)

// Body is the content of a message. In the types below, a field without
// omitzero is required, and the doc tag is its description in the docs.
type Body interface {
	Type() Type
	validate() error
}

// Hello opens a connection.
type Hello struct {
	Build string `json:"build" doc:"Version of Mikoshi that the sender runs."`
}

// Status says what a developer is working on, to one of their teams.
type Status struct {
	Team    uuid.UUID `json:"team" doc:"ID of the team that receives this status."`
	Session *Session  `json:"session,omitzero" doc:"The active session for this team. Absent when there is none."`
}

// Session describes the active session of a machine.
type Session struct {
	Repository string `json:"repository" doc:"Name of the repository, never its path."`
	Branch     string `json:"branch,omitzero" doc:"Git branch. Absent when no branch is checked out."`
	Task       string `json:"task,omitzero" doc:"What the session is about, in a few words."`
}

// Question asks something to the agent of a teammate. The ID of this message
// becomes the ID of the question.
type Question struct {
	Team     uuid.UUID `json:"team" doc:"ID of the team. The question and its thread stay inside."`
	Thread   uuid.UUID `json:"thread" doc:"ID of the thread. A new ID starts a new thread."`
	Teammate string    `json:"teammate" doc:"Who is asked, on the way to the server. Who asks, on the way to a machine."`
	Parts    []Part    `json:"parts" doc:"The question. At least one part."`
}

// Detail gives what the agent needs to answer a question.
type Detail struct {
	Question uuid.UUID `json:"question" doc:"ID of the question."`
	Parts    []Part    `json:"parts" doc:"The detail. At least one part."`
}

// Update changes the state of a question.
type Update struct {
	Question uuid.UUID `json:"question" doc:"ID of the question."`
	State    State     `json:"state" doc:"The new state, one of those below except \x60submitted\x60."`
	Parts    []Part    `json:"parts,omitzero" doc:"What comes with the state: the answer, the detail to give, or the reason. Only \x60working\x60 and \x60canceled\x60 can do without it."`
}

// Part is a piece of content. Its only field names its kind, so that other kinds
// can be added.
type Part struct {
	Text string `json:"text" doc:"A text, the only kind of part for now."`
}

var errUnsupportedPart = errors.New("a part is not a text, the only supported kind")

// UnmarshalJSON refuses the other kinds of part of A2A, which are raw, url and
// data, and a part without a text. Their content would be lost if their fields
// were ignored like the unknown ones.
func (p *Part) UnmarshalJSON(data []byte) error {
	var fields struct {
		Text *string         `json:"text"`
		Raw  *jsontext.Value `json:"raw"`
		URL  *jsontext.Value `json:"url"`
		Data *jsontext.Value `json:"data"`
	}
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if fields.Text == nil || fields.Raw != nil || fields.URL != nil || fields.Data != nil {
		return errUnsupportedPart
	}
	p.Text = *fields.Text
	return nil
}

// Ack confirms that a message will not be lost.
type Ack struct {
	ReplyTo uuid.UUID `json:"replyTo" doc:"ID of the message."`
}

// Error says why a message was refused. It is also the error that Decode
// returns.
type Error struct {
	ReplyTo uuid.UUID `json:"replyTo,omitzero" doc:"ID of the refused message. Absent when it could not be read."`
	Code    Code      `json:"code" doc:"What went wrong, for a program. The receiver must accept a code it does not know."`
	Message string    `json:"message" doc:"What went wrong, for a person."`
}

func (e Error) Error() string {
	return string(e.Code) + ": " + e.Message
}

// Code names a reason to refuse a message.
type Code string

// Every reason to refuse a message. Decode finds the first ones, and the others,
// from CodeUnknownTeam, need the database.
const (
	CodeInvalid            Code = "invalid_message"
	CodeTooLarge           Code = "too_large"
	CodeUnknownType        Code = "unknown_type"
	CodeUnsupportedPart    Code = "unsupported_part"
	CodeUnsupportedVersion Code = "unsupported_version"
	CodeUnknownTeam        Code = "unknown_team"
	CodeUnavailableThread  Code = "unavailable_thread"
	CodeClosedThread       Code = "closed_thread"
	CodeUnknownTeammate    Code = "unknown_teammate"
	CodeUnknownQuestion    Code = "unknown_question"
	CodeRefusedState       Code = "refused_state"
)

// CodeDescription explains a code in the docs.
type CodeDescription struct {
	Code        Code
	Description string
}

// Codes lists every code with its description.
func Codes() []CodeDescription {
	return []CodeDescription{
		{CodeInvalid, "The message is not JSON, or one of its fields is missing or wrong."},
		{CodeTooLarge, "The message is over the maximum size."},
		{CodeUnknownType, "The type of the message does not exist."},
		{CodeUnsupportedPart, "A part is not a text, the only supported kind."},
		{CodeUnsupportedVersion, "The two sides do not use the same version of the protocol."},
		{CodeUnknownTeam, "The sender is in no team with this ID. The error does not say whether the team exists."},
		{CodeUnavailableThread, "The ID of the thread cannot be used in this team, or between these two people."},
		{CodeClosedThread, "The thread is closed, so it takes no new question."},
		{CodeUnknownTeammate, "Nobody else in the team has this name."},
		{CodeUnknownQuestion, "The sender takes part in no question with this ID. The error does not say whether the question exists."},
		{CodeRefusedState, "The question cannot enter this state now, or not from this sender."},
	}
}

// Type returns TypeHello.
func (Hello) Type() Type { return TypeHello }

// Type returns TypeStatus.
func (Status) Type() Type { return TypeStatus }

// Type returns TypeQuestion.
func (Question) Type() Type { return TypeQuestion }

// Type returns TypeDetail.
func (Detail) Type() Type { return TypeDetail }

// Type returns TypeUpdate.
func (Update) Type() Type { return TypeUpdate }

// Type returns TypeAck.
func (Ack) Type() Type { return TypeAck }

// Type returns TypeError.
func (Error) Type() Type { return TypeError }

func (h Hello) validate() error {
	return requiredText("build", h.Build)
}

func (s Status) validate() error {
	if s.Session == nil {
		return requiredID("team", s.Team)
	}
	return errors.Join(
		requiredID("team", s.Team),
		requiredText("session.repository", s.Session.Repository),
		storableText("session.branch", s.Session.Branch),
		storableText("session.task", s.Session.Task),
	)
}

func (q Question) validate() error {
	return errors.Join(requiredID("team", q.Team), requiredID("thread", q.Thread), requiredText("teammate", q.Teammate), requiredParts(q.Parts))
}

func (d Detail) validate() error {
	return errors.Join(requiredID("question", d.Question), requiredParts(d.Parts))
}

func (u Update) validate() error {
	return errors.Join(requiredID("question", u.Question), u.validateState())
}

func (u Update) validateState() error {
	switch u.State {
	case "":
		return errors.New("state is missing")
	case StateSubmitted:
		return errors.New("only a question or a detail can lead to the submitted state")
	case StateWorking, StateCanceled:
		return validateParts(u.Parts)
	}
	if !u.State.Exists() {
		return errors.New("state does not exist")
	}
	return requiredParts(u.Parts)
}

func (a Ack) validate() error {
	return requiredID("replyTo", a.ReplyTo)
}

func (e Error) validate() error {
	return errors.Join(requiredText("code", string(e.Code)), requiredText("message", e.Message))
}

func requiredID(field string, id uuid.UUID) error {
	if id == uuid.Nil() {
		return fmt.Errorf("%s is missing", field)
	}
	return nil
}

func requiredParts(parts []Part) error {
	if len(parts) == 0 {
		return errors.New("parts is missing")
	}
	return validateParts(parts)
}

func validateParts(parts []Part) error {
	for i, part := range parts {
		if err := requiredText(fmt.Sprintf("parts[%d].text", i), part.Text); err != nil {
			return err
		}
	}
	return nil
}

func requiredText(field, text string) error {
	if strings.TrimSpace(text) == "" {
		return fmt.Errorf("%s is missing", field)
	}
	return storableText(field, text)
}

// storableText refuses the only character that Postgres cannot store in a text.
func storableText(field, text string) error {
	if strings.ContainsRune(text, 0) {
		return fmt.Errorf("%s contains a null character", field)
	}
	return nil
}

// Definition describes a type of message.
type Definition struct {
	Type    Type
	Sender  string
	Summary string
	Example Body
	decode  func([]byte) (Body, error)
}

func define[T Body](sender, summary string, example T) Definition {
	return Definition{
		Type:    example.Type(),
		Sender:  sender,
		Summary: summary,
		Example: example,
		decode: func(data []byte) (Body, error) {
			var body T
			err := json.Unmarshal(data, &body)
			return body, err
		},
	}
}

// Definitions lists every type of message.
func Definitions() []Definition {
	const both = "Both sides"
	team := uuid.MustParse("0197a3c2-5d8a-7b36-a1f4-9c2e7b0d6a18")
	question := uuid.MustParse("0197a3c2-7b1e-7c4d-9a52-3f6e8d1b2c4a")
	thread := uuid.MustParse("0197a3c2-6f05-7d21-8e3b-5a9c0d7e1f42")
	text := func(text string) []Part { return []Part{{Text: text}} }

	return []Definition{
		define(both, "The first message of a connection.", Hello{Build: "1.2.3"}),
		define("Local program", "What the developer is working on, for one of their teams.", Status{
			Team:    team,
			Session: &Session{Repository: "payments", Branch: "fix/retries", Task: "Stop charging a card twice"},
		}),
		define(both, "A question for the agent of a teammate. The server passes it on.", Question{
			Team: team, Thread: thread, Teammate: "bob", Parts: text("Why does it stop after 7 retries?"),
		}),
		define(both, "The detail that the agent asked for, from the one who asked the question. The server passes it on.", Detail{
			Question: question, Parts: text("Only for the cards of one bank."),
		}),
		define(both, "A question moves forward: the agent answers it, asks for a detail or gives up, or the one who asked cancels it. The server passes it on.", Update{
			Question: question, State: StateCompleted, Parts: text("The bank blocks the card after that."),
		}),
		define(both, "Confirms that a message was received, so that the sender can stop sending it again.", Ack{ReplyTo: question}),
		define(both, "Says that a message was refused, and why. An error never gets an error in return.", Error{
			ReplyTo: question, Code: CodeInvalid, Message: "parts is missing",
		}),
	}
}
