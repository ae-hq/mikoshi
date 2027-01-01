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
	"github.com/madaagain/mikoshi/internal/server/database/store"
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
	machine store.Machine
	socket  *websocket.Conn
	tcp     *tcpConn
	// greeted is closed once the server said hello.
	greeted chan struct{}
	// awake receives a value when a message may be waiting for the machine.
	awake chan struct{}
	// arrival orders the connections of a machine.
	arrival uint64

	mu sync.Mutex
	// unconfirmed is the message that was delivered last, until the machine confirms
	// it.
	unconfirmed uuid.UUID
	// arrived is when what was sent has reached the machine, on the slowest network.
	arrived time.Time
	// sending counts the messages that are being written.
	sending atomic.Int32
	// end asks for the end of the connection, and returns at once. Only the first
	// reason counts.
	end context.CancelCauseFunc
}

// wake makes deliver look for a message. It never blocks, because one signal is
// enough for several messages.
func (c *connection) wake() {
	select {
	case c.awake <- struct{}{}:
	default:
	}
}

// deliverable tells whether the machine confirmed the previous message.
func (c *connection) deliverable() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.unconfirmed == uuid.Nil()
}

func (c *connection) expect(message uuid.UUID) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.unconfirmed = message
}

// confirm lets the next message leave.
func (c *connection) confirm(message uuid.UUID) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.unconfirmed == message {
		c.unconfirmed, c.arrived = uuid.Nil(), time.Time{}
	}
	c.wake()
}

// transfer adds a number of bytes to what is on its way to the machine, and returns
// how long all of it can take. A small message counts for nothing.
func (c *connection) transfer(size int) time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	if c.arrived.Before(now) {
		c.arrived = now
	}
	c.arrived = c.arrived.Add(time.Duration(size/protocol.SlowestNetwork) * time.Second)
	return c.arrived.Sub(now)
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
func (c *connections) add(added *connection) error {
	machine := added.machine.ID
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
func (c *connections) remove(removed *connection) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.online[removed.machine.ID] == removed {
		delete(c.online, removed.machine.ID)
		// Another machine of the same person may take the questions from now on.
		c.wakeLocked(removed.machine.UserID)
	}
}

// wake tells the machines of a person that a message may be waiting.
func (c *connections) wake(person uuid.UUID) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.wakeLocked(person)
}

func (c *connections) wakeLocked(person uuid.UUID) {
	for _, connection := range c.online {
		if connection.machine.UserID == person {
			connection.wake()
		}
	}
}

// takesQuestions tells whether a machine is the last one that its owner connected.
// The others receive no new question, or several would answer.
func (c *connections) takesQuestions(asked *connection) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, connection := range c.online {
		if connection.machine.UserID == asked.machine.UserID && connection.arrival > asked.arrival {
			return false
		}
	}
	return true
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

// people returns who has a machine online.
func (c *connections) people() map[uuid.UUID]bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	online := map[uuid.UUID]bool{}
	for _, connection := range c.online {
		online[connection.machine.UserID] = true
	}
	return online
}
