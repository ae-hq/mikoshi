package server

import (
	"bufio"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
	"uuid"

	"github.com/coder/websocket"
	"github.com/jackc/pgx/v5"

	"github.com/madaagain/mikoshi/internal/protocol"
	"github.com/madaagain/mikoshi/internal/server/database/store"
	"github.com/madaagain/mikoshi/internal/version"
)

const (
	// A machine that disappears is offline after both of these, or once the messages
	// that it sent before are handled.
	pingInterval = 30 * time.Second
	pingTimeout  = 10 * time.Second

	sendTimeout  = 10 * time.Second
	queryTimeout = 5 * time.Second

	// checkLimit is how long a connection stays open while its token cannot be
	// checked. It avoids that every machine connects again after a short failure.
	checkLimit = 2 * time.Minute
)

// connectDetails completes the API reference.
var connectDetails = fmt.Sprintf(`The request must carry the token of the machine in one `+"`Authorization: Bearer`"+`
header. Any other place is ignored, because addresses end up in logs. Outside
your own machine, always connect over TLS.

| Status | Meaning |
| --- | --- |
| 101 | The machine is online. |
| 400 | The token is valid, but the WebSocket request is malformed. |
| 401 | The token is missing, unknown or revoked. The response does not say which. |
| 403 | The request comes from a web page of another site. |
| 426 | The token is valid, but the request does not open a WebSocket. |
| 503 | The server is stopping, or cannot check the token. Try again later. |

Both sides then exchange the messages of the [protocol](../protocol/). For now,
the server says `+"`hello`"+`, answers a message that it refuses with an
`+"`error`"+`, and ignores the others.

A machine belongs to a person, and one connection serves all their teams. Each
message that names a team is refused unless the person is in it at that moment.

Every %d seconds, the server sends a ping, waits at most %d seconds for a sign of
life, and checks the token again. A machine that disappears is therefore offline
after %d seconds at most, unless the server is still busy with the messages that
it sent before. A machine has one connection at a time: a new one replaces the
previous one.

When the server decides to close the connection, it gives one of these codes. A
machine that is silent, too slow to read, or that breaks the rules of WebSocket
is cut off without one of them.

| Code | Meaning |
| --- | --- |
| %d | The server is stopping. Connect again later. |
| %d | A message is over the maximum size. |
| %d | The token could not be checked for %d minutes, or a message could not be checked. Connect again later. |
| %d | The token was revoked. Connecting again is useless. |
| %d | The same machine opened another connection. |
| %d | The version of the protocol is not supported. |`,
	int(pingInterval.Seconds()), int(pingTimeout.Seconds()), int((pingInterval + pingTimeout).Seconds()),
	stopping.code, tooBig.code, uncheckable.code, int(checkLimit.Minutes()),
	revoked.code, replaced.code, unsupportedVersion.code)

// Database is what the server reads.
type Database interface {
	// FindActiveMachine returns pgx.ErrNoRows when the token is unknown or revoked.
	FindActiveMachine(ctx context.Context, tokenHash []byte) (store.Machine, error)
	ListTeams(ctx context.Context, userID uuid.UUID) ([]store.ListTeamsRow, error)
	IsTeamMember(ctx context.Context, arg store.IsTeamMemberParams) (bool, error)
	IsThreadOfAnotherTeam(ctx context.Context, arg store.IsThreadOfAnotherTeamParams) (bool, error)
}

// connect keeps a machine online until one of the two sides ends the connection.
func (s *server) connect(w http.ResponseWriter, r *http.Request) {
	// Before the check of the token, which can take longer for the older attempt.
	arrival := s.connections.arrivals.Add(1)
	machine, hash, ok := s.authenticate(w, r)
	if !ok {
		return
	}
	// Canceling a query closes its connection to the database, and canceling a read
	// or a write cuts the WebSocket before the client learns why. Each one has its
	// own time limit instead.
	uncanceled := context.WithoutCancel(r.Context())
	if !s.connections.enter() {
		http.Error(w, stopping.reason, http.StatusServiceUnavailable)
		return
	}
	defer s.connections.open.Done()
	hijacker := &hijacker{ResponseWriter: w}
	socket, err := websocket.Accept(hijacker, r, nil)
	if err != nil {
		return // Accept has already answered.
	}
	socket.SetReadLimit(protocol.MaxSize)

	ctx, end := context.WithCancelCause(uncanceled)
	defer end(nil)
	connection := &connection{socket: socket, tcp: hijacker.conn, arrival: arrival, end: end}
	if err := s.connections.add(machine.ID, connection); err != nil {
		connection.close(err)
		return
	}

	var loops sync.WaitGroup
	loops.Go(func() { end(s.receive(uncanceled, connection, machine.UserID)) })
	loops.Go(func() { end(s.watch(ctx, connection, hash)) })
	<-ctx.Done()
	s.connections.remove(machine.ID, connection)
	connection.close(context.Cause(ctx))
	loops.Wait()
}

// receive reads the messages of a person until the connection ends, and returns
// why.
func (s *server) receive(ctx context.Context, connection *connection, sender uuid.UUID) error {
	socket := connection.socket
	if err := send(ctx, socket, protocol.Hello{Build: version.Get().Version}); err != nil {
		return err
	}
	for {
		_, data, err := socket.Read(ctx)
		if errors.Is(err, websocket.ErrMessageTooBig) {
			return tooBig
		}
		if err != nil {
			return err
		}
		message, err := protocol.Decode(data)
		if err == nil {
			err = s.check(ctx, sender, message)
			// The answer to a ping waits behind the messages that are being checked.
			connection.tcp.heard.Store(true)
		}
		if err == nil || errors.Is(err, protocol.ErrUnreadableError) {
			continue
		}
		refusal, refused := errors.AsType[protocol.Error](err)
		if !refused {
			slog.Error("check a message", "error", err)
			return uncheckable
		}
		if err := send(ctx, socket, refusal); err != nil {
			return err
		}
		if refusal.Code == protocol.CodeUnsupportedVersion {
			return unsupportedVersion
		}
	}
}

// check refuses a message for a team that its sender is not in, and a question in
// a thread of another team. It asks the database every time, so that leaving a team
// takes effect at once.
func (s *server) check(ctx context.Context, sender uuid.UUID, message protocol.Message) error {
	question, isQuestion := message.Body.(protocol.Question)
	team := question.Team
	if status, ok := message.Body.(protocol.Status); ok {
		team = status.Team
	} else if !isQuestion {
		return nil // It names no team.
	}
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	member, err := s.database.IsTeamMember(ctx, store.IsTeamMemberParams{TeamID: team, UserID: sender})
	if err != nil {
		return fmt.Errorf("find a member: %w", err)
	}
	if !member {
		return protocol.Error{ReplyTo: message.ID, Code: protocol.CodeUnknownTeam, Message: "you are in no team with this ID"}
	}
	if !isQuestion {
		return nil
	}
	taken, err := s.database.IsThreadOfAnotherTeam(ctx, store.IsThreadOfAnotherTeamParams{ID: question.Thread, TeamID: team})
	if err != nil {
		return fmt.Errorf("find a thread: %w", err)
	}
	if taken {
		return protocol.Error{ReplyTo: message.ID, Code: protocol.CodeUnavailableThread, Message: "this thread cannot be used in this team"}
	}
	return nil
}

func send(ctx context.Context, socket *websocket.Conn, body protocol.Body) error {
	data, err := protocol.Encode(protocol.New(body))
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	return socket.Write(ctx, websocket.MessageText, data)
}

// watch checks regularly that the machine still answers and that its token is
// still valid. It returns why the connection has to end.
func (s *server) watch(ctx context.Context, connection *connection, tokenHash []byte) error {
	checked := time.Now()
	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
		if err := connection.ping(context.WithoutCancel(ctx)); err != nil {
			return err
		}
		_, err := s.findMachine(context.WithoutCancel(ctx), tokenHash)
		if errors.Is(err, pgx.ErrNoRows) {
			return revoked
		}
		if err == nil {
			checked = time.Now()
			continue
		}
		slog.Error("check the token of an open connection", "error", err)
		if time.Since(checked) >= checkLimit {
			return uncheckable
		}
	}
}

// ping fails when the machine gives no sign of life.
func (c *connection) ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()
	c.tcp.heard.Store(false)
	err := c.socket.Ping(ctx)
	// On a slow network, the answer waits behind the message that is being sent.
	if err != nil && c.tcp.heard.Load() {
		return nil
	}
	return err
}

func (s *server) findMachine(ctx context.Context, tokenHash []byte) (store.Machine, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	return s.database.FindActiveMachine(ctx, tokenHash)
}

// authenticate finds the machine that sends a request, and the hash of its token.
// When it returns false, it has already answered.
func (s *server) authenticate(w http.ResponseWriter, r *http.Request) (machine store.Machine, hash []byte, ok bool) {
	token, ok := bearerToken(r.Header)
	if !ok {
		refuseToken(w)
		return store.Machine{}, nil, false
	}
	sum := sha256.Sum256([]byte(token))
	machine, err := s.findMachine(context.WithoutCancel(r.Context()), sum[:])
	if errors.Is(err, pgx.ErrNoRows) {
		refuseToken(w)
		return store.Machine{}, nil, false
	}
	if err != nil {
		slog.Error("check the token of a request", "error", err)
		http.Error(w, "the token cannot be checked for now", http.StatusServiceUnavailable)
		return store.Machine{}, nil, false
	}
	return machine, sum[:], true
}

// bearerToken reads the only place where a token is accepted.
func bearerToken(header http.Header) (string, bool) {
	values := header.Values("Authorization")
	if len(values) != 1 {
		return "", false
	}
	scheme, token, _ := strings.Cut(values[0], " ")
	return token, strings.EqualFold(scheme, "Bearer") && token != ""
}

// refuseToken gives the same answer in every case, so that nobody can learn
// which tokens exist.
func refuseToken(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	http.Error(w, "a valid machine token is required", http.StatusUnauthorized)
}

// hijacker keeps the TCP connection, which the WebSocket library hides.
type hijacker struct {
	http.ResponseWriter
	conn *tcpConn
}

// Hijack implements http.Hijacker.
func (h *hijacker) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	conn, buffer, err := http.NewResponseController(h.ResponseWriter).Hijack()
	if err != nil {
		return nil, nil, err
	}
	h.conn = &tcpConn{Conn: conn}
	return h.conn, buffer, nil
}
