package server

import (
	"context"
	"math/rand/v2"
	"net/http"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"uuid"

	"github.com/coder/websocket"

	"github.com/madaagain/mikoshi/internal/protocol"
)

// fragile is a machine that follows the protocol and remembers everything, but whose
// connection is cut at any step.
type fragile struct {
	token string
	// react gives the messages to send after a new one.
	react  func(protocol.Message) []protocol.Message
	seen   map[uuid.UUID]bool
	outbox []protocol.Message
	// settled receives the messages that the server accepted or refused.
	settled func(message protocol.Message, refused bool)
}

func (f *fragile) run(t *testing.T, url *atomic.Pointer[string], done <-chan struct{}) {
	for {
		select {
		case <-done:
			return
		case <-time.After(time.Duration(rand.IntN(5)) * time.Millisecond): //nolint:gosec // The cuts need no secret.
		}
		conn, _, err := open(t, *url.Load(), f.token, http.DefaultClient)
		if err != nil {
			continue
		}
		f.talk(t.Context(), conn, done)
		_ = conn.CloseNow()
	}
}

func (f *fragile) talk(ctx context.Context, conn *websocket.Conn, done <-chan struct{}) {
	cut := func() bool { return rand.IntN(6) == 0 } //nolint:gosec // The cuts need no secret.
	conn.SetReadLimit(protocol.MaxSize)
	for _, message := range f.outbox {
		if cut() || push(ctx, conn, message) != nil {
			return
		}
	}
	for {
		select {
		case <-done:
			return
		default:
		}
		reading, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
		_, data, err := conn.Read(reading)
		cancel()
		if err != nil {
			return
		}
		message, err := protocol.Decode(data)
		if err != nil {
			return
		}
		switch body := message.Body.(type) {
		case protocol.Hello:
			continue
		case protocol.Ack:
			f.settle(body.ReplyTo, false)
			continue
		case protocol.Error:
			f.settle(body.ReplyTo, true)
			continue
		}
		if cut() {
			return // It never knew about this message.
		}
		var fresh []protocol.Message
		if !f.seen[message.ID] {
			f.seen[message.ID] = true
			fresh = f.react(message)
			f.outbox = append(f.outbox, fresh...)
		}
		if cut() || push(ctx, conn, protocol.New(protocol.Ack{ReplyTo: message.ID})) != nil {
			return
		}
		for _, answer := range fresh {
			if cut() || push(ctx, conn, answer) != nil || cut() {
				return
			}
		}
	}
}

func (f *fragile) settle(id uuid.UUID, refused bool) {
	index := slices.IndexFunc(f.outbox, func(message protocol.Message) bool { return message.ID == id })
	if index < 0 {
		return
	}
	message := f.outbox[index]
	f.outbox = slices.Delete(f.outbox, index, index+1)
	f.settled(message, refused)
}

// The three machines are cut at any step and the server restarts. Each question must end
// once, for everybody.
func TestCutsAndRestartsNeverLoseNorDoubleAnAnswer(t *testing.T) {
	queries, team, alice, bob, desk := people(t)
	const count = 24
	var lock sync.Mutex
	ends := map[uuid.UUID][]protocol.State{}
	end := func(question uuid.UUID, state protocol.State) {
		lock.Lock()
		defer lock.Unlock()
		ends[question] = append(ends[question], state)
	}
	asker := &fragile{token: alice, seen: map[uuid.UUID]bool{}, react: func(message protocol.Message) []protocol.Message {
		if body, ok := message.Body.(protocol.Update); ok && body.State.Final() {
			end(body.Question, body.State)
		}
		return nil
	}, settled: func(message protocol.Message, refused bool) {
		switch body := message.Body.(type) {
		case protocol.Question:
			if refused {
				t.Error("a question is refused")
			}
		case protocol.Update:
			if !refused {
				end(body.Question, body.State)
			}
		}
	}}
	for i := range count {
		question := questionTo(bob, team)
		asker.outbox = append(asker.outbox, question)
		if i%4 == 0 {
			asker.outbox = append(asker.outbox, protocol.New(protocol.Update{Question: question.ID, State: protocol.StateCanceled}))
		}
	}
	machines := []*fragile{asker}
	for _, token := range []string{bob, desk} {
		machines = append(machines, &fragile{
			token: token, seen: map[uuid.UUID]bool{}, settled: func(protocol.Message, bool) {},
			react: func(message protocol.Message) []protocol.Message {
				if _, ok := message.Body.(protocol.Question); !ok {
					return nil
				}
				return []protocol.Message{
					protocol.New(protocol.Update{Question: message.ID, State: protocol.StateWorking}),
					protocol.New(protocol.Update{Question: message.ID, State: protocol.StateCompleted, Parts: []protocol.Part{{Text: "The bank."}}}),
				}
			},
		})
	}

	var url atomic.Pointer[string]
	serve := func() (stop func()) {
		address, stop := serveTCP(t, queries)
		address += protocol.ConnectPath
		url.Store(&address)
		return stop
	}
	stop := serve()
	done := make(chan struct{})
	var group sync.WaitGroup
	for _, machine := range machines {
		group.Go(func() { machine.run(t, &url, done) })
	}
	for range 3 {
		time.Sleep(150 * time.Millisecond)
		stop()
		stop = serve()
	}
	// Shorter than the interval of the pings: a message must not wait for one.
	deadline := time.Now().Add(20 * time.Second)
	ended := func() int {
		lock.Lock()
		defer lock.Unlock()
		return len(ends)
	}
	for ended() < count && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	time.Sleep(200 * time.Millisecond) // A second end would come right after.
	close(done)
	group.Wait()
	if len(ends) != count {
		t.Errorf("%d questions ended, want %d", len(ends), count)
	}
	for question, states := range ends {
		if len(states) != 1 {
			t.Errorf("the question %s ended %d times, with %v", question, len(states), states)
		}
	}
}

func push(ctx context.Context, conn *websocket.Conn, message protocol.Message) error {
	data, err := protocol.Encode(message)
	if err != nil {
		return err
	}
	return conn.Write(ctx, websocket.MessageText, data)
}
