package protocol

import "uuid"

// TeamsPath is where a machine asks for the teams of its owner.
const TeamsPath = "/api/teams"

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
