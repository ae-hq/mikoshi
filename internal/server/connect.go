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

	"github.com/coder/websocket"
	"github.com/jackc/pgx/v5"

	"github.com/madaagain/mikoshi/internal/protocol"
	"github.com/madaagain/mikoshi/internal/server/database/store"
	"github.com/madaagain/mikoshi/internal/version"
)

const (
	// A machine that disappears is offline after both of these at most.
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
the server says `+"`hello`"+`, answers an invalid message with an `+"`error`"+`, and
ignores the others.

Every %d seconds, the server sends a ping, waits at most %d seconds for a sign of
life, and checks the token again. A machine that disappears is therefore offline
after %d seconds at most. A machine has one connection at a time: a new one
replaces the previous one.

When the server decides to close the connection, it gives one of these codes. A
machine that is silent, too slow to read, or that breaks the rules of WebSocket
is cut off without one of them.

| Code | Meaning |
| --- | --- |
| %d | The server is stopping. Connect again later. |
| %d | A message is over the maximum size. |
| %d | The token could not be checked for %d minutes. Connect again later. |
| %d | The token was revoked. Connecting again is useless. |
| %d | The same machine opened another connection. |
| %d | The version of the protocol is not supported. |`,
	int(pingInterval.Seconds()), int(pingTimeout.Seconds()), int((pingInterval + pingTimeout).Seconds()),
	stopping.code, tooBig.code, uncheckable.code, int(checkLimit.Minutes()),
	revoked.code, replaced.code, unsupportedVersion.code)

// Machines finds the machine that owns a token.
type Machines interface {
	// FindActiveMachine returns pgx.ErrNoRows when the token is unknown or revoked.
	FindActiveMachine(ctx context.Context, tokenHash []byte) (store.Machine, error)
}

// connect keeps a machine online until one of the two sides ends the connection.
func (s *server) connect(w http.ResponseWriter, r *http.Request) {
	token, ok := bearerToken(r.Header)
	if !ok {
		refuseToken(w)
		return
	}
	arrival := s.connections.arrivals.Add(1)
	// Canceling a query closes its connection to the database, and canceling a read
	// or a write cuts the WebSocket before the client learns why. Each one has its
	// own time limit instead.
	uncanceled := context.WithoutCancel(r.Context())
	hash := sha256.Sum256([]byte(token))
	machine, err := s.findMachine(uncanceled, hash[:])
	if errors.Is(err, pgx.ErrNoRows) {
		refuseToken(w)
		return
	}
	if err != nil {
		slog.Error("check the token of a new connection", "error", err)
		http.Error(w, "the token cannot be checked for now", http.StatusServiceUnavailable)
		return
	}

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
	loops.Go(func() { end(receive(uncanceled, socket)) })
	loops.Go(func() { end(s.watch(ctx, connection, hash[:])) })
	<-ctx.Done()
	s.connections.remove(machine.ID, connection)
	connection.close(context.Cause(ctx))
	loops.Wait()
}

// receive reads messages until the connection ends, and returns why.
func receive(ctx context.Context, socket *websocket.Conn) error {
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
		_, err = protocol.Decode(data)
		refusal, refused := errors.AsType[protocol.Error](err)
		if !refused {
			continue
		}
		if err := send(ctx, socket, refusal); err != nil {
			return err
		}
		if refusal.Code == protocol.CodeUnsupportedVersion {
			return unsupportedVersion
		}
	}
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
	return s.machines.FindActiveMachine(ctx, tokenHash)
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
