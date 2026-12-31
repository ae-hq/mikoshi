package server

import (
	"context"
	"errors"
	"net"
	"sync"
	"sync/atomic"
	"time"
	"uuid"

	"github.com/coder/websocket"

	"github.com/madaagain/mikoshi/internal/protocol"
)

// closeTimeout is how long a client has to agree to the end of its connection.
const closeTimeout = 5 * time.Second

// closure is a reason for the server to end a connection. The client receives
// it, and decides from the code whether to connect again.
type closure struct {
	code   websocket.StatusCode
	reason string
}

func (c closure) Error() string { return c.reason }

var (
	stopping    = closure{websocket.StatusGoingAway, "the server is stopping"}
	tooBig      = closure{websocket.StatusMessageTooBig, "the message is over the maximum size"}
	uncheckable = closure{websocket.StatusTryAgainLater, "the token or a message cannot be checked for now"}

	revoked            = closure{protocol.CloseRevoked, "the token is no longer valid"}
	replaced           = closure{protocol.CloseReplaced, "the machine opened another connection"}
	unsupportedVersion = closure{protocol.CloseUnsupportedVersion, "the version of the protocol is not supported"}
)

// connection is the open WebSocket of a machine.
type connection struct {
	socket *websocket.Conn
	tcp    *tcpConn
	// arrival orders the connections of a machine.
	arrival uint64
	// end asks for the end of the connection, and returns at once. Only the first
	// reason counts.
	end context.CancelCauseFunc
}

// close tells the client why the connection ends, if the server decided it.
func (c *connection) close(reason error) {
	// While it waits for the client, the library reads without a time limit.
	cut := time.AfterFunc(closeTimeout, func() { _ = c.tcp.Close() })
	defer cut.Stop()

	// The connection is over in both cases, so an error changes nothing.
	if closure, ok := errors.AsType[closure](reason); ok {
		_ = c.socket.Close(closure.code, closure.reason)
		return
	}
	_ = c.socket.CloseNow()
}

// tcpConn is what carries a WebSocket. It remembers whether the client gave
// a sign of life.
type tcpConn struct {
	net.Conn
	heard atomic.Bool
}

func (c *tcpConn) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	if n > 0 {
		c.heard.Store(true)
	}
	return n, err
}

// connections holds the connection of every machine that is online on this
// server.
type connections struct {
	mu       sync.Mutex
	online   map[uuid.UUID]*connection
	stopping bool
	open     sync.WaitGroup
	arrivals atomic.Uint64
}

// enter announces a connection that is about to open, so that wait waits for it.
// It returns false when the server is stopping. Otherwise, the caller must call
// open.Done once the connection is closed.
func (c *connections) enter() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stopping {
		return false
	}
	c.open.Add(1)
	return true
}

// add marks a machine as online, and ends its previous connection. When the
// connection must not open after all, the error says why.
func (c *connections) add(machine uuid.UUID, added *connection) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stopping {
		return stopping
	}
	if previous := c.online[machine]; previous != nil {
		// The check of a token can take longer for the older attempt.
		if previous.arrival > added.arrival {
			return replaced
		}
		previous.end(replaced)
	}
	c.online[machine] = added
	return nil
}

// remove marks a machine as offline, unless a newer connection took over.
func (c *connections) remove(machine uuid.UUID, removed *connection) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.online[machine] == removed {
		delete(c.online, machine)
	}
}

// stop ends every connection and refuses new ones.
func (c *connections) stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stopping = true
	for _, connection := range c.online {
		connection.end(stopping)
	}
}

// wait returns when every connection is closed, or when ctx is done.
func (c *connections) wait(ctx context.Context) {
	closed := make(chan struct{})
	go func() {
		c.open.Wait()
		close(closed)
	}()
	select {
	case <-closed:
	case <-ctx.Done():
	}
}
