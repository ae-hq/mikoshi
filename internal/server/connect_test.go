package server

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
	"uuid"

	"github.com/coder/websocket"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/madaagain/mikoshi/internal/memorynet"
	"github.com/madaagain/mikoshi/internal/protocol"
	"github.com/madaagain/mikoshi/internal/server/database"
	"github.com/madaagain/mikoshi/internal/server/database/databasetest"
	"github.com/madaagain/mikoshi/internal/server/database/store"
)

// address leads to the server in memory.
const address = "http://mikoshi.test/api/connect"

// fakeDatabase replaces the database in the tests that control the clock.
type fakeDatabase struct {
	// What these tests do not call. The accounts are tested with the real database.
	Database
	mu     sync.Mutex
	tokens map[string]uuid.UUID
	err    error
	// The person has the same ID as their machine, unless owners says otherwise.
	owners  map[uuid.UUID]uuid.UUID
	members map[store.IsTeamMemberParams]bool
	// threads gives the team of each thread.
	threads map[uuid.UUID]uuid.UUID
	// pending holds the messages that wait for each person.
	pending map[uuid.UUID][]protocol.Message
	// asked gives who asked each question.
	asked map[uuid.UUID]uuid.UUID
	// expiries holds the limits that the server gave, and expired the next answers.
	expiries []time.Time
	expired  [][]uuid.UUID
}

func (f *fakeDatabase) FindActiveMachine(_ context.Context, hash []byte) (store.Machine, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return store.Machine{}, f.err
	}
	for token, id := range f.tokens {
		if sum := sha256.Sum256([]byte(token)); bytes.Equal(sum[:], hash) {
			if owner, ok := f.owners[id]; ok {
				return store.Machine{ID: id, UserID: owner}, nil
			}
			return store.Machine{ID: id, UserID: id}, nil
		}
	}
	return store.Machine{}, pgx.ErrNoRows
}

// FindSession gives the same cookies as tokens.
func (f *fakeDatabase) FindSession(ctx context.Context, hash []byte) (store.User, error) {
	machine, err := f.FindActiveMachine(ctx, hash)
	return store.User{ID: machine.UserID, Username: "ada"}, err
}

func (f *fakeDatabase) Forget(context.Context) error { return nil }

func (f *fakeDatabase) IsTeamMember(_ context.Context, member store.IsTeamMemberParams) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.members[member], f.err
}

// Accept only knows the rules that these tests need. The real ones are tested with
// the database.
func (f *fakeDatabase) Accept(_ context.Context, from store.Machine, message protocol.Message) (uuid.UUID, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return uuid.UUID{}, f.err
	}
	var recipient uuid.UUID
	switch body := message.Body.(type) {
	case protocol.Question:
		if !f.members[store.IsTeamMemberParams{TeamID: body.Team, UserID: from.UserID}] {
			return recipient, database.UnknownTeam(message.ID)
		}
		if team, exists := f.threads[body.Thread]; exists && team != body.Team {
			return recipient, protocol.Error{ReplyTo: message.ID, Code: protocol.CodeUnavailableThread, Message: "no"}
		}
		recipient = f.tokens[body.Teammate]
		if f.asked == nil {
			f.asked = map[uuid.UUID]uuid.UUID{}
		}
		f.asked[message.ID] = from.UserID
	case protocol.Update:
		asker, exists := f.asked[body.Question]
		if !exists {
			return recipient, protocol.Error{ReplyTo: message.ID, Code: protocol.CodeUnknownQuestion, Message: "no"}
		}
		recipient = asker
	default:
		return recipient, protocol.Error{ReplyTo: message.ID, Code: protocol.CodeUnknownQuestion, Message: "no"}
	}
	f.store(recipient, message)
	return recipient, nil
}

func (f *fakeDatabase) store(recipient uuid.UUID, message protocol.Message) {
	if f.pending == nil {
		f.pending = map[uuid.UUID][]protocol.Message{}
	}
	f.pending[recipient] = append(f.pending[recipient], message)
}

func (f *fakeDatabase) Next(_ context.Context, to store.Machine, takesQuestions bool) (protocol.Message, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return protocol.Message{}, f.err
	}
	for _, message := range f.pending[to.UserID] {
		if _, question := message.Body.(protocol.Question); takesQuestions || !question {
			return message, nil
		}
	}
	return protocol.Message{}, database.ErrNoMessage
}

func (f *fakeDatabase) Delivered(_ context.Context, to store.Machine, id uuid.UUID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if waiting := f.pending[to.UserID]; len(waiting) > 0 {
		f.pending[to.UserID] = slices.DeleteFunc(waiting, func(message protocol.Message) bool { return message.ID == id })
	}
	return f.err
}

func (f *fakeDatabase) Expire(_ context.Context, before time.Time) ([]uuid.UUID, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.expiries = append(f.expiries, before)
	if f.err != nil || len(f.expired) == 0 {
		return nil, f.err
	}
	askers := f.expired[0]
	f.expired = f.expired[1:]
	return askers, nil
}

func (f *fakeDatabase) ListTeams(_ context.Context, person uuid.UUID) ([]store.ListTeamsRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var teams []store.ListTeamsRow
	for member := range f.members {
		if member.UserID == person {
			teams = append(teams, store.ListTeamsRow{ID: member.TeamID, Name: "Payments"})
		}
	}
	return teams, f.err
}

func (f *fakeDatabase) ListTeammates(_ context.Context, asked store.ListTeammatesParams) ([]store.ListTeammatesRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var teammates []store.ListTeammatesRow
	for member := range f.members {
		if member.TeamID == asked.TeamID && member.UserID != asked.PersonID {
			teammates = append(teammates, store.ListTeammatesRow{ID: member.UserID, Username: "teammate"})
		}
	}
	return teammates, f.err
}

// Thread knows no rule. The real ones are tested with the database.
func (f *fakeDatabase) Thread(_ context.Context, _, _, id uuid.UUID, _ *uuid.UUID) (protocol.Thread, error) {
	return protocol.Thread{ID: id}, nil
}

func (f *fakeDatabase) Close(_ context.Context, _, _, id uuid.UUID) (protocol.Thread, error) {
	return protocol.Thread{ID: id, Closed: true}, nil
}

// join adds the owner of a token to a new team, and returns the ID of the team.
func (f *fakeDatabase) join(token string) uuid.UUID {
	f.mu.Lock()
	defer f.mu.Unlock()
	team := uuid.New()
	if f.members == nil {
		f.members = map[store.IsTeamMemberParams]bool{}
	}
	f.members[store.IsTeamMemberParams{TeamID: team, UserID: f.tokens[token]}] = true
	return team
}

func (f *fakeDatabase) leave(token string, team uuid.UUID) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.members, store.IsTeamMemberParams{TeamID: team, UserID: f.tokens[token]})
}

func (f *fakeDatabase) revoke(token string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.tokens, token)
}

func (f *fakeDatabase) fail(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = err
}

// harness is a server in memory where the token "alice" and "bob" are valid.
type harness struct {
	t        *testing.T
	server   *server
	machines *fakeDatabase
	listener *memorynet.Listener
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	machines := &fakeDatabase{tokens: map[string]uuid.UUID{"alice": uuid.New(), "bob": uuid.New()}}
	h := &harness{
		t: t, server: newServer(machines, Settings{}), machines: machines,
		listener: memorynet.Listen(),
	}
	httpServer := h.server.httpServer()
	go func() { _ = httpServer.Serve(h.listener) }()
	t.Cleanup(func() {
		h.server.connections.stop()
		_ = httpServer.Close()
		h.server.connections.wait(context.Background())
	})
	return h
}

// dial connects with a token, and reads the hello of the server.
func (h *harness) dial(token string) (*websocket.Conn, net.Conn) {
	h.t.Helper()
	var raw net.Conn
	client := &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
		conn, err := h.listener.Dial(ctx, network, address)
		raw = conn
		return conn, err
	}}}
	conn := dial(h.t, address, token, client)
	h.t.Cleanup(func() { _ = raw.Close() })
	return conn, raw
}

// client connects to the server in memory.
func (h *harness) client() *http.Client {
	return &http.Client{Transport: &http.Transport{DialContext: h.listener.Dial}}
}

func (h *harness) online() int {
	h.server.connections.mu.Lock()
	defer h.server.connections.mu.Unlock()
	return len(h.server.connections.online)
}

// open sends a token and returns the status of the response.
func open(t *testing.T, address, token string, client *http.Client) (*websocket.Conn, int, error) {
	t.Helper()
	conn, response, err := websocket.Dial(t.Context(), address, &websocket.DialOptions{
		HTTPClient: client, HTTPHeader: http.Header{"Authorization": {"Bearer " + token}},
	})
	if response == nil {
		return nil, 0, err
	}
	if response.Body != nil { // There is none after a success.
		_ = response.Body.Close()
	}
	return conn, response.StatusCode, err
}

func dial(t *testing.T, address, token string, client *http.Client) *websocket.Conn {
	t.Helper()
	conn, _, err := open(t, address, token, client)
	if err != nil {
		t.Fatal(err)
	}
	if hello, ok := read(t, conn).Body.(protocol.Hello); !ok {
		t.Fatalf("the first message is %+v, want a hello", hello)
	}
	return conn
}

func read(t *testing.T, conn *websocket.Conn) protocol.Message {
	t.Helper()
	_, data, err := conn.Read(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	message, err := protocol.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	return message
}

// answerPings reads until the connection ends, and returns the close code.
func answerPings(conn *websocket.Conn) <-chan websocket.StatusCode {
	code := make(chan websocket.StatusCode, 1)
	go func() {
		for {
			if _, _, err := conn.Read(context.Background()); err != nil {
				code <- websocket.CloseStatus(err)
				return
			}
		}
	}()
	return code
}

// wantClosed fails if the connection does not end within a minute with a code.
func wantClosed(t *testing.T, code <-chan websocket.StatusCode, want websocket.StatusCode) {
	t.Helper()
	select {
	case got := <-code:
		if got != want {
			t.Errorf("close code = %d, want %d", got, want)
		}
	case <-time.After(time.Minute):
		t.Fatalf("the connection is still open, want close code %d", want)
	}
}

// drain receives everything and answers nothing, not even a ping.
func drain(conn net.Conn) { _, _ = io.Copy(io.Discard, conn) }

func status(t *testing.T, handler http.Handler, header http.Header) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/connect?token=alice&access_token=alice", nil)
	request.Header = header
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func TestATokenIsRefusedBeforeTheUpgrade(t *testing.T) {
	handler := newServer(&fakeDatabase{tokens: map[string]uuid.UUID{"alice": uuid.New()}}, Settings{}).handler()
	tests := map[string][]string{
		"missing":           nil,
		"empty":             {""},
		"scheme alone":      {"Bearer"},
		"empty token":       {"Bearer "},
		"other scheme":      {"Basic alice"},
		"no scheme":         {"alice"},
		"unknown":           {"Bearer mallory"},
		"extra space":       {"Bearer  alice"},
		"two headers":       {"Bearer alice", "Bearer alice"},
		"other case":        {"Bearer Alice"},
		"hash of the token": {"Bearer 2bd806c97f0e00af1a1fc3328fa763a9269723c8db8fac4f93af71db186d6e90"},
	}
	var body string
	for name, authorization := range tests {
		t.Run(name, func(t *testing.T) {
			header := http.Header{"Connection": {"Upgrade"}, "Upgrade": {"websocket"}, "Sec-Websocket-Version": {"13"}, "Sec-Websocket-Key": {"dGhlIHNhbXBsZSBub25jZQ=="}}
			if authorization != nil {
				header["Authorization"] = authorization
			}
			response := status(t, handler, header)
			if response.Code != http.StatusUnauthorized || response.Header().Get("WWW-Authenticate") != "Bearer" {
				t.Errorf("status = %d, headers = %v, want 401 and Bearer", response.Code, response.Header())
			}
			if body == "" {
				body = response.Body.String()
			}
			if response.Body.String() != body {
				t.Errorf("body = %q, want the same as the others, %q", response.Body, body)
			}
		})
	}
}

func TestAValidTokenNeedsAWebSocketFromTheSameSite(t *testing.T) {
	handler := newServer(&fakeDatabase{tokens: map[string]uuid.UUID{"alice": uuid.New()}}, Settings{}).handler()
	if got := status(t, handler, http.Header{"Authorization": {"bearer alice"}}).Code; got != http.StatusUpgradeRequired {
		t.Errorf("without an upgrade: status = %d, want 426", got)
	}
	got := status(t, handler, http.Header{
		"Authorization": {"Bearer alice"}, "Origin": {"https://evil.test"},
		"Connection": {"Upgrade"}, "Upgrade": {"websocket"}, "Sec-Websocket-Version": {"13"}, "Sec-Websocket-Key": {"dGhlIHNhbXBsZSBub25jZQ=="},
	}).Code
	if got != http.StatusForbidden {
		t.Errorf("from another site: status = %d, want 403", got)
	}
}

// A client gives up for good when its token is refused, so a broken database must
// not look like a refusal. The logs must not show the token either.
func TestABrokenDatabaseIsNotARefusal(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	handler := newServer(&fakeDatabase{err: errors.New("connection refused")}, Settings{}).handler()
	response := status(t, handler, http.Header{"Authorization": {"Bearer s3cret"}})
	if response.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503", response.Code)
	}
	if !strings.Contains(logs.String(), "connection refused") {
		t.Errorf("logs = %q, want the error", &logs)
	}
	sum := sha256.Sum256([]byte("s3cret"))
	for _, secret := range []string{"s3cret", string(sum[:])} {
		if strings.Contains(logs.String()+response.Body.String(), secret) {
			t.Errorf("the token leaks: logs = %q, body = %q", &logs, response.Body)
		}
	}
	if strings.Contains(response.Body.String(), "refused") {
		t.Errorf("body = %q, want no detail about the database", response.Body)
	}
}

func TestASilentMachineGoesOffline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		_, raw := h.dial("alice")
		go drain(raw)
		start := time.Now()
		for h.online() == 1 && time.Since(start) < time.Minute {
			time.Sleep(time.Second)
			synctest.Wait()
		}
		if took := time.Since(start); took != pingInterval+pingTimeout {
			t.Errorf("offline after %v, want %v", took, pingInterval+pingTimeout)
		}
	})
}

func TestAMachineThatAnswersStaysOnline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		conn, _ := h.dial("alice")
		code := answerPings(conn)
		time.Sleep(24 * time.Hour)
		if h.online() != 1 {
			t.Fatal("the machine is offline")
		}
		h.server.connections.stop()
		wantClosed(t, code, stopping.code)
	})
}

func TestARevokedTokenEndsTheOpenConnection(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		alice, _ := h.dial("alice")
		bob, _ := h.dial("bob")
		aliceCode, _ := answerPings(alice), answerPings(bob)

		h.machines.fail(errors.New("connection refused"))
		time.Sleep(2 * pingInterval)
		if h.online() != 2 {
			t.Fatal("a broken database disconnects the machines")
		}
		h.machines.fail(nil)
		h.machines.revoke("alice")
		start := time.Now()
		wantClosed(t, aliceCode, revoked.code)
		if took := time.Since(start); took > pingInterval {
			t.Errorf("closed after %v, want %v at most", took, pingInterval)
		}
		synctest.Wait()
		if h.online() != 1 {
			t.Errorf("%d machines online, want bob only", h.online())
		}
	})
}

func TestAConnectionEndsWhenItsTokenCannotBeChecked(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		conn, _ := h.dial("alice")
		code := answerPings(conn)
		h.machines.fail(errors.New("connection refused"))
		start := time.Now()
		select {
		case got := <-code:
			if took := time.Since(start); got != uncheckable.code || took != checkLimit {
				t.Errorf("closed with %d after %v, want %d after %v", got, took, uncheckable.code, checkLimit)
			}
		case <-time.After(2 * checkLimit):
			t.Error("the connection is still open")
		}
	})
}

func TestAnErrorNeverGetsAnErrorInReturn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		conn, _ := h.dial("alice")
		for _, message := range []string{`{"version":1,"type":"error"}`, "nonsense"} {
			if err := conn.Write(t.Context(), websocket.MessageText, []byte(message)); err != nil {
				t.Fatal(err)
			}
		}
		if refusal, ok := read(t, conn).Body.(protocol.Error); !ok || refusal.Message != "this is not a JSON message" {
			t.Errorf("first answer = %+v, want the one to the second message", refusal)
		}
	})
}

// Nobody needs a token to send one of these.
func TestAPlainRequestCannotHoldAConnection(t *testing.T) {
	for name, test := range map[string]struct {
		request string
		limit   time.Duration
	}{
		"half a request":       {"GET /healthz HTTP/1.1\r\nHost:", readTimeout},
		"body that never ends": {"GET /api/connect HTTP/1.1\r\nHost: a\r\nContent-Length: 100\r\n\r\n", readTimeout},
		"silence afterwards":   {"GET /healthz HTTP/1.1\r\nHost: a\r\n\r\n", idleTimeout},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				h := newHarness(t)
				raw, err := h.listener.Dial(t.Context(), "", "")
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = raw.Close() })
				closed := make(chan struct{})
				go func() { drain(raw); close(closed) }()
				if _, err := raw.Write([]byte(test.request)); err != nil {
					t.Fatal(err)
				}
				select {
				case <-closed:
				case <-time.After(test.limit + time.Second):
					t.Errorf("the connection is still open after %v", test.limit)
				}
			})
		})
	}
}

func TestANewConnectionReplacesThePreviousOne(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		first, _ := h.dial("alice")
		bob, _ := h.dial("bob")
		firstCode, bobCode := answerPings(first), answerPings(bob)
		second, _ := h.dial("alice")
		secondCode := answerPings(second)
		wantClosed(t, firstCode, replaced.code)
		time.Sleep(time.Hour)
		if h.online() != 2 {
			t.Errorf("%d machines online, want 2", h.online())
		}
		select {
		case <-secondCode:
			t.Error("the new connection is closed too")
		case <-bobCode:
			t.Error("the connection of another machine is closed")
		default:
		}
	})
}

func TestOnlyOneOfManyConnectionsAtOnceSurvives(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		const count = 20
		codes := make(chan websocket.StatusCode, count)
		for range count {
			go func() {
				conn, _, err := open(t, address, "alice", h.client())
				if err != nil {
					t.Error(err)
					return
				}
				codes <- <-answerPings(conn)
			}()
		}
		time.Sleep(time.Hour)
		if h.online() != 1 || len(codes) != count-1 {
			t.Errorf("%d machines online and %d closed, want 1 and %d", h.online(), len(codes), count-1)
		}
		for range len(codes) {
			if got := <-codes; got != replaced.code {
				t.Errorf("close code = %d, want %d", got, replaced.code)
			}
		}
	})
}

func TestTheSizeOfAMessageIsLimited(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		conn, _ := h.dial("alice")
		largest := bytes.Repeat([]byte("a"), protocol.MaxSize)
		if err := conn.Write(t.Context(), websocket.MessageText, largest); err != nil {
			t.Fatal(err)
		}
		if refusal, ok := read(t, conn).Body.(protocol.Error); !ok || refusal.Code != protocol.CodeInvalid {
			t.Errorf("answer = %+v, want %s", refusal, protocol.CodeInvalid)
		}
		code := answerPings(conn)
		_ = conn.Write(t.Context(), websocket.MessageText, append(largest, 'a'))
		wantClosed(t, code, websocket.StatusMessageTooBig)
	})
}

func TestAnotherVersionOfTheProtocolEndsTheConnection(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		conn, _ := h.dial("alice")
		message := `{"version":1,"type":"hello","id":"0197a3c2-7b1e-7c4d-9a52-3f6e8d1b2c4a","body":{}}`
		if err := conn.Write(t.Context(), websocket.MessageText, []byte(message)); err != nil {
			t.Fatal(err)
		}
		if refusal, ok := read(t, conn).Body.(protocol.Error); !ok || refusal.Code != protocol.CodeUnsupportedVersion {
			t.Errorf("answer = %+v, want %s", refusal, protocol.CodeUnsupportedVersion)
		}
		wantClosed(t, answerPings(conn), unsupportedVersion.code)
	})
}

// The client sends messages that need an answer, and never reads the answers.
func TestASlowClientIsCutOff(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		conn, _ := h.dial("alice")
		start := time.Now()
		if err := conn.Write(t.Context(), websocket.MessageText, []byte("nonsense")); err != nil {
			t.Fatal(err)
		}
		h.server.connections.open.Wait()
		if took := time.Since(start); took != sendTimeout {
			t.Errorf("cut off after %v, want %v", took, sendTimeout)
		}
	})
}

// The client announces a message that it never sends, right when the server
// starts to close the connection.
func TestAClientCannotHoldAConnectionThatCloses(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		conn, raw := h.dial("alice")
		message := `{"version":1,"type":"hello","id":"0197a3c2-7b1e-7c4d-9a52-3f6e8d1b2c4a","body":{}}`
		if err := conn.Write(t.Context(), websocket.MessageText, []byte(message)); err != nil {
			t.Fatal(err)
		}
		go func() {
			// A masked text frame of 100 bytes, without its content.
			_, _ = raw.Write([]byte{0x81, 0x80 | 100, 1, 2, 3, 4})
		}()
		go drain(raw)
		start := time.Now()
		h.server.connections.open.Wait()
		if took := time.Since(start); took > closeTimeout {
			t.Errorf("closed after %v, want %v at most", took, closeTimeout)
		}
	})
}

func write(t *testing.T, conn *websocket.Conn, body protocol.Body) uuid.UUID {
	t.Helper()
	message := protocol.New(body)
	writeMessage(t, conn, message)
	return message.ID
}

func writeMessage(t *testing.T, conn *websocket.Conn, message protocol.Message) {
	t.Helper()
	if err := push(t.Context(), conn, message); err != nil {
		t.Fatal(err)
	}
}

func ask(team, thread uuid.UUID) protocol.Question {
	return protocol.Question{Team: team, Thread: thread, Teammate: "bob", Parts: []protocol.Part{{Text: "Why?"}}}
}

// wantConfirmed reads the next message.
func wantConfirmed(t *testing.T, conn *websocket.Conn, id uuid.UUID) {
	t.Helper()
	if got := read(t, conn).Body; got != (protocol.Ack{ReplyTo: id}) {
		t.Errorf("answer = %+v, want a confirmation of the message %s", got, id)
	}
}

// wantUnknownTeam reads the next message. The server answers in order, so the ones sent
// before were accepted. It returns the text of the refusal.
func wantUnknownTeam(t *testing.T, conn *websocket.Conn, id uuid.UUID) (text string) {
	t.Helper()
	refusal, ok := read(t, conn).Body.(protocol.Error)
	if !ok || refusal.ReplyTo != id || refusal.Code != protocol.CodeUnknownTeam {
		t.Errorf("answer = %+v, want %s for the message %s", refusal, protocol.CodeUnknownTeam, id)
	}
	return refusal.Message
}

func TestOneConnectionServesEveryTeamOfAPerson(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		first, second, foreign := h.machines.join("alice"), h.machines.join("alice"), h.machines.join("bob")
		conn, _ := h.dial("alice")
		for _, team := range []uuid.UUID{first, second} {
			write(t, conn, protocol.Status{Team: team})
			wantConfirmed(t, conn, write(t, conn, ask(team, uuid.New())))
		}

		// Both teams must look the same from outside.
		var messages []string
		for _, team := range []uuid.UUID{foreign, uuid.New()} {
			messages = append(messages,
				wantUnknownTeam(t, conn, write(t, conn, protocol.Status{Team: team})),
				wantUnknownTeam(t, conn, write(t, conn, ask(team, uuid.New()))))
		}
		for _, message := range messages {
			if message != messages[0] {
				t.Errorf("messages = %q, want the same one", messages)
			}
		}
	})
}

func TestLeavingATeamTakesEffectOnAnOpenConnection(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		left, kept := h.machines.join("alice"), h.machines.join("alice")
		conn, _ := h.dial("alice")
		write(t, conn, protocol.Status{Team: left})
		synctest.Wait()

		h.machines.leave("alice", left)
		wantUnknownTeam(t, conn, write(t, conn, protocol.Status{Team: left}))
		write(t, conn, protocol.Status{Team: kept})
		wantUnknownTeam(t, conn, write(t, conn, ask(left, uuid.New())))
		if h.online() != 1 {
			t.Error("the machine is offline, want it to serve its other team")
		}
	})
}

// A refusal would make the machine give up on a valid message.
func TestAMessageThatCannotBeCheckedIsNotRefused(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		team := h.machines.join("alice")
		conn, _ := h.dial("alice")
		h.machines.fail(errors.New("connection refused"))
		write(t, conn, protocol.Status{Team: team})
		_, data, err := conn.Read(t.Context())
		if got := websocket.CloseStatus(err); got != uncheckable.code {
			t.Errorf("answer = %s, %v, want close code %d", data, err, uncheckable.code)
		}
	})
}

func TestStoppingRefusesNewConnections(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		h.server.connections.stop()
		_, got, err := open(t, address, "alice", h.client())
		if got != http.StatusServiceUnavailable || h.online() != 0 {
			t.Errorf("status = %d, %v, with %d machines online, want 503 and 0", got, err, h.online())
		}
	})
}

// These are the only tests where the token, the teams and the questions go through
// the real queries.
func newPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	databaseURL := databasetest.New(t)
	if _, err := database.Migrate(t.Context(), databaseURL); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(t.Context(), databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// serveTCP runs the server until the returned function stops it.
func serveTCP(t *testing.T, database Database) (address string, stop func()) {
	t.Helper()
	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.WithoutCancel(t.Context()))
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, listener, database, Settings{QuestionExpiry: time.Hour}) }()
	stop = sync.OnceFunc(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("Serve() = %v, want nil", err)
			}
		case <-time.After(2 * closeTimeout):
			t.Error("Serve() did not stop")
		}
	})
	t.Cleanup(stop)
	return "http://" + listener.Addr().String(), stop
}

func TestServeWithTheDatabase(t *testing.T) {
	pool := newPool(t)
	queries := database.NewStore(pool)
	valid, team := createMachine(t, queries)
	old, foreign := createMachine(t, queries)
	oldHash := sha256.Sum256([]byte(old))
	if _, err := pool.Exec(t.Context(), "update machines set revoked_at = now() where token_hash = $1", oldHash[:]); err != nil {
		t.Fatal(err)
	}
	server, stop := serveTCP(t, queries)
	url := server + protocol.ConnectPath

	for name, token := range map[string]string{"revoked": old, "unknown": rand.Text()} {
		if _, got, err := open(t, url, token, http.DefaultClient); got != http.StatusUnauthorized {
			t.Errorf("%s token: status = %d, %v, want 401", name, got, err)
		}
	}
	response, err := http.DefaultClient.Do(teamsRequest(t, server, valid))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	wantTeams(t, response, protocol.Team{ID: team, Name: "Payments"})
	conn := dial(t, url, valid, http.DefaultClient)
	write(t, conn, protocol.Status{Team: team})
	wantUnknownTeam(t, conn, write(t, conn, protocol.Status{Team: foreign}))
	code := answerPings(conn)
	go stop()
	wantClosed(t, code, stopping.code)
}

// createMachine adds a machine with its own team, and returns its token and the ID of the team.
func createMachine(t *testing.T, queries *database.Store) (string, uuid.UUID) {
	t.Helper()
	token := rand.Text()
	user, err := queries.CreateUser(t.Context(), store.CreateUserParams{Username: token, Email: strings.ToLower(token) + "@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	team, err := queries.CreateTeam(t.Context(), "Payments")
	if err != nil {
		t.Fatal(err)
	}
	if err := queries.AddTeamMember(t.Context(), store.AddTeamMemberParams{TeamID: team.ID, UserID: user.ID, Role: "owner"}); err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256([]byte(token))
	if _, err := queries.CreateMachine(t.Context(), store.CreateMachineParams{
		UserID: user.ID, Name: "laptop", TokenHash: hash[:],
	}); err != nil {
		t.Fatal(err)
	}
	return token, team.ID
}
