package agent

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/madaagain/mikoshi/internal/protocol"
)

// confirmTimeout is how long the server has to confirm a question.
const confirmTimeout = 30 * time.Second

// Request is a question that a command sends.
type Request struct {
	Caller Caller `json:"caller"`
	// Teammate is who is asked, in a new thread. It is empty for a reply.
	Teammate string `json:"teammate,omitzero"`
	// Thread is chosen by the command when it is new, so that the command can name it
	// even if the program stops.
	Thread uuid.UUID `json:"thread"`
	Text   string    `json:"text"`
	// Wait is how long the command can take, in milliseconds. An answer that comes later
	// is in the thread.
	Wait int64 `json:"wait"`
}

// Reply is what happened to a question so far.
type Reply struct {
	Thread   uuid.UUID `json:"thread"`
	Question uuid.UUID `json:"question"`
	Teammate string    `json:"teammate"`
	// Online tells whether the teammate was connected when the question left.
	Online bool `json:"online"`
	// State is submitted while there is no answer.
	State protocol.State `json:"state"`
	// Parts is the answer, or the reason why there is none.
	Parts []protocol.Part `json:"parts,omitempty"`
}

// askFor sends the question of a command, and waits a little for the answer.
func (p *Program) askFor(ctx context.Context, request Request) (Reply, error) {
	late, stop := context.WithTimeout(ctx, time.Duration(request.Wait)*time.Millisecond)
	defer stop()
	place, err := p.Place(ctx, request.Caller)
	if err != nil {
		return Reply{}, err
	}
	reply := Reply{Thread: request.Thread, Teammate: request.Teammate, State: protocol.StateSubmitted}
	if request.Teammate == "" {
		thread, err := p.Thread(ctx, place.Team.ID, request.Thread, nil)
		if err != nil {
			return Reply{}, explainThread(err)
		}
		reply.Teammate = thread.Teammate
	}
	teammates, err := p.teammates(ctx, place.Team.ID)
	if err != nil {
		return Reply{}, explainTeam(err)
	}
	known := slices.IndexFunc(teammates, func(teammate protocol.Teammate) bool { return strings.EqualFold(teammate.Username, reply.Teammate) })
	if known < 0 {
		// The name is not filtered, and can be a question written in the wrong place.
		return Reply{}, explainAsk(protocol.Error{Code: protocol.CodeUnknownTeammate}, request.Thread)
	}
	reply.Teammate, reply.Online = teammates[known].Username, teammates[known].Online

	confirmed, cancel := context.WithTimeout(ctx, confirmTimeout+time.Duration(len(request.Text)/protocol.SlowestNetwork)*time.Second)
	defer cancel()
	asked, err := p.Ask(confirmed, place.Folder, protocol.Question{
		Team: place.Team.ID, Thread: reply.Thread, Teammate: reply.Teammate, Parts: []protocol.Part{{Text: request.Text}},
	})
	if err != nil {
		return Reply{}, explainAsk(err, request.Thread)
	}
	defer asked.Forget()
	reply.Question = asked.ID
	// The machine of the teammate can come back tomorrow.
	if !reply.Online {
		return reply, nil
	}
	if update, err := asked.Answer(late); err == nil {
		reply.State, reply.Parts = update.State, update.Parts
	}
	return reply, nil
}

// maybeSent keeps the one who asks from asking twice.
func maybeSent(thread uuid.UUID) string {
	return fmt.Sprintf("The question may have been sent: check with \"mikoshi read %s\" before you ask again.", thread)
}

func explainAsk(err error, thread uuid.UUID) error {
	if errors.Is(err, errNotCleaned) {
		slog.Error("ask a question", "error", err)
		return Failure{Refused, "The question was not sent, because its secrets could not be removed. The logs of \"mikoshi connect\" say why."}
	}
	if errors.Is(err, errNotAMessage) {
		return Failure{Refused, "The question cannot be sent: it is empty, or longer than about 250,000 characters."}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return Failure{Unreachable, "The server did not confirm the question in time. " + maybeSent(thread)}
	}
	if errors.Is(err, context.Canceled) {
		return Failure{NotRunning, "Mikoshi stopped before the server confirmed the question. " + maybeSent(thread)}
	}
	refusal, ok := errors.AsType[protocol.Error](err)
	if !ok {
		return err
	}
	switch refusal.Code {
	case protocol.CodeUnknownTeammate:
		return Failure{NotFound, "Nobody else has this name in the team of this folder. \"mikoshi team\" lists the names."}
	case protocol.CodeClosedThread:
		return Failure{Closed, "This thread is closed. Ask in a new one with \"mikoshi ask\"."}
	case protocol.CodeUnavailableThread:
		return Failure{NotFound, "This thread cannot be used here. Ask in a new one with \"mikoshi ask\"."}
	case protocol.CodeUnknownTeam:
		return explainTeam(errNotFound)
	}
	return Failure{Refused, fmt.Sprintf("The server refused the question: %q.", shorten(refusal.Message))}
}
