package server

import (
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"
	"uuid"

	"github.com/coder/websocket"

	"github.com/madaagain/mikoshi/internal/protocol"
	"github.com/madaagain/mikoshi/internal/server/database"
	"github.com/madaagain/mikoshi/internal/server/database/store"
)

// inbox answers the pings of a machine, and keeps the messages that it receives.
func inbox(conn *websocket.Conn) <-chan protocol.Message {
	messages := make(chan protocol.Message, 100)
	go func() {
		defer close(messages)
		for {
			_, data, err := conn.Read(context.Background())
			if err != nil {
				return
			}
			message, err := protocol.Decode(data)
			if err != nil {
				return
			}
			messages <- message
		}
	}()
	return messages
}

func wantNothing(t *testing.T, messages <-chan protocol.Message) {
	t.Helper()
	synctest.Wait()
	select {
	case message, open := <-messages:
		t.Errorf("received %+v (open: %t), want nothing", message, open)
	default:
	}
}

func wantMessage(t *testing.T, messages <-chan protocol.Message, want uuid.UUID) {
	t.Helper()
	synctest.Wait()
	select {
	case message := <-messages:
		if message.ID != want {
			t.Errorf("received %+v, want the message %s", message, want)
		}
	default:
		t.Errorf("received nothing, want the message %s", want)
	}
}

// questions makes alice ask bob a number of questions.
func (h *harness) questions(count int) []uuid.UUID {
	h.t.Helper()
	team := h.machines.join("alice")
	conn, raw := h.dial("alice")
	defer func() { _ = raw.Close() }()
	ids := make([]uuid.UUID, count)
	for i := range ids {
		ids[i] = write(h.t, conn, ask(team, uuid.New()))
		wantConfirmed(h.t, conn, ids[i])
	}
	return ids
}

// addMachine gives a second machine to bob.
func (h *harness) addMachine(token string) {
	id := uuid.New()
	h.machines.mu.Lock()
	defer h.machines.mu.Unlock()
	h.machines.tokens[token] = id
	h.machines.owners = map[uuid.UUID]uuid.UUID{id: h.machines.tokens["bob"]}
}

func TestMessagesWaitForTheMachineAndLeaveOneByOne(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		ids := h.questions(3)
		time.Sleep(24 * time.Hour)
		bob, _ := h.dial("bob")
		received := inbox(bob)
		for _, id := range ids {
			wantMessage(t, received, id)
			time.Sleep(time.Hour) // The pings do not send it again.
			wantNothing(t, received)
			write(t, bob, protocol.Ack{ReplyTo: id})
		}
		wantNothing(t, received)
		wantMessage(t, received, h.questions(1)[0])
	})
}

func TestAMessageWithoutConfirmationIsSentAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		ids := h.questions(2)
		for range 3 {
			bob, raw := h.dial("bob")
			wantMessage(t, inbox(bob), ids[0])
			_ = raw.Close()
			synctest.Wait()
		}
		bob, _ := h.dial("bob")
		received := inbox(bob)
		wantMessage(t, received, ids[0])
		// A message that the machine refuses does not block the next one.
		write(t, bob, protocol.Error{ReplyTo: ids[0], Code: protocol.CodeInvalid, Message: "no"})
		wantMessage(t, received, ids[1])
	})
}

func TestTheLastMachineOfAPersonTakesTheQuestions(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		h.addMachine("desk")
		laptop, _ := h.dial("bob")
		desk, raw := h.dial("desk")
		onLaptop, onDesk := inbox(laptop), inbox(desk)
		ids := h.questions(2)
		wantMessage(t, onDesk, ids[0])
		wantNothing(t, onLaptop)
		write(t, desk, protocol.Ack{ReplyTo: ids[0]})
		wantMessage(t, onDesk, ids[1])
		_ = raw.Close()
		wantMessage(t, onLaptop, ids[1])
	})
}

// It is stored by another server, or while the database did not answer.
func TestAPingFindsTheMessagesThatNobodyAnnounced(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		bob, _ := h.dial("bob")
		received := inbox(bob)
		synctest.Wait()
		h.machines.fail(errors.New("connection refused"))
		message := protocol.New(ask(uuid.New(), uuid.New()))
		h.machines.mu.Lock()
		h.machines.store(h.machines.tokens["bob"], message)
		h.machines.mu.Unlock()
		time.Sleep(pingInterval + time.Second)
		wantNothing(t, received)
		h.machines.fail(nil)
		time.Sleep(pingInterval)
		wantMessage(t, received, message.ID)
	})
}

func TestQuestionsExpire(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		alice, bob := h.machines.tokens["alice"], h.machines.tokens["bob"]
		conn, _ := h.dial("alice")
		received := inbox(conn)
		synctest.Wait()
		failure := protocol.New(protocol.Update{Question: uuid.New(), State: protocol.StateFailed, Parts: []protocol.Part{{Text: "Nobody answered."}}})
		h.machines.mu.Lock()
		h.machines.store(alice, failure)
		h.machines.expired = [][]uuid.UUID{{bob}, {alice}} // Several groups at once.
		h.machines.mu.Unlock()
		wantNothing(t, received)

		start := time.Now()
		ctx, cancel := context.WithCancel(t.Context())
		stopped := make(chan struct{})
		go func() { h.server.expire(ctx, 72*time.Hour); close(stopped) }()
		wantMessage(t, received, failure.ID)
		h.machines.fail(errors.New("connection refused")) // It must survive this.
		time.Sleep(expiryInterval + time.Second)
		h.machines.fail(nil)
		time.Sleep(expiryInterval)
		cancel()
		<-stopped

		want := []time.Duration{0, 0, 0, expiryInterval, 2 * expiryInterval}
		if len(h.machines.expiries) != len(want) {
			t.Fatalf("%d searches, want %d", len(h.machines.expiries), len(want))
		}
		for i, after := range want {
			if got := h.machines.expiries[i]; !got.Equal(start.Add(after - 72*time.Hour)) {
				t.Errorf("search %d looks before %v, want %v", i, got, start.Add(after-72*time.Hour))
			}
		}
	})
}

func wantReceived(t *testing.T, conn *websocket.Conn, id uuid.UUID) protocol.Body {
	t.Helper()
	message := read(t, conn)
	if message.ID != id {
		t.Fatalf("received %+v, want the message %s", message, id)
	}
	return message.Body
}

// The whole path, with the real queries and a server that restarts between the steps.
func TestAConversationSurvivesRestarts(t *testing.T) {
	queries, team, asker, answerer, _ := people(t)
	// createMachine names each person after their token.
	question := protocol.New(protocol.Question{Team: team, Thread: uuid.New(), Teammate: answerer, Parts: []protocol.Part{{Text: "Why?"}}})
	answer := protocol.New(protocol.Update{Question: question.ID, State: protocol.StateCompleted, Parts: []protocol.Part{{Text: "The bank."}}})

	// during runs a step with a server that stops at the end.
	during := func(token string, step func(conn *websocket.Conn)) {
		t.Helper()
		address, stop := serveTCP(t, queries)
		conn := dial(t, address+protocol.ConnectPath, token, http.DefaultClient)
		step(conn)
		_ = conn.CloseNow()
		stop()
	}
	during(asker, func(conn *websocket.Conn) {
		for range 2 { // The confirmation can get lost.
			writeMessage(t, conn, question)
			wantConfirmed(t, conn, question.ID)
		}
	})
	during(answerer, func(conn *websocket.Conn) { wantReceived(t, conn, question.ID) })
	during(answerer, func(conn *websocket.Conn) {
		if body, ok := wantReceived(t, conn, question.ID).(protocol.Question); !ok || body.Teammate != asker {
			t.Errorf("received %+v, want the question with the name of the asker", body)
		}
		write(t, conn, protocol.Ack{ReplyTo: question.ID})
		writeMessage(t, conn, answer)
		wantConfirmed(t, conn, answer.ID)
	})
	during(asker, func(conn *websocket.Conn) {
		if body, ok := wantReceived(t, conn, answer.ID).(protocol.Update); !ok || body.Parts[0].Text != "The bank." {
			t.Errorf("received %+v, want the answer", body)
		}
		write(t, conn, protocol.Ack{ReplyTo: answer.ID})
		// The server handles the messages in order.
		wantUnknownTeam(t, conn, write(t, conn, protocol.Status{Team: uuid.New()}))
	})
	for _, token := range []string{asker, answerer} {
		during(token, func(conn *websocket.Conn) {
			wantUnknownTeam(t, conn, write(t, conn, protocol.Status{Team: uuid.New()}))
		})
	}
}

// people gives two people of one team, with the real database. Bob has two machines.
func people(t *testing.T) (queries *database.Store, team uuid.UUID, alice, bob, desk string) {
	t.Helper()
	queries = database.NewStore(newPool(t))
	alice, team = createMachine(t, queries)
	bob, _ = createMachine(t, queries)
	hash := sha256.Sum256([]byte(bob))
	machine, err := queries.FindActiveMachine(t.Context(), hash[:])
	if err != nil {
		t.Fatal(err)
	}
	if err := queries.AddTeamMember(t.Context(), store.AddTeamMemberParams{TeamID: team, UserID: machine.UserID, Role: "member"}); err != nil {
		t.Fatal(err)
	}
	desk = bob + "-desk"
	hash = sha256.Sum256([]byte(desk))
	if _, err := queries.CreateMachine(t.Context(), store.CreateMachineParams{UserID: machine.UserID, Name: "desk", TokenHash: hash[:]}); err != nil {
		t.Fatal(err)
	}
	return queries, team, alice, bob, desk
}

func questionTo(teammate string, team uuid.UUID) protocol.Message {
	return protocol.New(protocol.Question{Team: team, Thread: uuid.New(), Teammate: teammate, Parts: []protocol.Part{{Text: "Why?"}}})
}

// The one who asks changes their mind before the machine confirms the question.
func TestACancellationDoesNotBreakTheOrder(t *testing.T) {
	queries, team, alice, bob, _ := people(t)
	address, _ := serveTCP(t, queries)
	asker, answerer := dial(t, address+protocol.ConnectPath, alice, http.DefaultClient), dial(t, address+protocol.ConnectPath, bob, http.DefaultClient)
	defer func() { _, _ = asker.CloseNow(), answerer.CloseNow() }()
	first := questionTo(bob, team)
	cancels := protocol.New(protocol.Update{Question: first.ID, State: protocol.StateCanceled})
	second := questionTo(bob, team)
	for _, message := range []protocol.Message{first, cancels, second} {
		writeMessage(t, asker, message)
		wantConfirmed(t, asker, message.ID)
		if message.ID == first.ID {
			wantReceived(t, answerer, first.ID)
		}
	}
	write(t, answerer, protocol.Ack{ReplyTo: first.ID})
	wantReceived(t, answerer, cancels.ID)
	write(t, answerer, protocol.Ack{ReplyTo: cancels.ID})
	wantReceived(t, answerer, second.ID)
}

// slowConn receives a number of bytes per second.
type slowConn struct {
	net.Conn
	rate int
}

func (c slowConn) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	time.Sleep(time.Duration(n) * time.Second / time.Duration(c.rate))
	return n, err
}

// storeLarge makes a number of messages of almost the maximum size wait for a machine.
func (h *harness) storeLarge(token string, count int) []uuid.UUID {
	h.t.Helper()
	team := h.machines.join("alice")
	h.machines.mu.Lock()
	defer h.machines.mu.Unlock()
	ids := make([]uuid.UUID, count)
	for i := range ids {
		body := ask(team, uuid.New())
		body.Parts[0].Text = strings.Repeat("a", protocol.MaxSize-1000)
		message := protocol.New(body)
		h.machines.store(h.machines.tokens[token], message)
		ids[i] = message.ID
	}
	return ids
}

// takeAll receives and confirms messages without any delay.
func takeAll(t *testing.T, conn *websocket.Conn, ids []uuid.UUID) {
	t.Helper()
	conn.SetReadLimit(protocol.MaxSize)
	for _, id := range ids {
		wantReceived(t, conn, id)
		write(t, conn, protocol.Ack{ReplyTo: id})
	}
}

// offlineAfter waits until no machine is online.
func (h *harness) offlineAfter(limit time.Duration) time.Duration {
	start := time.Now()
	for h.online() > 0 && time.Since(start) < limit {
		time.Sleep(time.Second)
		synctest.Wait()
	}
	return time.Since(start)
}

// A laptop on a fast network receives what waited for it, confirms everything, and then
// disappears. Nothing is on its way anymore.
func TestAMachineThatDisappearsAfterABacklogGoesOfflineInTime(t *testing.T) {
	for name, count := range map[string]int{"without a backlog": 0, "after 20 large messages": 20} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				h := newHarness(t)
				ids := h.storeLarge("bob", count)
				conn, raw := h.dial("bob")
				takeAll(t, conn, ids)
				synctest.Wait()
				go drain(raw) // The network accepts the bytes, and nobody answers.
				limit := pingInterval + pingTimeout + protocol.MaxSize/protocol.SlowestNetwork*time.Second
				if took := h.offlineAfter(time.Hour); took > limit {
					t.Errorf("offline after %v, want %v at most", took, limit)
				}
			})
		})
	}
}

// The same backlog, but the machine stays and its token is revoked. It never answers a
// ping, and still sends messages.
func TestARevokedMachineCannotStayAfterABacklog(t *testing.T) {
	for name, count := range map[string]int{"without a backlog": 0, "after 20 large messages": 20} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				t.Cleanup(letClientsLeave) // Runs after the server stops.
				h := newHarness(t)
				ids := h.storeLarge("bob", count)
				conn, raw := h.dial("bob")
				takeAll(t, conn, ids)
				synctest.Wait()
				go drain(raw)
				go func() {
					_, data := encoded(t, protocol.Ack{ReplyTo: uuid.New()})
					for {
						if _, err := raw.Write(data); err != nil {
							return
						}
						time.Sleep(time.Second)
					}
				}()
				h.machines.revoke("bob")
				limit := pingInterval + pingTimeout + protocol.MaxSize/protocol.SlowestNetwork*time.Second + closeTimeout
				if took := h.offlineAfter(time.Hour); took > limit {
					t.Errorf("online for %v after its token was revoked, want %v at most", took, limit)
				}
			})
		})
	}
}

// bufferedConn is a slow network that accepts everything at once from the server, like a
// large TCP buffer.
type bufferedConn struct {
	net.Conn
	content *io.PipeReader
}

func newBufferedConn(conn net.Conn) bufferedConn {
	reader, writer := io.Pipe()
	chunks := make(chan []byte, 100_000)
	go func() {
		defer close(chunks)
		for {
			chunk := make([]byte, 4096)
			n, err := conn.Read(chunk)
			if err != nil {
				return
			}
			chunks <- chunk[:n]
		}
	}()
	go func() {
		for chunk := range chunks {
			_, _ = writer.Write(chunk)
		}
		_ = writer.Close()
	}()
	return bufferedConn{conn, reader}
}

func (c bufferedConn) Read(p []byte) (int, error) { return c.content.Read(p) }

func (c bufferedConn) Close() error {
	_ = c.content.Close()
	return c.Conn.Close()
}

// It is the other direction of TestALargeMessageOnASlowNetwork. If the machine is cut in
// the middle, the same message comes back on each connection, and blocks the others.
//
// A healthy machine reads at the documented 8 KiB per second and answers everything. It
// must never be cut, whenever the large messages arrive between two pings.
func TestALargeMessageAtAnyMomentDoesNotCutASlowMachine(t *testing.T) {
	for name, test := range map[string]struct {
		buffered bool
		after    time.Duration
		count    int
	}{
		"one, in the middle of an interval":                      {false, 15 * time.Second, 1},
		"five in a row":                                          {false, 0, 5},
		"one, in the middle of an interval, with a large buffer": {true, 15 * time.Second, 1},
		"five in a row, with a large buffer":                     {true, 0, 5},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				h := newHarness(t)
				client := &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
					conn, err := h.listener.Dial(ctx, network, address)
					if err == nil && test.buffered {
						conn = newBufferedConn(conn)
					}
					return slowConn{conn, protocol.SlowestNetwork}, err
				}}}
				conn := dial(t, address, "bob", client)
				defer func() { _ = conn.CloseNow() }()
				conn.SetReadLimit(protocol.MaxSize)
				received := make(chan uuid.UUID, test.count)
				cut := make(chan error, 1)
				go func() {
					for {
						_, data, err := conn.Read(context.Background())
						if err != nil {
							cut <- err
							return
						}
						message, err := protocol.Decode(data)
						if err != nil {
							cut <- err
							return
						}
						received <- message.ID
						if err := push(context.Background(), conn, protocol.New(protocol.Ack{ReplyTo: message.ID})); err != nil {
							cut <- err
							return
						}
					}
				}()
				time.Sleep(test.after)
				ids := h.storeLarge("bob", test.count)
				start := time.Now()
				h.server.connections.wake(h.machines.tokens["bob"])
				for i, id := range ids {
					select {
					case got := <-received:
						if got != id {
							t.Fatalf("message %d is %s, want %s", i, got, id)
						}
					case err := <-cut:
						t.Fatalf("cut after %v, with %d of %d messages received: %v", time.Since(start), i, test.count, err)
					case <-time.After(5 * time.Minute):
						t.Fatalf("message %d never arrived", i)
					}
				}
			})
		})
	}
}

// Only the confirmation of the message that is on its way lets the next one leave.
func TestOtherConfirmationsDoNotReleaseTheNextMessage(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		ids := h.questions(3)
		bob, _ := h.dial("bob")
		received := inbox(bob)
		wantMessage(t, received, ids[0])
		write(t, bob, protocol.Ack{ReplyTo: uuid.New()})
		write(t, bob, protocol.Error{Code: protocol.CodeInvalid, Message: "no"})
		write(t, bob, protocol.Error{ReplyTo: uuid.New(), Code: "made up", Message: "no"})
		time.Sleep(2 * pingInterval)
		wantNothing(t, received)

		// The confirmation comes twice, and the second one must not count for the next.
		write(t, bob, protocol.Ack{ReplyTo: ids[0]})
		write(t, bob, protocol.Ack{ReplyTo: ids[0]})
		wantMessage(t, received, ids[1])
		time.Sleep(2 * pingInterval)
		wantNothing(t, received)
		write(t, bob, protocol.Error{ReplyTo: ids[1], Code: "made up", Message: "no"})
		wantMessage(t, received, ids[2])
	})
}
