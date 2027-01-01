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
	"slices"
	"strings"
	"sync"
	"time"
	"uuid"

	"github.com/coder/websocket"
	"github.com/jackc/pgx/v5"

	"github.com/madaagain/mikoshi/internal/protocol"
	"github.com/madaagain/mikoshi/internal/server/database"
	"github.com/madaagain/mikoshi/internal/server/database/store"
	"github.com/madaagain/mikoshi/internal/version"
)

const (
	// A machine that disappears is offline after both of these, or once the messages
	// on their way in both directions had the time to arrive.
	pingInterval = 30 * time.Second
	pingTimeout  = 10 * time.Second

	// A large message takes longer, up to one second for each protocol.SlowestNetwork bytes.
	sendTimeout = 10 * time.Second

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

Both sides then exchange the messages of the [protocol](../protocol/). The server
says `+"`hello`"+`, stores the questions and what follows them, and
[delivers them](../protocol/#delivery). It checks the team of a `+"`status`"+`, but
does nothing with it yet.

A machine belongs to a person, and one connection serves all their teams. Each
message that names a team is refused unless the person is in it at that moment.

Every %d seconds, the server sends a ping, waits at most %d seconds for a sign of
life, and checks the token again. A machine that disappears is therefore offline
after %d seconds at most, unless the server is still busy with the messages that
it sent before. It has up to %d more seconds while a large message is on its way to
it, which is enough at %d KiB per second. A machine has one connection at a time: a
new one replaces the previous one.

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
	int(sendTimeout.Seconds())+protocol.MaxSize/protocol.SlowestNetwork, protocol.SlowestNetwork/1024,
	stopping.code, tooBig.code, uncheckable.code, int(checkLimit.Minutes()),
	revoked.code, replaced.code, unsupportedVersion.code)

// Database is what the server reads and stores.
type Database interface {
	// FindActiveMachine returns pgx.ErrNoRows when the token is unknown or revoked.
	FindActiveMachine(ctx context.Context, tokenHash []byte) (store.Machine, error)
	ListTeams(ctx context.Context, userID uuid.UUID) ([]store.ListTeamsRow, error)
	IsTeamMember(ctx context.Context, arg store.IsTeamMemberParams) (bool, error)
	ListTeammates(ctx context.Context, arg store.ListTeammatesParams) ([]store.ListTeammatesRow, error)
	// FindSession returns pgx.ErrNoRows when the session is unknown, ended or expired.
	FindSession(ctx context.Context, tokenHash []byte) (store.User, error)
	DeleteSession(ctx context.Context, tokenHash []byte) error
	// The others are described in the database package.
	FailSignIn(ctx context.Context, browserHash []byte) error
	StartSignIn(ctx context.Context, signIn database.SignIn) error
	CheckCode(ctx context.Context, browser, code, session []byte) (username string, err error)
	NameAccount(ctx context.Context, browser, session []byte, username string) (name string, err error)
	Forget(ctx context.Context) error
	Accept(ctx context.Context, from store.Machine, message protocol.Message) (recipient uuid.UUID, err error)
	Next(ctx context.Context, to store.Machine, takesQuestions bool) (protocol.Message, error)
	Delivered(ctx context.Context, to store.Machine, message uuid.UUID) error
	Expire(ctx context.Context, before time.Time) (askers []uuid.UUID, err error)
	Thread(ctx context.Context, person, team, id uuid.UUID, before *uuid.UUID) (protocol.Thread, error)
	Close(ctx context.Context, person, team, id uuid.UUID) (protocol.Thread, error)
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
	connection := &connection{
		machine: machine, socket: socket, tcp: hijacker.conn, arrival: arrival, end: end,
		greeted: make(chan struct{}), awake: make(chan struct{}, 1),
	}
	if err := s.connections.add(connection); err != nil {
		connection.close(err)
		return
	}

	var loops sync.WaitGroup
	loops.Go(func() { end(s.receive(uncanceled, connection)) })
	loops.Go(func() { end(s.watch(ctx, connection, hash)) })
	loops.Go(func() { end(s.deliver(ctx, connection)) })
	<-ctx.Done()
	s.connections.remove(connection)
	connection.close(context.Cause(ctx))
	loops.Wait()
}

// receive reads the messages of a machine until the connection ends, and returns
// why.
func (s *server) receive(ctx context.Context, connection *connection) error {
	socket := connection.socket
	if err := connection.send(ctx, protocol.Hello{Build: version.Get().Version}); err != nil {
		return err
	}
	close(connection.greeted)
	for {
		_, data, err := socket.Read(ctx)
		if errors.Is(err, websocket.ErrMessageTooBig) {
			return tooBig
		}
		if err != nil {
			return err
		}
		message, err := protocol.Decode(data)
		var confirmation protocol.Body
		if err == nil {
			confirmation, err = s.handle(ctx, connection, message)
			// The answer to a ping waits behind the messages that are being handled.
			connection.tcp.heard.Store(true)
		}
		if err == nil && confirmation != nil {
			if err := connection.send(ctx, confirmation); err != nil {
				return err
			}
		}
		if err == nil || errors.Is(err, protocol.ErrUnreadableError) {
			continue
		}
		refusal, refused := errors.AsType[protocol.Error](err)
		if !refused {
			slog.Error("handle a message", "error", err)
			return uncheckable
		}
		if err := connection.send(ctx, refusal); err != nil {
			return err
		}
		if refusal.Code == protocol.CodeUnsupportedVersion {
			return unsupportedVersion
		}
	}
}

// handle does what a message asks. It returns the confirmation to send, if the
// message needs one. It asks the database every time, so that leaving a team takes
// effect at once.
func (s *server) handle(ctx context.Context, connection *connection, message protocol.Message) (protocol.Body, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	machine := connection.machine
	switch body := message.Body.(type) {
	case protocol.Status:
		member, err := s.database.IsTeamMember(ctx, store.IsTeamMemberParams{TeamID: body.Team, UserID: machine.UserID})
		if err == nil && !member {
			err = database.UnknownTeam(message.ID)
		}
		return nil, err
	case protocol.Question, protocol.Detail, protocol.Update:
		recipient, err := s.database.Accept(ctx, machine, message)
		if err != nil {
			return nil, err
		}
		s.connections.wake(recipient)
		return protocol.Ack{ReplyTo: message.ID}, nil
	case protocol.Ack:
		return nil, s.delivered(ctx, connection, body.ReplyTo)
	case protocol.Error:
		code := body.Code
		if !slices.ContainsFunc(protocol.Codes(), func(known protocol.CodeDescription) bool { return known.Code == code }) {
			code = "unknown" // The machine can write anything there.
		}
		slog.Warn("a machine refused a message", "machine", machine.ID, "message", body.ReplyTo, "code", code)
		// The same message would be refused again, and block the next ones.
		return nil, s.delivered(ctx, connection, body.ReplyTo)
	}
	return nil, nil
}

func (s *server) delivered(ctx context.Context, connection *connection, message uuid.UUID) error {
	if err := s.database.Delivered(ctx, connection.machine, message); err != nil {
		return err
	}
	connection.confirm(message)
	return nil
}

func (c *connection) send(ctx context.Context, body protocol.Body) error {
	return c.sendMessage(ctx, protocol.New(body))
}

func (c *connection) sendMessage(ctx context.Context, message protocol.Message) error {
	data, err := protocol.Encode(message)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, sendTimeout+c.transfer(len(data)))
	defer cancel()
	c.sending.Add(1)
	defer c.sending.Add(-1)
	return c.socket.Write(ctx, websocket.MessageText, data)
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
		// Another server can have stored a message for this machine.
		connection.wake()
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
	// A message that is being written has its own limit. The library would end the
	// connection, because it only gives a ping five seconds to leave.
	if c.sending.Load() > 0 {
		return nil
	}
	// What was written can still be on its way.
	ctx, cancel := context.WithTimeout(ctx, pingTimeout+c.transfer(0))
	defer cancel()
	c.tcp.heard.Store(false)
	err := c.socket.Ping(ctx)
	// On a slow network, the answer waits behind the message that is being sent, in
	// one direction or the other.
	if err != nil && (c.tcp.heard.Load() || c.sending.Load() > 0) {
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
