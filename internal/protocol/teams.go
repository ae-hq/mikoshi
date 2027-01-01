package protocol

import (
	"time"
	"uuid"
)

// These paths answer to the token of a machine, for its owner.
const (
	TeamsPath     = "/api/teams"
	TeammatesPath = "/api/teams/{team}/teammates"
	ThreadPath    = "/api/teams/{team}/threads/{thread}"
	ClosePath     = "/api/teams/{team}/threads/{thread}/close"
)

// Teams is the answer to TeamsPath.
type Teams struct {
	Teams []Team `json:"teams"`
}

// Team is one team of a person. Two teams can have the same name, which is chosen
// by other people and can contain anything.
type Team struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// Teammates is the answer to TeammatesPath.
type Teammates struct {
	Teammates []Teammate `json:"teammates"`
}

// Teammate is someone else in a team.
type Teammate struct {
	Username string `json:"username"`
	// Online tells whether one of their machines is connected.
	Online bool `json:"online"`
}

// Thread is the answer to ThreadPath.
type Thread struct {
	ID       uuid.UUID `json:"id"`
	Teammate string    `json:"teammate"`
	// State is the one of the last question.
	State State `json:"state"`
	// Closed tells whether the thread refuses new questions.
	Closed bool `json:"closed"`
	// Messages holds the last ones, the oldest first.
	Messages []ThreadMessage `json:"messages"`
	// More tells whether there are older messages.
	More bool `json:"more"`
}

// ThreadMessage is a question, or what followed it.
type ThreadMessage struct {
	ID       uuid.UUID `json:"id"`
	Question uuid.UUID `json:"question"`
	// From is empty when the server itself ended the question.
	From string `json:"from,omitempty"`
	// State is the one that the question entered with this message.
	State State     `json:"state"`
	Parts []Part    `json:"parts"`
	At    time.Time `json:"at"`
}
