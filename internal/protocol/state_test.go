package protocol

import (
	"slices"
	"testing"
)

func TestChangesOfState(t *testing.T) {
	allowed := map[State][]State{
		StateSubmitted:     {StateWorking, StateInputRequired, StateCompleted, StateFailed, StateRejected, StateCanceled},
		StateWorking:       {StateWorking, StateInputRequired, StateCompleted, StateFailed, StateRejected, StateCanceled},
		StateInputRequired: {StateSubmitted, StateFailed, StateCanceled},
		StateCompleted:     nil,
		StateFailed:        nil,
		StateRejected:      nil,
		StateCanceled:      nil,
	}
	if len(States()) != len(allowed) {
		t.Fatalf("there are %d states, want %d", len(States()), len(allowed))
	}
	for from, next := range allowed {
		if final := next == nil; from.Final() != final {
			t.Errorf("%s.Final() = %t, want %t", from, from.Final(), final)
		}
		for to := range allowed {
			if got, want := slices.Contains(to.From(), from), slices.Contains(next, to); got != want {
				t.Errorf("from %s to %s is allowed: %t, want %t", from, to, got, want)
			}
		}
	}
}

func TestEveryStateIsReachedAndLeadsToAnEnd(t *testing.T) {
	reached := []State{StateSubmitted}
	for i := 0; i < len(reached); i++ {
		for _, next := range States() {
			if slices.Contains(next.From, reached[i]) && !slices.Contains(reached, next.State) {
				reached = append(reached, next.State)
			}
		}
	}
	for _, description := range States() {
		state := description.State
		if !slices.Contains(reached, state) {
			t.Errorf("a question can never be %s", state)
		}
		// The server can always end a question that waits for too long.
		if !state.Final() && !slices.Contains(StateFailed.From(), state) {
			t.Errorf("a question can stay %s forever", state)
		}
	}
}

func TestAnUnknownStateIsNowhere(t *testing.T) {
	for _, state := range []State{"", "dancing", "Working"} {
		if state.Final() || state.From() != nil {
			t.Errorf("%q: Final() = %t, From() = %v, want nothing", state, state.Final(), state.From())
		}
	}
}
