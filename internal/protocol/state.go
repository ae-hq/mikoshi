package protocol

import "slices"

// State says how far a question is. The names are the ones of A2A, in lower case
// and without their TASK_STATE_ prefix.
type State string

// Every state of a question.
const (
	StateSubmitted     State = "submitted"
	StateWorking       State = "working"
	StateInputRequired State = "input_required"
	StateCompleted     State = "completed"
	StateFailed        State = "failed"
	StateRejected      State = "rejected"
	StateCanceled      State = "canceled"
)

// StateDescription explains a state in the docs, and says when a question can
// enter it.
type StateDescription struct {
	State       State
	Description string
	// From lists the states that a question can leave for this one.
	From []State
}

// States lists every state with its rules.
func States() []StateDescription {
	// The agent has the question, or is about to.
	active := []State{StateSubmitted, StateWorking}
	// The question has no end yet.
	open := []State{StateSubmitted, StateWorking, StateInputRequired}

	return []StateDescription{
		{StateSubmitted, "The server keeps the question until the machine takes it, even if it is offline. A question starts here, and comes back here with each `detail`.", []State{StateInputRequired}},
		{StateWorking, "The agent is looking for the answer. A machine that starts again after a crash says it again.", active},
		{StateInputRequired, "The agent needs a detail from the one who asks.", active},
		{StateCompleted, "The agent answered.", active},
		{StateFailed, "Something went wrong, or nobody answered in time.", open},
		{StateRejected, "The machine will not answer, for example because it has no session for this team.", active},
		{StateCanceled, "The one who asks does not need the answer anymore.", open},
	}
}

// From lists the states that a question can leave for this one. The server
// changes a state only if the stored one is in this list.
func (s State) From() []State {
	for _, description := range States() {
		if description.State == s {
			return description.From
		}
	}
	return nil
}

// Final says whether a question ends in this state, which then never changes.
func (s State) Final() bool {
	return s.Exists() && !slices.ContainsFunc(States(), func(next StateDescription) bool {
		return slices.Contains(next.From, s)
	})
}

// Exists says whether this is one of States.
func (s State) Exists() bool {
	return slices.ContainsFunc(States(), func(description StateDescription) bool {
		return description.State == s
	})
}
