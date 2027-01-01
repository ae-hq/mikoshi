package server

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
	"uuid"

	"github.com/coder/websocket"

	"github.com/madaagain/mikoshi/internal/protocol"
	"github.com/madaagain/mikoshi/internal/server/database/store"
)

const (
	// nearLimit is a query that is almost canceled.
	nearLimit = queryTimeout - 100*time.Millisecond
	forever   = 1000 * time.Hour
	// readBuffer is how much net/http reads at once from a connection.
	readBuffer = 4096
)

// slowDatabase takes a time to answer about teams and to store messages, and gives up when
// the query is canceled, like Postgres.
type slowDatabase struct {
	Database
	member, accept atomic.Int64
	running, most  atomic.Int64
	asked          atomic.Int64
}

func (s *slowDatabase) wait(ctx context.Context, delay time.Duration) error {
	s.asked.Add(1)
	if running := s.running.Add(1); running > s.most.Load() {
		s.most.Store(running)
	}
	defer s.running.Add(-1)
	select {
	case <-time.After(delay):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *slowDatabase) IsTeamMember(ctx context.Context, arg store.IsTeamMemberParams) (bool, error) {
	if err := s.wait(ctx, time.Duration(s.member.Load())); err != nil {
		return false, err
	}
	return s.Database.IsTeamMember(ctx, arg)
}

func (s *slowDatabase) Accept(ctx context.Context, from store.Machine, message protocol.Message) (uuid.UUID, error) {
	if err := s.wait(ctx, time.Duration(s.accept.Load())); err != nil {
		return uuid.UUID{}, err
	}
	return s.Database.Accept(ctx, from, message)
}

func newSlowHarness(t *testing.T) (*harness, *slowDatabase) {
	t.Helper()
	h := newHarness(t)
	slow := &slowDatabase{Database: h.machines}
	h.server.database = slow
	return h, slow
}

// peer is a healthy client that answers pings and closes at once. Like TCP, it
// sends together the frames that wait for the server.
type peer struct {
	raw      net.Conn
	out      chan []byte
	refusals chan protocol.Error
	ended    chan ending
}

func newPeer(raw net.Conn) *peer {
	p := &peer{
		raw: raw, out: make(chan []byte, 10_000),
		refusals: make(chan protocol.Error, 10_000), ended: make(chan ending, 1),
	}
	done := make(chan struct{})
	go func() {
		for {
			select {
			case <-done:
				return
			case data := <-p.out:
				for range len(p.out) {
					data = append(data, <-p.out...)
				}
				if _, err := raw.Write(data); err != nil {
					return
				}
			}
		}
	}()
	go func() {
		defer close(done)
		code := noCode
		for {
			opcode, payload, err := readFrame(raw)
			if err != nil {
				p.ended <- ending{code, time.Now()}
				return
			}
			switch opcode {
			case pinging:
				p.out <- frame(final|ponging, payload)
			case closing:
				code = websocket.StatusCode(int(payload[0])<<8 | int(payload[1]))
				p.out <- frame(final|closing, payload)
			case text:
				message, err := protocol.Decode(payload)
				if refusal, ok := message.Body.(protocol.Error); ok && err == nil {
					p.refusals <- refusal
				}
			}
		}
	}()
	return p
}

func encoded(t *testing.T, body protocol.Body) (uuid.UUID, []byte) {
	t.Helper()
	message := protocol.New(body)
	data, err := protocol.Encode(message)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) <= 125 {
		return message.ID, frame(final|text, data)
	}
	// The short form of the size, which real clients use.
	header := []byte{final | text, 0x80 | 126, byte(len(data) >> 8), byte(len(data)), 0, 0, 0, 0} //nolint:gosec // The tests send small messages.
	return message.ID, append(header, data...)
}

func (p *peer) send(t *testing.T, body protocol.Body) uuid.UUID {
	t.Helper()
	id, data := encoded(t, body)
	p.out <- data
	return id
}

// burst is what the server reads at once when a machine sends many messages.
func burst(t *testing.T, body protocol.Body) (data []byte, count int) {
	t.Helper()
	for {
		_, next := encoded(t, body)
		if len(data)+len(next) > readBuffer {
			return data, count
		}
		data, count = append(data, next...), count+1
	}
}

// The pong of the machine waits behind the messages that it already sent.
func TestASlowDatabaseDoesNotCutAHealthyMachine(t *testing.T) {
	for name, test := range map[string]struct {
		query time.Duration
		burst bool
	}{
		"one message during a ping":              {nearLimit, false},
		"burst with queries of 100 milliseconds": {100 * time.Millisecond, true},
		"burst with queries of half a second":    {500 * time.Millisecond, true},
		"burst with queries near their limit":    {nearLimit, true},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				h, slow := newSlowHarness(t)
				team := h.machines.join("alice")
				_, raw := h.dial("alice")
				p := newPeer(raw)
				slow.member.Store(int64(test.query))
				start := time.Now()
				time.Sleep(pingInterval - time.Second)
				_, data := encoded(t, protocol.Status{Team: team})
				count := 1
				if test.burst {
					data, count = burst(t, protocol.Status{Team: team})
				}
				p.out <- data
				select {
				case got := <-p.ended:
					t.Errorf("cut with code %d after %v, %d of %d messages checked, want it to stay online",
						got.code, got.at.Sub(start), slow.asked.Load(), count)
				case <-time.After(5 * time.Minute):
				}
			})
		})
	}
}

func TestAFloodIsCheckedInOrderAndOneByOne(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h, slow := newSlowHarness(t)
		mine, foreign := h.machines.join("alice"), h.machines.join("bob")
		taken := uuid.New()
		h.machines.threads = map[uuid.UUID]uuid.UUID{taken: foreign}
		_, raw := h.dial("alice")
		p := newPeer(raw)
		slow.member.Store(int64(time.Millisecond))
		slow.accept.Store(int64(time.Millisecond))

		type refused struct {
			id   uuid.UUID
			code protocol.Code
		}
		var want []refused
		for range 1000 {
			p.send(t, protocol.Status{Team: mine})
			p.send(t, ask(mine, uuid.New()))
			p.send(t, protocol.Ack{ReplyTo: uuid.New()})
			want = append(want,
				refused{p.send(t, ask(foreign, taken)), protocol.CodeUnknownTeam},
				refused{p.send(t, ask(mine, taken)), protocol.CodeUnavailableThread})
		}
		time.Sleep(time.Minute)
		synctest.Wait()
		if len(p.refusals) != len(want) {
			t.Fatalf("%d refusals, want %d", len(p.refusals), len(want))
		}
		for i, refusal := range want {
			if got := <-p.refusals; got.ReplyTo != refusal.id || got.Code != refusal.code {
				t.Fatalf("refusal %d = %+v, want %+v", i, got, refusal)
			}
		}
		if most := slow.most.Load(); most != 1 {
			t.Errorf("%d queries at once for one machine, want 1", most)
		}
		if h.online() != 1 {
			t.Error("the machine is offline")
		}
	})
}

// hangs lists the messages that need a query, which can stay without an answer.
var hangs = map[string]func(*slowDatabase, uuid.UUID) protocol.Body{
	"status": func(s *slowDatabase, team uuid.UUID) protocol.Body {
		s.member.Store(int64(forever))
		return protocol.Status{Team: team}
	},
	"question": func(s *slowDatabase, team uuid.UUID) protocol.Body {
		s.accept.Store(int64(forever))
		return ask(team, uuid.New())
	},
}

func TestADatabaseThatHangsEndsTheConnection(t *testing.T) {
	for name, hang := range hangs {
		for _, revoke := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/revoked %t", name, revoke), func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					h, slow := newSlowHarness(t)
					team := h.machines.join("alice")
					_, raw := h.dial("alice")
					p := newPeer(raw)
					body := hang(slow, team)
					// The token is checked during the query.
					time.Sleep(pingInterval - time.Second)
					start := time.Now()
					p.send(t, body)
					synctest.Wait()
					if revoke {
						h.machines.revoke("alice")
					}
					got := wantEnded(t, p.ended)
					if took := got.at.Sub(start); got.code != uncheckable.code || took != queryTimeout {
						t.Errorf("closed with %d after %v, want %d after %v", got.code, took, uncheckable.code, queryTimeout)
					}
					if len(p.refusals) != 0 {
						t.Errorf("refusal = %+v, want none", <-p.refusals)
					}
					want := http.StatusSwitchingProtocols
					if revoke {
						want = http.StatusUnauthorized
					}
					conn, status, err := open(t, address, "alice", h.client())
					if status != want {
						t.Errorf("connecting again: status = %d, %v, want %d", status, err, want)
					}
					if conn != nil {
						_ = conn.CloseNow()
					}
				})
			})
		}
	}
}

func TestAClientThatLeavesDuringACheck(t *testing.T) {
	for name, many := range map[string]bool{"one message": false, "burst": true} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				h, slow := newSlowHarness(t)
				team := h.machines.join("alice")
				slow.member.Store(int64(nearLimit))
				_, raw := h.dial("alice")
				_, data := encoded(t, protocol.Status{Team: team})
				if many {
					data, _ = burst(t, protocol.Status{Team: team})
				}
				if _, err := raw.Write(data); err != nil {
					t.Fatal(err)
				}
				synctest.Wait()
				_ = raw.Close()
				start := time.Now()
				limit := pingInterval + pingTimeout // The promise of the API reference.
				for handlers() > 0 && time.Since(start) < 5*time.Minute {
					time.Sleep(time.Second)
					synctest.Wait()
				}
				if took := time.Since(start); took > limit || h.online() != 0 {
					t.Errorf("%d machines online, and handled for %v, want %v at most", h.online(), took, limit)
				}
			})
		})
	}
}

// The messages of a revoked machine must not keep it online. The ones that name no
// team do not depend on the queries about teams.
func TestARevokedOwnerWhoStillSends(t *testing.T) {
	question := uuid.New()
	content := []protocol.Part{{Text: "Only for one bank."}}
	for name, body := range map[string]func(team uuid.UUID) protocol.Body{
		"detail": func(uuid.UUID) protocol.Body { return protocol.Detail{Question: question, Parts: content} },
		"update": func(uuid.UUID) protocol.Body {
			return protocol.Update{Question: question, State: protocol.StateCompleted, Parts: content}
		},
		"ack":    func(uuid.UUID) protocol.Body { return protocol.Ack{ReplyTo: question} },
		"status": func(team uuid.UUID) protocol.Body { return protocol.Status{Team: team} },
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				h, slow := newSlowHarness(t)
				team := h.machines.join("bob")
				if name != "status" {
					slow.member.Store(int64(forever))
				}
				_, raw := h.dial("bob")
				p := newPeer(raw)
				send := func(during time.Duration) *ending {
					for start := time.Now(); time.Since(start) < during; time.Sleep(100 * time.Millisecond) {
						p.send(t, body(team))
						select {
						case got := <-p.ended:
							return &got
						default:
						}
					}
					return nil
				}
				if got := send(10 * time.Minute); got != nil {
					t.Fatalf("closed with %d before the token is revoked", got.code)
				}
				h.machines.revoke("bob")
				start := time.Now()
				got := send(10 * time.Minute)
				if got == nil {
					t.Fatal("the connection is still open")
				}
				if took := got.at.Sub(start); got.code != revoked.code || took > pingInterval {
					t.Errorf("closed with %d after %v, want %d after %v at most", got.code, took, revoked.code, pingInterval)
				}
			})
		})
	}
}

// hangingDatabase never answers some queries until they are canceled.
type hangingDatabase struct {
	Database
	next, delivered, expire atomic.Bool
}

func hang(ctx context.Context, hangs *atomic.Bool) error {
	if !hangs.Load() {
		return nil
	}
	<-ctx.Done()
	return ctx.Err()
}

func (d *hangingDatabase) Next(ctx context.Context, to store.Machine, takesQuestions bool) (protocol.Message, error) {
	if err := hang(ctx, &d.next); err != nil {
		return protocol.Message{}, err
	}
	return d.Database.Next(ctx, to, takesQuestions)
}

func (d *hangingDatabase) Delivered(ctx context.Context, to store.Machine, message uuid.UUID) error {
	if err := hang(ctx, &d.delivered); err != nil {
		return err
	}
	return d.Database.Delivered(ctx, to, message)
}

func (d *hangingDatabase) Expire(ctx context.Context, before time.Time) ([]uuid.UUID, error) {
	if err := hang(ctx, &d.expire); err != nil {
		return nil, err
	}
	return d.Database.Expire(ctx, before)
}

func TestADatabaseThatHangsDuringADelivery(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		slow := &hangingDatabase{Database: h.machines}
		h.server.database = slow
		ids := h.questions(2)
		slow.next.Store(true)
		conn, _ := h.dial("bob")
		received := inbox(conn)
		time.Sleep(10 * time.Minute)
		if h.online() != 1 {
			t.Fatal("the machine is offline because its messages cannot be read")
		}
		slow.next.Store(false)
		time.Sleep(pingInterval + queryTimeout)
		wantMessage(t, received, ids[0])

		// The confirmation is not stored, so the same message comes back.
		slow.delivered.Store(true)
		write(t, conn, protocol.Ack{ReplyTo: ids[0]})
		time.Sleep(queryTimeout + time.Second)
		if _, open := <-received; open {
			t.Error("a message left before the previous one was confirmed")
		}
		slow.delivered.Store(false)
		conn, _ = h.dial("bob")
		received = inbox(conn)
		wantMessage(t, received, ids[0])
		write(t, conn, protocol.Ack{ReplyTo: ids[0]})
		wantMessage(t, received, ids[1])
	})
}

// Some clients never read, and the database does not answer anymore.
func TestServeStopsInTimeDuringTheDeliveries(t *testing.T) {
	for name, hangs := range map[string]bool{"clients that never read": false, "a database that hangs": true} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				t.Cleanup(letClientsLeave)
				machines := &fakeDatabase{tokens: map[string]uuid.UUID{}}
				slow := &hangingDatabase{Database: machines}
				slow.next.Store(hangs)
				slow.expire.Store(hangs)
				listener, stop := startServe(t, slow)
				for range 5 {
					token, person := uuid.New().String(), uuid.New()
					large := ask(uuid.New(), uuid.New())
					large.Parts[0].Text = strings.Repeat("a", protocol.MaxSize-1000)
					machines.mu.Lock()
					machines.tokens[token] = person
					machines.store(person, protocol.New(large))
					machines.mu.Unlock()
					raw := pipe(t, listener)
					connectRaw(t, raw, token)
					if _, _, err := readFrame(raw); err != nil { // The hello.
						t.Fatal(err)
					}
				}
				synctest.Wait()
				start := time.Now()
				if err := <-stop(); err != nil {
					t.Errorf("Serve() = %v, want nil", err)
				}
				if took := time.Since(start); took > shutdownTimeout {
					t.Errorf("stopped after %v, want %v at most", took, shutdownTimeout)
				}
				if got := handlers(); got != 0 {
					t.Errorf("%d connections still handled after Serve", got)
				}
			})
		})
	}
}
