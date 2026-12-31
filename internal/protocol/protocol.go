// Package protocol defines the messages that the server and the local program
// exchange.
//
// The two ship in the same binary but run on different machines, often with
// different versions, so nothing that Decode reads is trusted. The protocol
// reference in the docs is generated from Definitions, States and Codes.
package protocol

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"uuid"
)

const (
	// Version is the version of the protocol. It goes up when an older program
	// would misread a message: a new type, a new state, a new required field, or a
	// field that changes meaning. A new optional field does not count, because
	// unknown fields are ignored.
	Version = 3

	// MaxSize is the size in bytes of the largest message, once encoded.
	MaxSize = 256 * 1024

	// SlowestNetwork is how many bytes must be able to leave each second. A large
	// message has that long to leave, and so does what waits behind it.
	SlowestNetwork = 8 * 1024

	// ConnectPath is where the server accepts the connections of machines.
	ConnectPath = "/api/connect"
)

// These codes close a WebSocket. The codes from 4000 are free for applications,
// and these follow the HTTP ones.
const (
	CloseRevoked            = 4401
	CloseReplaced           = 4409
	CloseUnsupportedVersion = 4426
)

// Message is what one side sends to the other.
type Message struct {
	// ID is unique. A message sent again keeps its ID, so the receiver can
	// recognize it.
	ID   uuid.UUID
	Body Body
}

// New gives a new ID to a message.
func New(body Body) Message {
	return Message{ID: uuid.NewV7(), Body: body}
}

// envelope surrounds every message. Its fields never change, whatever the
// version, so that both sides can always read them.
type envelope struct {
	Version int            `json:"version"`
	Type    Type           `json:"type"`
	ID      uuid.UUID      `json:"id"`
	Body    jsontext.Value `json:"body"`
}

// Encode checks a message and turns it into JSON.
func Encode(message Message) ([]byte, error) {
	if message.ID == uuid.Nil() {
		return nil, fmt.Errorf("encode %s: the ID is missing", message.Body.Type())
	}
	if err := message.Body.validate(); err != nil {
		return nil, fmt.Errorf("encode %s: %w", message.Body.Type(), err)
	}
	body, err := json.Marshal(message.Body)
	if err != nil {
		return nil, fmt.Errorf("encode %s: %w", message.Body.Type(), err)
	}
	data, err := json.Marshal(envelope{Version, message.Body.Type(), message.ID, body})
	if err != nil {
		return nil, fmt.Errorf("encode %s: %w", message.Body.Type(), err)
	}
	if len(data) > MaxSize {
		return nil, fmt.Errorf("encode %s: %d bytes is over the limit of %d", message.Body.Type(), len(data), MaxSize)
	}
	return data, nil
}

// ErrUnreadableError is returned by Decode for an error message that it refuses.
// An error never gets an error in return, or two sides could go on forever.
var ErrUnreadableError = errors.New("this error message cannot be read")

// Decode reads a message. When it refuses one, the error is an Error that is
// ready to be sent back, or ErrUnreadableError.
func Decode(data []byte) (Message, error) {
	if len(data) > MaxSize {
		return Message{}, Error{Code: CodeTooLarge, Message: fmt.Sprintf("the limit is %d bytes", MaxSize)}
	}
	var received envelope
	if err := json.Unmarshal(data, &received); err != nil {
		return Message{}, Error{Code: CodeInvalid, Message: "this is not a JSON message"}
	}
	refuse := func(code Code, format string, args ...any) (Message, error) {
		if received.Type == TypeError {
			return Message{}, ErrUnreadableError
		}
		return Message{}, Error{ReplyTo: received.ID, Code: code, Message: fmt.Sprintf(format, args...)}
	}

	if received.ID == uuid.Nil() {
		return refuse(CodeInvalid, "id is missing")
	}
	if received.Version < 1 {
		return refuse(CodeInvalid, "version is missing")
	}
	// An error stays readable in every version: it may say that versions differ.
	if received.Version != Version && received.Type != TypeError {
		return refuse(CodeUnsupportedVersion, "expected version %d, got %d", Version, received.Version)
	}
	for _, definition := range Definitions() {
		if definition.Type != received.Type {
			continue
		}
		if received.Body.Kind() != jsontext.KindBeginObject {
			return refuse(CodeInvalid, "body is missing")
		}
		body, err := definition.decode(received.Body)
		if errors.Is(err, errUnsupportedPart) {
			return refuse(CodeUnsupportedPart, "%s", errUnsupportedPart)
		}
		if err != nil {
			return refuse(CodeInvalid, "a field of body has the wrong type")
		}
		if err := body.validate(); err != nil {
			return refuse(CodeInvalid, "%s", err)
		}
		return Message{ID: received.ID, Body: body}, nil
	}
	return refuse(CodeUnknownType, "this type of message does not exist in version %d", Version)
}
