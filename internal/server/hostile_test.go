package server

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync"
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
	continuation = 0x0
	text         = 0x1
	closing      = 0x8
	pinging      = 0x9
	ponging      = 0xA
	final        = 0x80
)

// noCode is the result of a connection that ends without a close frame.
const noCode = websocket.StatusCode(-1)

// frame builds a frame of a client. Its mask is zero, so the content is as is.
func frame(first byte, payload []byte) []byte {
	return append(frameHeader(first, len(payload)), payload...)
}

func frameHeader(first byte, size int) []byte {
	if size <= 125 {
		return []byte{first, 0x80 | byte(size), 0, 0, 0, 0} //nolint:gosec // The size is at most 125.
	}
	header := binary.BigEndian.AppendUint64([]byte{first, 0x80 | 127}, uint64(size))
	return append(header, 0, 0, 0, 0)
}

// readFrame reads a frame of the server, which has no mask.
func readFrame(r io.Reader) (opcode byte, payload []byte, err error) {
	header := make([]byte, 2)
	if _, err := io.ReadFull(r, header); err != nil {
		return 0, nil, err
	}
	size := int(header[1])
	if size == 126 {
		long := make([]byte, 2)
		if _, err := io.ReadFull(r, long); err != nil {
			return 0, nil, err
		}
		size = int(binary.BigEndian.Uint16(long))
	}
	payload = make([]byte, size)
	_, err = io.ReadFull(r, payload)
	return header[0] & 0x0F, payload, err
}

// ending is how a connection ended, seen by the client.
type ending struct {
	code websocket.StatusCode
	at   time.Time
}

// watchEnd reads until the server cuts the connection. It never answers a close
// frame, and answers pings only if asked.
func watchEnd(raw net.Conn, pong bool) <-chan ending {
	ended := make(chan ending, 1)
	go func() {
		code := noCode
		for {
			opcode, payload, err := readFrame(raw)
			if err != nil {
				ended <- ending{code, time.Now()}
				return
			}
			switch {
			case opcode == closing && len(payload) >= 2:
				code = websocket.StatusCode(binary.BigEndian.Uint16(payload))
			case opcode == pinging && pong:
				go func() { _, _ = raw.Write(frame(final|ponging, payload)) }()
			}
		}
	}()
	return ended
}

func wantEnded(t *testing.T, ended <-chan ending) ending {
	t.Helper()
	select {
	case got := <-ended:
		return got
	case <-time.After(2 * time.Minute):
		t.Fatal("the connection is still open after two minutes")
		return ending{}
	}
}

// request is the opening of a WebSocket, as sent on the wire.
func request(token string) []byte {
	key := base64.StdEncoding.EncodeToString(make([]byte, 16))
	return []byte("GET /api/connect HTTP/1.1\r\nHost: mikoshi.test\r\nAuthorization: Bearer " + token +
		"\r\nConnection: Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Version: 13\r\n" +
		"Sec-WebSocket-Key: " + key + "\r\n\r\n")
}

// connectRaw opens a WebSocket by hand, and does not read the hello.
func connectRaw(t *testing.T, raw net.Conn, token string) {
	t.Helper()
	t.Cleanup(func() { _ = raw.Close() })
	if _, err := raw.Write(request(token)); err != nil {
		t.Fatal(err)
	}
	// One byte at a time, to leave the hello in the connection.
	response, err := http.ReadResponse(bufio.NewReader(singleBytes{raw}), nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusSwitchingProtocols {
		t.Fatalf("status = %d, want 101", response.StatusCode)
	}
}

type singleBytes struct{ io.Reader }

func (s singleBytes) Read(p []byte) (int, error) { return s.Reader.Read(p[:1]) }

func pipe(t *testing.T, listener *memoryListener) net.Conn {
	t.Helper()
	raw, err := listener.dial(t.Context(), "", "")
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// gatedMachines holds the first answer until the gate opens, like a slow query.
type gatedMachines struct {
	Machines
	held atomic.Bool
	gate chan struct{}
}

func (g *gatedMachines) FindActiveMachine(ctx context.Context, hash []byte) (machine store.Machine, err error) {
	machine, err = g.Machines.FindActiveMachine(ctx, hash)
	if g.held.CompareAndSwap(false, true) {
		select {
		case <-g.gate:
		case <-ctx.Done():
			return machine, ctx.Err()
		}
	}
	return machine, err
}

// handlers counts the connections that the server still handles, even the ones
// that it does not register.
func handlers() int {
	stacks := make([]byte, 8<<20)
	stacks = stacks[:runtime.Stack(stacks, true)]
	count := 0
	for stack := range bytes.SplitSeq(stacks, []byte("\n\n")) {
		if bytes.Contains(stack, []byte("server.(*server).connect(")) {
			count++
		}
	}
	return count
}

// startServe runs Serve in memory. stop cancels it and returns its result.
func startServe(t *testing.T, machines Machines) (listener *memoryListener, stop func() <-chan error) {
	t.Helper()
	listener = &memoryListener{conns: make(chan net.Conn), closed: make(chan struct{})}
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, listener, machines) }()
	return listener, func() <-chan error { cancel(); return done }
}

// stuck lists the ways to hold a connection. Each one starts in the background.
var stuck = map[string]func(raw net.Conn) <-chan ending{
	"withholds a frame": func(raw net.Conn) <-chan ending {
		go func() { _, _ = raw.Write(frameHeader(final|text, 1000)) }()
		return watchEnd(raw, false)
	},
	"drips a frame": func(raw net.Conn) <-chan ending {
		go func() {
			_, err := raw.Write(frameHeader(final|text, protocol.MaxSize))
			for err == nil {
				time.Sleep(100 * time.Millisecond)
				_, err = raw.Write([]byte("a"))
			}
		}()
		return watchEnd(raw, false)
	},
	"drips fragments and answers pings": func(raw net.Conn) <-chan ending {
		go func() {
			_, err := raw.Write(frame(text, []byte("a")))
			for err == nil {
				time.Sleep(100 * time.Millisecond)
				_, err = raw.Write(frame(continuation, nil))
			}
		}()
		return watchEnd(raw, true)
	},
	"floods with pings": func(raw net.Conn) <-chan ending {
		go func() {
			var err error
			for err == nil {
				time.Sleep(time.Millisecond)
				_, err = raw.Write(frame(final|pinging, []byte("flood")))
			}
		}()
		return watchEnd(raw, true)
	},
}

// letClientsLeave gives the clients above the time to see that the connection is
// closed. Otherwise synctest reports them as blocked.
func letClientsLeave() { time.Sleep(time.Second) }

// A client that holds a frame must still learn why it is closed, and quickly.
func TestEndingAStuckConnection(t *testing.T) {
	endings := map[string]struct {
		end    func(h *harness)
		want   websocket.StatusCode
		within time.Duration
	}{
		"replaced": {func(h *harness) { answerPings(first(h.dial("alice"))) }, replaced.code, closeTimeout},
		"stopped":  {func(h *harness) { h.server.connections.stop() }, stopping.code, closeTimeout},
		"revoked":  {func(h *harness) { h.machines.revoke("alice") }, revoked.code, pingInterval + pingTimeout + closeTimeout},
	}
	for reason, test := range endings {
		for behavior, hold := range stuck {
			t.Run(reason+"/"+behavior, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					t.Cleanup(letClientsLeave) // Runs after the server stops.
					h := newHarness(t)
					_, raw := h.dial("alice")
					ended := hold(raw)
					time.Sleep(time.Second)
					start := time.Now()
					test.end(h)
					got := wantEnded(t, ended)
					if took := got.at.Sub(start); took > test.within {
						t.Errorf("cut after %v, want %v at most", took, test.within)
					}
					// A frame that never ends hides the pong, so the ping fails first.
					silent := reason == "revoked" && strings.HasSuffix(behavior, "a frame")
					if got.code != test.want && !silent {
						t.Errorf("close code = %d, want %d", got.code, test.want)
					}
				})
			})
		}
	}
}

func first(conn *websocket.Conn, _ net.Conn) *websocket.Conn { return conn }

func TestReplacingAClientThatNeverReads(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		raw := pipe(t, h.listener)
		connectRaw(t, raw, "alice") // The hello stays blocked.
		synctest.Wait()

		start := time.Now()
		conn, _ := h.dial("alice")
		if took := time.Since(start); took != 0 {
			t.Errorf("the new connection waited %v for the previous one", took)
		}
		code := answerPings(conn)
		time.Sleep(closeTimeout)
		synctest.Wait()
		if got := handlers(); got != 1 {
			t.Errorf("%d connections handled after %v, want the new one only", got, closeTimeout)
		}
		time.Sleep(time.Hour)
		if h.online() != 1 || len(code) != 0 {
			t.Errorf("%d machines online, want the new connection", h.online())
		}
	})
}

func TestServeStopsInTimeWithStuckClients(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		t.Cleanup(letClientsLeave)
		const each = 5
		machines := &fakeMachines{tokens: map[string]uuid.UUID{}}
		listener, stop := startServe(t, machines)
		add := func() net.Conn {
			token := uuid.New().String()
			machines.mu.Lock()
			machines.tokens[token] = uuid.New()
			machines.mu.Unlock()
			raw := pipe(t, listener)
			connectRaw(t, raw, token)
			return raw
		}
		for range each {
			for _, hold := range stuck {
				hold(add())
			}
			add() // Never reads.
			silent, partial := pipe(t, listener), pipe(t, listener)
			t.Cleanup(func() { _, _ = silent.Close(), partial.Close() })
			if _, err := partial.Write([]byte("GET /api/connect HTTP/1.1\r\nHost:")); err != nil {
				t.Fatal(err)
			}
			go drain(partial)
		}
		time.Sleep(time.Second)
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
}

// The program exits when Serve returns, so the client must have its answer by then.
func TestServeAnswersAConnectionThatArrivesBeforeTheStop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		machines := &gatedMachines{
			Machines: &fakeMachines{tokens: map[string]uuid.UUID{"alice": uuid.New()}}, gate: make(chan struct{}),
		}
		listener, stop := startServe(t, machines)
		raw := pipe(t, listener)
		t.Cleanup(func() { _ = raw.Close() })
		if _, err := raw.Write(request("alice")); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		done := stop()
		time.Sleep(time.Second)
		close(machines.gate)
		status := make(chan int, 1)
		go func() {
			time.Sleep(time.Second) // A client that is slow to read.
			response, err := http.ReadResponse(bufio.NewReader(raw), nil)
			if err != nil {
				t.Error(err)
				return
			}
			_ = response.Body.Close()
			status <- response.StatusCode
		}()
		if err := <-done; err != nil {
			t.Errorf("Serve() = %v, want nil", err)
		}
		synctest.Wait()
		select {
		case got := <-status:
			if got != http.StatusServiceUnavailable {
				t.Errorf("status = %d, want 503", got)
			}
		default:
			t.Error("Serve() returned before the client had its answer")
		}
	})
}

// The network of the machine changes while its token is checked. It connects
// again, and the check of the abandoned attempt ends after the new one.
func TestAnAbandonedAttemptDoesNotReplaceANewerConnection(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		machines := &gatedMachines{Machines: h.machines, gate: make(chan struct{})}
		h.server.machines = machines
		abandoned := pipe(t, h.listener)
		t.Cleanup(func() { _ = abandoned.Close() })
		if _, err := abandoned.Write(request("alice")); err != nil {
			t.Fatal(err)
		}
		go drain(abandoned) // Like the buffers of a network that lost its client.
		synctest.Wait()

		conn, _ := h.dial("alice")
		code := answerPings(conn)
		time.Sleep(time.Second)
		close(machines.gate)
		time.Sleep(time.Minute)
		synctest.Wait()
		select {
		case got := <-code:
			t.Errorf("the live connection is closed with %d", got)
		default:
		}
		if h.online() != 1 {
			t.Errorf("%d machines online, want 1", h.online())
		}
	})
}

func TestATokenRevokedDuringTheHandshake(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		machines := &gatedMachines{Machines: h.machines, gate: make(chan struct{})}
		h.server.machines = machines
		opened := make(chan (<-chan ending))
		go func() {
			raw := pipe(t, h.listener)
			connectRaw(t, raw, "alice")
			opened <- watchEnd(raw, true)
		}()
		synctest.Wait()
		h.machines.revoke("alice")
		start := time.Now()
		close(machines.gate)
		got := wantEnded(t, <-opened)
		if got.code != revoked.code || got.at.Sub(start) > pingInterval+closeTimeout {
			t.Errorf("closed with %d after %v, want %d", got.code, got.at.Sub(start), revoked.code)
		}
	})
}

func TestAClientThatVanishesDuringTheHandshake(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		h.server.machines = &gatedMachines{Machines: h.machines, gate: make(chan struct{})}
		conn, _ := dialAfterVanishing(h)
		code := answerPings(conn)
		time.Sleep(time.Minute)
		synctest.Wait()
		if h.online() != 1 || len(code) != 0 {
			t.Errorf("%d machines online, want the connection that followed", h.online())
		}
		if got := handlers(); got != 1 {
			t.Errorf("%d connections handled, want 1", got)
		}
	})
}

// dialAfterVanishing cuts a first attempt while its token is checked.
func dialAfterVanishing(h *harness) (*websocket.Conn, net.Conn) {
	raw := pipe(h.t, h.listener)
	if _, err := raw.Write(request("alice")); err != nil {
		h.t.Fatal(err)
	}
	synctest.Wait()
	_ = raw.Close()
	return h.dial("alice")
}

// The first messages can arrive in the same packet as the request.
func TestMessagesSentBeforeTheAnswerAreRead(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		raw := pipe(t, h.listener)
		t.Cleanup(func() { _ = raw.Close() })
		packet := append(request("alice"), frame(final|text, []byte("nonsense"))...)
		packet = append(packet, frame(final|closing, []byte{0x03, 0xE8})...) // 1000
		go func() { _, _ = raw.Write(packet) }()
		reader := bufio.NewReader(raw)
		response, err := http.ReadResponse(reader, nil)
		if err != nil {
			t.Fatal(err)
		}
		_ = response.Body.Close()
		var opcodes []byte
		for {
			opcode, _, err := readFrame(reader)
			if err != nil {
				break
			}
			opcodes = append(opcodes, opcode)
		}
		if want := []byte{text, text, closing}; !bytes.Equal(opcodes, want) {
			t.Errorf("opcodes = %v, want a hello, an error and a close, %v", opcodes, want)
		}
	})
}

func TestTheLimitCoversEveryFragment(t *testing.T) {
	for name, test := range map[string]struct {
		extra int
		want  websocket.StatusCode
	}{
		"maximum":          {0, noCode},
		"maximum plus one": {1, websocket.StatusMessageTooBig},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				h := newHarness(t)
				_, raw := h.dial("alice")
				ended := watchEnd(raw, true)
				size := protocol.MaxSize / 64
				_, err := raw.Write(frame(text, make([]byte, size)))
				for range 63 {
					if err == nil {
						_, err = raw.Write(frame(continuation, make([]byte, size)))
					}
				}
				if err != nil {
					t.Fatal(err)
				}
				_, _ = raw.Write(frame(final|continuation, make([]byte, test.extra)))
				time.Sleep(time.Minute)
				synctest.Wait()
				if test.want == noCode {
					if h.online() != 1 {
						t.Error("a message of the maximum size ends the connection")
					}
					return
				}
				if got := wantEnded(t, ended); got.code != test.want {
					t.Errorf("close code = %d, want %d", got.code, test.want)
				}
			})
		})
	}
}

// Over a real network, a server that closes with unread data resets the
// connection, which can destroy the close code before the client reads it.
func TestAnOversizedMessageIsExplainedOverTCP(t *testing.T) {
	const tries = 20
	s := newServer(&fakeMachines{tokens: map[string]uuid.UUID{"alice": uuid.New()}})
	httpServer := httptest.NewServer(s.handler())
	t.Cleanup(func() {
		s.connections.stop()
		httpServer.Close()
		s.connections.wait(context.Background())
	})
	message := frame(final|text, make([]byte, 4*protocol.MaxSize))
	for name, readsFirst := range map[string]bool{"reads while it sends": true, "reads after it sends": false} {
		t.Run(name, func(t *testing.T) {
			for range tries {
				raw := dialTCP(t, httpServer.Listener.Addr())
				connectRaw(t, raw, "alice")
				if err := raw.SetDeadline(time.Now().Add(closeTimeout)); err != nil {
					t.Fatal(err)
				}
				sent := make(chan struct{})
				go func() {
					defer close(sent)
					_, _ = raw.Write(message)
				}()
				if !readsFirst {
					<-sent
				}
				code, err := readCloseCode(raw)
				if code != websocket.StatusMessageTooBig {
					t.Errorf("close code = %d, %v, want %d", code, err, websocket.StatusMessageTooBig)
				}
				_ = raw.Close()
				<-sent
			}
		})
	}
}

// readCloseCode reads until the server says why it closes.
func readCloseCode(raw net.Conn) (websocket.StatusCode, error) {
	for {
		opcode, payload, err := readFrame(raw)
		if err != nil {
			return noCode, err
		}
		if opcode == closing && len(payload) >= 2 {
			return websocket.StatusCode(binary.BigEndian.Uint16(payload)), nil
		}
	}
}

func dialTCP(t *testing.T, address net.Addr) net.Conn {
	t.Helper()
	var dialer net.Dialer
	raw, err := dialer.DialContext(t.Context(), "tcp", address.String())
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// A machine with a slow uplink sends the largest message at 8 KiB per second.
// Its pong has to wait for the end of the frame.
func TestALargeMessageOnASlowNetwork(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		_, raw := h.dial("alice")
		// A channel, because synctest stops the clock while a mutex is awaited.
		writing := make(chan struct{}, 1)
		go func() {
			for {
				opcode, payload, err := readFrame(raw)
				if err != nil {
					return
				}
				if opcode == pinging {
					go func() {
						writing <- struct{}{}
						defer func() { <-writing }()
						_, _ = raw.Write(frame(final|ponging, payload))
					}()
				}
			}
		}()
		time.Sleep(pingInterval - time.Second)
		start := time.Now()
		writing <- struct{}{}
		message := frame(final|text, make([]byte, protocol.MaxSize))
		for chunk := range chunks(message, 8*1024) {
			if _, err := raw.Write(chunk); err != nil {
				t.Errorf("cut after %v in the middle of a message: %v", time.Since(start), err)
				break
			}
			time.Sleep(time.Second)
		}
		<-writing
		time.Sleep(time.Minute)
		if h.online() != 1 {
			t.Error("a machine that never stopped sending is offline")
		}
	})
}

func chunks(data []byte, size int) func(func([]byte) bool) {
	return func(yield func([]byte) bool) {
		for len(data) > 0 {
			n := min(size, len(data))
			if !yield(data[:n]) {
				return
			}
			data = data[n:]
		}
	}
}

// The client asks for pongs and never reads them.
func TestAPingFloodWithoutReading(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		_, raw := h.dial("alice")
		start := time.Now()
		go func() {
			var err error
			for err == nil {
				_, err = raw.Write(frame(final|pinging, []byte("flood")))
			}
		}()
		h.server.connections.open.Wait()
		if took := time.Since(start); took > sendTimeout {
			t.Errorf("cut off after %v, want %v at most", took, sendTimeout)
		}
	})
}

func TestAStormOfConnectionsLeavesNothing(t *testing.T) {
	const workers, rounds = 8, 40
	machines := &fakeMachines{tokens: map[string]uuid.UUID{"alice": uuid.New(), "bob": uuid.New()}}
	s := newServer(machines)
	httpServer := httptest.NewServer(s.handler())
	t.Cleanup(httpServer.Close)
	before := runtime.NumGoroutine()

	var storm sync.WaitGroup
	for worker := range workers {
		storm.Go(func() {
			token := []string{"alice", "bob"}[worker%2]
			for round := range rounds {
				raw := dialTCP(t, httpServer.Listener.Addr())
				_, _ = raw.Write(request(token))
				switch round % 4 {
				case 0: // Vanishes during the handshake.
				case 1: // Vanishes in the middle of a frame.
					_, _ = raw.Write(frameHeader(final|text, 1000))
					_, _ = raw.Read(make([]byte, 1))
				case 2: // Says goodbye.
					_, _ = raw.Write(frame(final|closing, []byte{0x03, 0xE8}))
					drain(raw)
				case 3: // Sends a message and leaves.
					_, _ = raw.Write(frame(final|text, []byte("nonsense")))
					_, _ = raw.Read(make([]byte, 1000))
				}
				_ = raw.Close()
			}
		})
	}
	storm.Wait()

	deadline := time.Now().Add(closeTimeout + 2*time.Second)
	online := func() int {
		s.connections.mu.Lock()
		defer s.connections.mu.Unlock()
		return len(s.connections.online)
	}
	for (online() > 0 || handlers() > 0 || runtime.NumGoroutine() > before) && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if online() != 0 || handlers() != 0 {
		t.Errorf("%d machines online and %d connections handled, want none", online(), handlers())
	}
	if after := runtime.NumGoroutine(); after > before {
		t.Errorf("%d goroutines, %d before the storm", after, before)
	}
}

// failingListener breaks when asked, like a listener whose socket is lost.
type failingListener struct {
	*memoryListener
	broken chan struct{}
}

var errBroken = errors.New("the listener is broken")

func (l *failingListener) Accept() (net.Conn, error) {
	select {
	case conn := <-l.conns:
		return conn, nil
	case <-l.broken:
		return nil, errBroken
	}
}

func TestServeClosesTheConnectionsWhenTheListenerFails(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		listener := &failingListener{
			memoryListener: &memoryListener{conns: make(chan net.Conn), closed: make(chan struct{})},
			broken:         make(chan struct{}),
		}
		done := make(chan error, 1)
		go func() {
			done <- Serve(t.Context(), listener, &fakeMachines{tokens: map[string]uuid.UUID{"alice": uuid.New()}})
		}()
		raw := pipe(t, listener.memoryListener)
		connectRaw(t, raw, "alice")
		ended := watchEnd(raw, true)
		close(listener.broken)
		if err := <-done; !errors.Is(err, errBroken) {
			t.Errorf("Serve() = %v, want %v", err, errBroken)
		}
		time.Sleep(time.Minute)
		select {
		case got := <-ended:
			if got.code != stopping.code {
				t.Errorf("close code = %d, want %d", got.code, stopping.code)
			}
		default:
			t.Error("the connection is still open one minute after Serve returned")
		}
	})
}
