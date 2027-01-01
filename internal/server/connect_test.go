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
	mu     sync.Mutex
	tokens map[string]uuid.UUID
	err    error
	// The person has the same ID as their machine.
	members map[store.IsTeamMemberParams]bool
	// threads gives the team of each thread.
	threads map[uuid.UUID]uuid.UUID
}

func (f *fakeDatabase) FindActiveMachine(_ context.Context, hash []byte) (store.Machine, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return store.Machine{}, f.err
	}
	for token, id := range f.tokens {
		if sum := sha256.Sum256([]byte(token)); bytes.Equal(sum[:], hash) {
			return store.Machine{ID: id, UserID: id}, nil
		}
	}
	return store.Machine{}, pgx.ErrNoRows
}

func (f *fakeDatabase) IsTeamMember(_ context.Context, member store.IsTeamMemberParams) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.members[member], f.err
}

func (f *fakeDatabase) IsThreadOfAnotherTeam(_ context.Context, thread store.IsThreadOfAnotherTeamParams) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	team, exists := f.threads[thread.ID]
	return exists && team != thread.TeamID, f.err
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
		t: t, server: newServer(machines), machines: machines,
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
	handler := newServer(&fakeDatabase{tokens: map[string]uuid.UUID{"alice": uuid.New()}}).handler()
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
	handler := newServer(&fakeDatabase{tokens: map[string]uuid.UUID{"alice": uuid.New()}}).handler()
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

	handler := newServer(&fakeDatabase{err: errors.New("connection refused")}).handler()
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
	data, err := protocol.Encode(message)
	if err != nil {
		t.Fatal(err)
	}
	if err := conn.Write(t.Context(), websocket.MessageText, data); err != nil {
		t.Fatal(err)
	}
	return message.ID
}

func ask(team, thread uuid.UUID) protocol.Question {
	return protocol.Question{Team: team, Thread: thread, Teammate: "bob", Parts: []protocol.Part{{Text: "Why?"}}}
}

// wantRefused reads the next message. The server answers in order and says nothing
// about a message that it accepts, so the ones sent before were accepted. It returns
// the text of the refusal.
func wantRefused(t *testing.T, conn *websocket.Conn, id uuid.UUID, code protocol.Code) (text string) {
	t.Helper()
	refusal, ok := read(t, conn).Body.(protocol.Error)
	if !ok || refusal.ReplyTo != id || refusal.Code != code {
		t.Errorf("answer = %+v, want %s for the message %s", refusal, code, id)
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
			write(t, conn, ask(team, uuid.New()))
		}

		// Both teams must look the same from outside.
		var messages []string
		for _, team := range []uuid.UUID{foreign, uuid.New()} {
			messages = append(messages,
				wantRefused(t, conn, write(t, conn, protocol.Status{Team: team}), protocol.CodeUnknownTeam),
				wantRefused(t, conn, write(t, conn, ask(team, uuid.New())), protocol.CodeUnknownTeam))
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
		wantRefused(t, conn, write(t, conn, protocol.Status{Team: left}), protocol.CodeUnknownTeam)
		write(t, conn, protocol.Status{Team: kept})
		wantRefused(t, conn, write(t, conn, ask(left, uuid.New())), protocol.CodeUnknownTeam)
		if h.online() != 1 {
			t.Error("the machine is offline, want it to serve its other team")
		}
	})
}

func TestAThreadStaysInItsTeam(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		first, second, foreign := h.machines.join("alice"), h.machines.join("alice"), h.machines.join("bob")
		thread, foreignThread := uuid.New(), uuid.New()
		h.machines.threads = map[uuid.UUID]uuid.UUID{thread: first, foreignThread: foreign}
		conn, _ := h.dial("alice")
		write(t, conn, ask(first, thread))
		wantRefused(t, conn, write(t, conn, ask(second, thread)), protocol.CodeUnavailableThread)
		wantRefused(t, conn, write(t, conn, ask(first, foreignThread)), protocol.CodeUnavailableThread)
		// The answer for a team that she is not in says nothing about its threads.
		wantRefused(t, conn, write(t, conn, ask(foreign, foreignThread)), protocol.CodeUnknownTeam)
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

// This is the only test where the token and the teams go through the real queries.
func TestServeWithTheDatabase(t *testing.T) {
	databaseURL := databasetest.New(t)
	if _, err := database.Migrate(t.Context(), databaseURL); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(t.Context(), databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	queries := store.New(pool)
	valid, team := createMachine(t, queries)
	old, foreign := createMachine(t, queries)
	oldHash := sha256.Sum256([]byte(old))
	if _, err := pool.Exec(t.Context(), "update machines set revoked_at = now() where token_hash = $1", oldHash[:]); err != nil {
		t.Fatal(err)
	}

	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, listener, queries) }()
	url := "http://" + listener.Addr().String() + "/api/connect"

	for name, token := range map[string]string{"revoked": old, "unknown": rand.Text()} {
		if _, got, err := open(t, url, token, http.DefaultClient); got != http.StatusUnauthorized {
			t.Errorf("%s token: status = %d, %v, want 401", name, got, err)
		}
	}
	response, err := http.DefaultClient.Do(teamsRequest(t, "http://"+listener.Addr().String(), valid))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	wantTeams(t, response, protocol.Team{ID: team, Name: "Payments"})
	conn := dial(t, url, valid, http.DefaultClient)
	write(t, conn, protocol.Status{Team: team})
	write(t, conn, ask(team, uuid.New()))
	wantRefused(t, conn, write(t, conn, protocol.Status{Team: foreign}), protocol.CodeUnknownTeam)
	code := answerPings(conn)
	cancel()
	wantClosed(t, code, stopping.code)
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Serve() = %v, want nil", err)
		}
	case <-time.After(closeTimeout):
		t.Error("Serve() did not stop")
	}
}

// createMachine adds a machine with its own team, and returns its token and the ID of the team.
func createMachine(t *testing.T, queries *store.Queries) (string, uuid.UUID) {
	t.Helper()
	token := rand.Text()
	user, err := queries.CreateUser(t.Context(), token)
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
