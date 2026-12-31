package agent

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha1" //nolint:gosec // The opening of a WebSocket requires it.
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
	"unicode"
	"uuid"

	"github.com/coder/websocket"

	"github.com/madaagain/mikoshi/internal/config"
	"github.com/madaagain/mikoshi/internal/protocol"
)

const (
	continuation = 0x0
	text         = 0x1
	closing      = 0x8
	pinging      = 0x9
	final        = 0x80
)

// frame builds a frame of a server, which has no mask.
func frame(first byte, payload []byte) []byte {
	return append(frameHeader(first, len(payload)), payload...)
}

func frameHeader(first byte, size int) []byte {
	if size <= 125 {
		return []byte{first, byte(size)} //nolint:gosec // The size is at most 125.
	}
	return binary.BigEndian.AppendUint64([]byte{first, 127}, uint64(size))
}

func closeFrame(code uint16, reason string) []byte {
	return frame(final|closing, append(binary.BigEndian.AppendUint16(nil, code), reason...))
}

func encode(t *testing.T, version int, body protocol.Body) []byte {
	t.Helper()
	data, err := json.Marshal(map[string]any{
		"version": version, "type": body.Type(), "id": uuid.NewV7(), "body": body,
	})
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// sockets follows the connections that a program opens.
type sockets struct {
	mu     sync.Mutex
	opened []time.Time
	live   int
	most   int
	// longest is how long the oldest closed connection stayed open.
	longest time.Duration
}

type followedConn struct {
	net.Conn
	closed func()
}

func (c followedConn) Close() error {
	c.closed()
	return c.Conn.Close()
}

func (s *sockets) follow(conn net.Conn) net.Conn {
	s.mu.Lock()
	defer s.mu.Unlock()
	start := time.Now()
	s.opened = append(s.opened, start)
	s.live++
	s.most = max(s.most, s.live)
	return followedConn{conn, sync.OnceFunc(func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.live--
		s.longest = max(s.longest, time.Since(start))
	})}
}

func (s *sockets) count() (opened, live, most int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.opened), s.live, s.most
}

// raw runs a program against a server that speaks byte by byte. The server cuts
// its connections at the end of the test.
func raw(t *testing.T, address string, handle func(conn net.Conn)) (s *sockets, done <-chan error, stop func()) {
	t.Helper()
	// Runs last. The servers see that their connection is cut when they wake up.
	t.Cleanup(func() { time.Sleep(time.Minute) })
	s = &sockets{}
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	program := Program{ServerURL: address, Token: token, Pending: t.TempDir(), dialer: func(context.Context, string, string) (net.Conn, error) {
		client, server := net.Pipe()
		context.AfterFunc(t.Context(), func() { _ = server.Close() })
		go func() {
			defer func() { _ = server.Close() }()
			handle(server)
		}()
		return s.follow(client), nil
	}}
	ended := make(chan error, 1)
	go func() { ended <- program.Run(ctx) }()
	return s, ended, cancel
}

// open reads the request, and then everything else in the background, like the
// buffers of a real network would. It returns the key of the request.
func open(conn net.Conn) (key string, err error) {
	reader := bufio.NewReader(conn)
	request, err := http.ReadRequest(reader)
	if err != nil {
		return "", err
	}
	go func() { _, _ = io.Copy(io.Discard, reader) }()
	return request.Header.Get("Sec-WebSocket-Key"), nil
}

// upgrade opens a WebSocket by hand.
func upgrade(conn net.Conn) error {
	key, err := open(conn)
	if err != nil {
		return err
	}
	sum := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11")) //nolint:gosec // The opening of a WebSocket requires it.
	_, err = fmt.Fprintf(conn, "HTTP/1.1 101 Switching Protocols\r\nConnection: Upgrade\r\nUpgrade: websocket\r\n"+
		"Sec-WebSocket-Accept: %s\r\n\r\n", base64.StdEncoding.EncodeToString(sum[:]))
	return err
}

// repeat writes the same bytes until the connection ends.
func repeat(conn net.Conn, data []byte, pause time.Duration) {
	for {
		if _, err := conn.Write(data); err != nil {
			return
		}
		time.Sleep(pause)
	}
}

// wait blocks until the program closes the connection. Something else must read.
func wait(conn net.Conn) {
	for {
		time.Sleep(time.Second)
		// Nothing is sent, but the write fails once the connection is closed.
		if _, err := conn.Write(nil); err != nil {
			return
		}
	}
}

// answering handles a request with a function that never writes a WebSocket.
func answering(answer func(conn net.Conn)) func(conn net.Conn) {
	return func(conn net.Conn) {
		if _, err := open(conn); err == nil {
			answer(conn)
		}
	}
}

// No attempt can outlive its limit, however slow the server is.
func TestABrokenHandshakeIsLeftAndTriedAgain(t *testing.T) {
	start := func(conn net.Conn, head string) { _, _ = io.WriteString(conn, head) }
	for name, answer := range map[string]func(conn net.Conn){
		"drips the status": func(conn net.Conn) { repeat(conn, []byte("H"), time.Second) },
		"drips a header": func(conn net.Conn) {
			start(conn, "HTTP/1.1 101 Switching Protocols\r\nX-Slow: ")
			repeat(conn, []byte("a"), time.Second)
		},
		"sends endless headers": func(conn net.Conn) {
			start(conn, "HTTP/1.1 200 OK\r\n")
			repeat(conn, []byte("X-More: "+strings.Repeat("a", 4000)+"\r\n"), 10*time.Millisecond)
		},
		"sends endless early hints": func(conn net.Conn) {
			repeat(conn, []byte("HTTP/1.1 103 Early Hints\r\nLink: </a>\r\n\r\n"), 10*time.Millisecond)
		},
		"sends an endless body": func(conn net.Conn) {
			start(conn, "HTTP/1.1 200 OK\r\n\r\n")
			repeat(conn, bytes.Repeat([]byte("a"), 4096), time.Millisecond)
		},
		"switches to nothing": func(conn net.Conn) {
			start(conn, "HTTP/1.1 101 Switching Protocols\r\n\r\n")
			wait(conn)
		},
		"switches with the wrong key": func(conn net.Conn) {
			start(conn, "HTTP/1.1 101 Switching Protocols\r\nConnection: Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Accept: bm8=\r\n\r\n")
			repeat(conn, frame(final|text, []byte("early")), time.Second)
		},
		"is not HTTP": func(conn net.Conn) { start(conn, "SSH-2.0-OpenSSH_9.9\r\n") },
		"closes":      func(net.Conn) {},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				s, done, stop := raw(t, "http://mikoshi.test", answering(answer))
				time.Sleep(time.Hour)
				wantRunning(t, done)
				if opened, _, most := s.count(); opened < 45 || opened > 130 || most > 1 {
					t.Errorf("%d attempts in an hour and %d at once, want about one a minute and one at once", opened, most)
				}
				if s.longest > dialTimeout {
					t.Errorf("an attempt lasted %v, want %v at most", s.longest, dialTimeout)
				}
				stop()
				wantEnd(t, done, nil, time.Millisecond)
				synctest.Wait()
				if _, live, _ := s.count(); live != 0 {
					t.Errorf("%d connections are still open after the end", live)
				}
			})
		})
	}
}

// A body arrives too slowly to be read. The HTTP client holds a mutex while it
// reads one, which stops the fake clock, so this test uses the real one.
func TestABodyThatDripsIsLeft(t *testing.T) {
	for name, stopAfter := range map[string]time.Duration{"left alone": time.Hour, "canceled": 200 * time.Millisecond} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), stopAfter)
			defer cancel()
			s := &sockets{}
			program := Program{ServerURL: "http://mikoshi.test", Token: token, Pending: t.TempDir(), dialer: func(context.Context, string, string) (net.Conn, error) {
				client, server := net.Pipe()
				go answering(func(conn net.Conn) {
					_, _ = io.WriteString(conn, "HTTP/1.1 502 Bad Gateway\r\nContent-Length: 1000\r\n\r\n")
					repeat(conn, []byte("a"), 50*time.Millisecond)
				})(server)
				return s.follow(client), nil
			}}
			start := time.Now()
			_, err := program.connect(ctx)
			if err == nil || !strings.Contains(err.Error(), "502") {
				t.Errorf("connect() = %v, want the status", err)
			}
			if took, limit := time.Since(start), min(stopAfter+time.Second, 5*time.Second); took > limit {
				t.Errorf("the attempt lasted %v, want %v at most", took, limit)
			}
			time.Sleep(100 * time.Millisecond)
			if _, live, _ := s.count(); live != 0 {
				t.Errorf("%d connections are still open", live)
			}
		})
	}
}

// The TLS handshake is part of the attempt, so the same limit applies to it.
func TestAnAttemptOverTLSIsLimitedInTime(t *testing.T) {
	for name, handle := range map[string]func(conn net.Conn){
		"silent": func(conn net.Conn) { _, _ = io.Copy(io.Discard, conn) },
		"dripping": func(conn net.Conn) {
			go func() { _, _ = io.Copy(io.Discard, conn) }()
			// The largest handshake record, one byte every 30 seconds.
			_, _ = conn.Write([]byte{0x16, 3, 3, 0x40, 0})
			repeat(conn, []byte{2}, 30*time.Second)
		},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				s, done, stop := raw(t, "https://mikoshi.test", handle)
				time.Sleep(dialTimeout + 100*time.Millisecond)
				if _, live, _ := s.count(); live != 0 {
					t.Errorf("%d connections are open once the attempt is over, want 0", live)
				}
				time.Sleep(time.Hour)
				wantRunning(t, done)
				if opened, live, most := s.count(); most > 1 {
					t.Errorf("after an hour: %d attempts, %d connections still open, %d at once, want one at once", opened, live, most)
				}
				stop()
				wantEnd(t, done, nil, time.Millisecond)
				synctest.Wait()
				if _, live, _ := s.count(); live != 0 {
					t.Errorf("%d connections are still open after the end of the program", live)
				}
			})
		})
	}
}

// Whatever the server does with an open connection, Ctrl+C must end the program.
func TestAHostileServerCannotHoldTheProgram(t *testing.T) {
	hello := func(t *testing.T) []byte { return encode(t, protocol.Version, protocol.Hello{Build: "1.2.3"}) }
	for name, hold := range map[string]func(t *testing.T, conn net.Conn){
		"withholds a frame": func(_ *testing.T, conn net.Conn) {
			_, _ = conn.Write(frameHeader(final|text, 1000))
			wait(conn)
		},
		"drips a frame": func(_ *testing.T, conn net.Conn) {
			_, _ = conn.Write(frameHeader(final|text, protocol.MaxSize))
			repeat(conn, []byte("a"), 100*time.Millisecond)
		},
		"never ends a message": func(_ *testing.T, conn net.Conn) {
			_, _ = conn.Write(frame(text, []byte("a")))
			repeat(conn, frame(continuation, nil), time.Millisecond)
		},
		"floods with pings": func(_ *testing.T, conn net.Conn) {
			repeat(conn, frame(final|pinging, []byte("flood")), time.Millisecond)
		},
		"floods with hellos": func(t *testing.T, conn net.Conn) { repeat(conn, frame(final|text, hello(t)), time.Millisecond) },
		"floods with nonsense": func(_ *testing.T, conn net.Conn) {
			repeat(conn, frame(final|text, []byte("\xff\xfe{")), time.Millisecond)
		},
		"withholds a ping": func(_ *testing.T, conn net.Conn) {
			_, _ = conn.Write(frameHeader(final|pinging, 100))
			wait(conn)
		},
	} {
		t.Run(name, func(t *testing.T) {
			captureLogs(t)
			synctest.Test(t, func(t *testing.T) {
				s, done, stop := raw(t, "http://mikoshi.test", func(conn net.Conn) {
					if upgrade(conn) == nil {
						hold(t, conn)
					}
				})
				time.Sleep(4 * time.Second)
				wantRunning(t, done)
				stop()
				wantEnd(t, done, nil, closeTimeout+time.Millisecond)
				synctest.Wait()
				if opened, live, _ := s.count(); live != 0 || opened != 1 {
					t.Errorf("%d connections opened and %d still open, want 1 and 0", opened, live)
				}
			})
		})
	}
}

// Only three codes mean something to the program.
func TestOddEndingsAreTriedAgain(t *testing.T) {
	for name, ending := range map[string][]byte{
		"no code":              frame(final|closing, nil),
		"half a code":          frame(final|closing, []byte{0x11}),
		"code 0":               closeFrame(0, ""),
		"code 999":             closeFrame(999, ""),
		"normal":               closeFrame(1000, ""),
		"reserved code":        closeFrame(1006, ""),
		"HTTP code":            closeFrame(401, "Unauthorized"),
		"unknown code":         closeFrame(4999, "whatever"),
		"last code":            closeFrame(65535, ""),
		"invalid UTF-8":        closeFrame(1001, "\xff\xfe\xfd"),
		"long and invalid":     closeFrame(1001, strings.Repeat("\xff", 123)),
		"revoked, too long":    closeFrame(protocol.CloseRevoked, strings.Repeat("a", 124)),
		"revoked, in pieces":   append(frame(closing, []byte{0x11, 0x31}), frame(final|continuation, nil)...),
		"reserved bits":        frame(final|0x70|text, []byte("a")),
		"unknown opcode":       frame(final|0x3, nil),
		"lone continuation":    frame(final|continuation, []byte("a")),
		"negative size":        append([]byte{final | text, 127}, bytes.Repeat([]byte{0xff}, 8)...),
		"two messages at once": append(frame(text, []byte("a")), frame(final|text, []byte("b"))...),
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				s, done, stop := raw(t, "http://mikoshi.test", func(conn net.Conn) {
					if upgrade(conn) == nil {
						_, _ = conn.Write(ending)
						time.Sleep(time.Second)
					}
				})
				time.Sleep(time.Hour)
				wantRunning(t, done)
				if opened, _, most := s.count(); opened < 55 || opened > 130 || most > 1 {
					t.Errorf("%d attempts in an hour and %d at once, want about one a minute and one at once", opened, most)
				}
				stop()
				wantEnd(t, done, nil, closeTimeout+time.Millisecond)
			})
		})
	}
}

// The verdict is known as soon as the hello is read, whether or not the server
// still listens to the answer. This test uses a real network, because a write to
// a server that left succeeds there.
func TestAnotherVersionStopsTheProgramEvenWhenTheServerLeaves(t *testing.T) {
	var attempts atomic.Int64
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			attempts.Add(1)
			if upgrade(conn) == nil {
				_, _ = conn.Write(frame(final|text, encode(t, protocol.Version+1, protocol.Hello{Build: "2.0.0"})))
			}
			_ = conn.Close()
		}
	}()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	program := Program{ServerURL: "http://" + listener.Addr().String(), Token: token, Pending: t.TempDir()}
	if err := program.Run(ctx); !errors.Is(err, ErrUnsupportedVersion) {
		t.Errorf("Run() = %v after %d attempts, want %v", err, attempts.Load(), ErrUnsupportedVersion)
	}
}

// logged returns what the default logger of the program writes, with the format
// that a user sees.
func logged(t *testing.T) *bytes.Buffer {
	t.Helper()
	var logs bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(previous) })
	return &logs
}

// A server must not be able to write to the terminal of a user, or to fill it.
func TestAServerDoesNotControlTheLogs(t *testing.T) {
	const evil = "\x1b[2J\x1b]0;owned\x07\r\nlevel=INFO msg=forged\u202e\u009b31m"
	const longest = 4096
	big := strings.Repeat("a", 200_000)
	answer := func(status, header string) func(*testing.T, net.Conn) {
		return func(_ *testing.T, conn net.Conn) {
			if _, err := open(conn); err == nil {
				_, _ = io.WriteString(conn, "HTTP/1.1 "+status+"\r\nConnection: Upgrade\r\nUpgrade: websocket\r\n"+header+"\r\n\r\n")
			}
		}
	}
	send := func(frames func(t *testing.T) []byte) func(*testing.T, net.Conn) {
		return func(t *testing.T, conn net.Conn) {
			if upgrade(conn) == nil {
				_, _ = conn.Write(frames(t))
				time.Sleep(time.Second)
			}
		}
	}
	message := func(body protocol.Body) func(*testing.T, net.Conn) {
		return send(func(t *testing.T) []byte { return frame(final|text, encode(t, protocol.Version, body)) })
	}
	for name, handle := range map[string]func(*testing.T, net.Conn){
		"evil reason":    send(func(*testing.T) []byte { return closeFrame(1001, evil) }),
		"evil build":     message(protocol.Hello{Build: evil}),
		"evil error":     message(protocol.Error{Code: evil, Message: evil}),
		"evil status":    answer("500 \x1b[2J\x07", "X: y"),
		"evil key":       answer("101 Switching Protocols", "Sec-WebSocket-Accept: \x1b[2J\u202e"),
		"not HTTP":       answer("\x1b[2J", "X: y"),
		"huge build":     message(protocol.Hello{Build: big}),
		"huge error":     message(protocol.Error{Code: "a", Message: big}),
		"huge key":       answer("101 Switching Protocols", "Sec-WebSocket-Accept: "+big),
		"huge status":    answer("500 "+big, "X: y"),
		"huge malformed": answer(big, "X: y"),
	} {
		t.Run(name, func(t *testing.T) {
			logs := logged(t)
			synctest.Test(t, func(t *testing.T) {
				_, done, stop := raw(t, "http://mikoshi.test", func(conn net.Conn) { handle(t, conn) })
				time.Sleep(100 * time.Millisecond)
				stop()
				wantEnd(t, done, nil, closeTimeout+time.Millisecond)
			})
			if logs.Len() == 0 {
				t.Fatal("nothing is logged")
			}
			for line := range strings.Lines(logs.String()) {
				if !strings.Contains(line, "not connected") && !strings.Contains(line, "connected server_version") &&
					!strings.Contains(line, "the server refused a message") {
					t.Errorf("forged line: %.200q", line)
				}
				if strings.ContainsFunc(strings.TrimSuffix(line, "\n"), func(r rune) bool { return !unicode.IsPrint(r) }) {
					t.Errorf("control characters in the logs: %.200q", line)
				}
				if len(line) > longest {
					t.Errorf("a line of %d bytes, want %d at most: %.100q...", len(line), longest, line)
				}
			}
			if strings.Contains(logs.String(), token) {
				t.Error("the token is in the logs")
			}
		})
	}
}

// cancelingConn cancels the program at one precise operation on the network.
type cancelingConn struct {
	net.Conn
	step func()
}

func (c cancelingConn) Read(p []byte) (int, error) {
	c.step()
	n, err := c.Conn.Read(p)
	c.step()
	return n, err
}

func (c cancelingConn) Write(p []byte) (int, error) {
	c.step()
	n, err := c.Conn.Write(p)
	c.step()
	return n, err
}

func (c cancelingConn) Close() error {
	c.step()
	return c.Conn.Close()
}

// The program is canceled before and after each read and write of its life, with
// the real server on the other side.
func TestCancelingAtEveryInstant(t *testing.T) {
	// The server stops on its own after two pings, so the end is covered too.
	const serverLife = 70 * time.Second
	reached := 0
	for instant := 1; ; instant++ {
		canceled := false
		synctest.Test(t, func(t *testing.T) {
			n, s := newNetwork(), &sockets{}
			stopServer := n.serveMikoshi(t, &machines{id: uuid.New()})
			ctx, cancel := context.WithCancel(t.Context())
			var steps atomic.Int64
			at := make(chan struct{})
			step := func() {
				if steps.Add(1) == int64(instant) {
					cancel()
					close(at)
				}
			}
			program := Program{ServerURL: "http://mikoshi.test", Token: token, Pending: t.TempDir(), dialer: func(ctx context.Context, network, address string) (net.Conn, error) {
				conn, err := n.dial(ctx, network, address)
				if err != nil {
					return nil, err
				}
				return s.follow(cancelingConn{conn, step}), nil
			}}
			done := make(chan error, 1)
			go func() { done <- program.Run(ctx) }()

			stopped := make(chan struct{})
			go func() {
				defer close(stopped)
				select {
				case <-time.After(serverLife):
				case <-t.Context().Done():
				}
				stopServer()
			}()
			select {
			case <-at:
				canceled = true
			case <-time.After(serverLife + 10*time.Second):
				cancel()
			}
			select {
			case err := <-done:
				if err != nil {
					t.Errorf("instant %d: Run() = %v, want nil", instant, err)
				}
			case <-time.After(closeTimeout + time.Millisecond):
				t.Errorf("instant %d: the program still runs after %v", instant, closeTimeout)
			}
			synctest.Wait()
			if _, live, _ := s.count(); live != 0 {
				t.Errorf("instant %d: %d connections are still open", instant, live)
			}
			<-stopped
		})
		if !canceled {
			break
		}
		reached = instant
	}
	if reached < 20 {
		t.Errorf("canceled at %d instants, want at least 20", reached)
	}
	t.Logf("canceled at %d instants", reached)
}

// A month of a connection that comes and goes must leave nothing behind, and the
// waits must stay in their limits.
func TestAMonthOfFlapping(t *testing.T) {
	const month = 30 * 24 * time.Hour
	lives := []time.Duration{0, time.Second, maxWait - time.Second, maxWait + time.Second, 0, 0, 3 * time.Hour, 0}
	captureLogs(t)
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		var starts, ends []time.Time
		s, done, stop := raw(t, "http://mikoshi.test", func(conn net.Conn) {
			mu.Lock()
			life := lives[len(starts)%len(lives)]
			starts = append(starts, time.Now())
			mu.Unlock()
			if upgrade(conn) == nil {
				go repeat(conn, frame(final|pinging, nil), 30*time.Second)
				select {
				case <-time.After(life):
				case <-t.Context().Done():
				}
			}
			mu.Lock()
			ends = append(ends, time.Now())
			mu.Unlock()
		})
		time.Sleep(time.Hour)
		synctest.Wait()
		before := runtime.NumGoroutine()
		time.Sleep(month)
		wantRunning(t, done)
		mu.Lock()
		want := minWait
		for i := range len(ends) - 1 {
			life := ends[i].Sub(starts[i])
			if life >= maxWait {
				want = minWait
			}
			if got := starts[i+1].Sub(ends[i]); got < want/2 || got > want {
				t.Fatalf("wait %d after a connection of %v = %v, want between %v and %v", i, life, got, want/2, want)
			}
			want = min(2*want, maxWait)
		}
		if len(starts) < 1000 {
			t.Errorf("%d connections in a month, want at least 1000", len(starts))
		}
		mu.Unlock()
		if _, _, most := s.count(); most > 1 {
			t.Errorf("%d connections at once, want 1", most)
		}
		if after := runtime.NumGoroutine(); after > before+10 {
			t.Errorf("%d goroutines after a month, %d after an hour", after, before)
		}
		stop()
		wantEnd(t, done, nil, closeTimeout+time.Millisecond)
	})
}

// Every address that the configuration accepts must lead to the right place.
func TestOddServerAddresses(t *testing.T) {
	for address, want := range map[string]struct{ dial, host, path string }{
		"http://localhost":              {"localhost:80", "localhost", "/api/connect"},
		"HTTP://localhost:8080":         {"localhost:8080", "localhost:8080", "/api/connect"},
		"http://localhost:8080/":        {"localhost:8080", "localhost:8080", "/api/connect"},
		"http://localhost:8080//":       {"localhost:8080", "localhost:8080", "/api/connect"},
		"http://localhost:8080/team/a/": {"localhost:8080", "localhost:8080", "/team/a/api/connect"},
		"http://localhost:8080/a%2Fb":   {"localhost:8080", "localhost:8080", "/a%2Fb/api/connect"},
		"http://localhost:8080/a%20b/":  {"localhost:8080", "localhost:8080", "/a%20b/api/connect"},
		"http://localhost:8080/équipe":  {"localhost:8080", "localhost:8080", "/%C3%A9quipe/api/connect"},
		"http://localhost:8080/a?":      {"localhost:8080", "localhost:8080", "/a/api/connect"},
		"http://localhost:8080/a#":      {"localhost:8080", "localhost:8080", "/a/api/connect"},
		"http://localhost:":             {"localhost:80", "localhost", "/api/connect"},
		"http://[::1]":                  {"[::1]:80", "[::1]", "/api/connect"},
		"http://[::1]:3000/a":           {"[::1]:3000", "[::1]:3000", "/a/api/connect"},
		"http://[::ffff:127.0.0.1]:80":  {"[::ffff:127.0.0.1]:80", "[::ffff:127.0.0.1]:80", "/api/connect"},
		"http://127.8.8.8:3000":         {"127.8.8.8:3000", "127.8.8.8:3000", "/api/connect"},
	} {
		t.Run(address, func(t *testing.T) {
			agent, err := config.LoadAgent(func(name string) string {
				return map[string]string{"MIKOSHI_SERVER_URL": address, "MIKOSHI_TOKEN": token}[name]
			})
			if err != nil {
				t.Fatal(err)
			}
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				program := Program{ServerURL: agent.ServerURL, Token: agent.Token, Pending: t.TempDir(), dialer: func(_ context.Context, _, dialed string) (net.Conn, error) {
					if dialed != want.dial {
						t.Errorf("dialed %s, want %s", dialed, want.dial)
					}
					client, server := net.Pipe()
					go func() {
						defer func() { _ = server.Close() }()
						request, err := http.ReadRequest(bufio.NewReader(server))
						if err != nil {
							t.Error(err)
							return
						}
						if request.Host != want.host || strings.TrimSuffix(request.RequestURI, "?") != want.path {
							t.Errorf("request to %s%s, want %s%s", request.Host, request.RequestURI, want.host, want.path)
						}
						if got := request.Header.Get("Authorization"); got != "Bearer "+token {
							t.Errorf("Authorization = %q", got)
						}
						_, _ = io.WriteString(server, "HTTP/1.1 401 Unauthorized\r\nWWW-Authenticate: Bearer\r\n\r\n")
					}()
					return client, nil
				}}
				if err := program.Run(ctx); !errors.Is(err, ErrTokenRefused) {
					t.Errorf("Run() = %v, want %v", err, ErrTokenRefused)
				}
			})
		})
	}
}

// An international name is sent in its ASCII form to the network and to TLS.
func TestAnInternationalName(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		dialed, hello := make(chan string, 1), make(chan []byte, 1)
		program := Program{ServerURL: "https://Équipe.example:8443", Token: token, Pending: t.TempDir(), dialer: func(_ context.Context, _, address string) (net.Conn, error) {
			client, server := net.Pipe()
			dialed <- address
			go func() {
				first := make([]byte, 16*1024)
				size, _ := server.Read(first)
				hello <- first[:size]
				_ = server.Close()
			}()
			return client, nil
		}}
		_, err := program.connect(ctx)
		if err == nil || strings.Contains(err.Error(), token) {
			t.Errorf("connect() = %v, want an error without the token", err)
		}
		const want = "xn--quipe-9ra.example"
		if got := <-dialed; got != want+":8443" {
			t.Errorf("dialed %s, want %s:8443", got, want)
		}
		if got := <-hello; !bytes.Contains(got, []byte(want)) {
			t.Errorf("the TLS handshake does not name %s", want)
		}
	})
}

// inOwnProcess runs the current test again in another process, because Go reads
// the proxies and the certificates once per process. It returns true there.
func inOwnProcess(t *testing.T, environment ...string) (child bool, output string) {
	t.Helper()
	if flag.NArg() > 0 {
		return true, ""
	}
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	command := exec.CommandContext(t.Context(), program, "-test.run=^"+strings.ReplaceAll(t.Name(), "/", "$/^")+"$", "-test.v", "child") //nolint:gosec // This is the program of the test.
	command.Env = append(command.Environ(), "NO_PROXY=", "no_proxy=", "HTTP_PROXY=", "http_proxy=", "https_proxy=")
	command.Env = append(command.Env, environment...)
	got, err := command.CombinedOutput()
	if err != nil {
		t.Errorf("the other process failed: %v\n%s", err, got)
	}
	return false, string(got)
}

// A proxy often has a password, which is a secret too.
func TestThePasswordOfAProxyIsNotLogged(t *testing.T) {
	for name, proxy := range map[string]string{ //nolint:gosec // These passwords are fake.
		"percent":      "http://alice:pr0xy%secret@127.0.0.1:1",
		"wrong port":   "http://alice:pr0xysecret@127.0.0.1:port",
		"unreachable":  "http://alice:pr0xysecret@127.0.0.1:1",
		"other scheme": "ftp://alice:pr0xysecret@127.0.0.1:1",
	} {
		t.Run(strings.ReplaceAll(name, " ", "_"), func(t *testing.T) {
			child, output := inOwnProcess(t, "HTTPS_PROXY="+proxy)
			if child {
				ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
				defer cancel()
				if err := (&Program{ServerURL: "https://mikoshi.test", Token: token, Pending: t.TempDir()}).Run(ctx); err != nil {
					t.Error(err)
				}
				return
			}
			if !strings.Contains(output, "not connected") {
				t.Fatalf("nothing is logged:\n%s", output)
			}
			if strings.Contains(output, "pr0xy") || strings.Contains(output, token) {
				t.Errorf("a secret is in the logs:\n%s", output)
			}
		})
	}
}

// proxy opens tunnels to target, and records what it can read.
type proxy struct {
	target string
	mu     sync.Mutex
	seen   bytes.Buffer
}

func (p *proxy) serve(conn net.Conn) {
	defer func() { _ = conn.Close() }()
	reader := bufio.NewReader(io.TeeReader(conn, p))
	if _, err := http.ReadRequest(reader); err != nil {
		return
	}
	target, err := (&net.Dialer{}).Dial("tcp", p.target)
	if err != nil {
		return
	}
	defer func() { _ = target.Close() }()
	_, _ = io.WriteString(conn, "HTTP/1.1 200 OK\r\n\r\n")
	go func() {
		_, _ = io.Copy(target, reader)
		_ = target.Close()
	}()
	_, _ = io.Copy(conn, target)
}

func (p *proxy) Write(data []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.seen.Write(data)
}

// This is the whole path of production: a proxy, TLS, and a clean end.
func TestTheProgramConnectsThroughAProxyWithTLS(t *testing.T) {
	codes, hellos := make(chan websocket.StatusCode, 1), make(chan string, 1)
	httpServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer "+token {
			t.Errorf("Authorization = %q", got)
		}
		socket, err := websocket.Accept(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer func() { _ = socket.CloseNow() }()
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 20*time.Second)
		defer cancel()
		if err := socket.Write(ctx, websocket.MessageText, encode(t, protocol.Version, protocol.Hello{Build: "1.2.3"})); err != nil {
			t.Error(err)
		}
		_, data, _ := socket.Read(ctx)
		hellos <- string(data)
		_, _, err = socket.Read(ctx)
		codes <- websocket.CloseStatus(err)
	}))
	defer httpServer.Close()

	address, err := url.Parse(httpServer.URL)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	tunnel := &proxy{target: address.Host}
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go tunnel.serve(conn)
		}
	}()

	child, output := inOwnProcess(t, "HTTPS_PROXY=http://alice:pr0xysecret@"+listener.Addr().String(), "GODEBUG=x509usefallbackroots=1")
	if child {
		roots := x509.NewCertPool()
		roots.AddCert(httpServer.Certificate()) // The same in every process.
		x509.SetFallbackRoots(roots)
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		defer cancel()
		if err := (&Program{ServerURL: "https://example.com", Token: token, Pending: t.TempDir()}).Run(ctx); err != nil {
			t.Error(err)
		}
		if late := time.Since(deadline(ctx)); late > time.Second {
			t.Errorf("the program stopped %v after the signal", late)
		}
		return
	}
	select {
	case hello := <-hellos:
		if !strings.Contains(hello, `"hello"`) {
			t.Errorf("first message = %s, want a hello", hello)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("the program did not connect:\n%s", output)
	}
	if got := <-codes; got != websocket.StatusNormalClosure {
		t.Errorf("close code = %d, want %d", got, websocket.StatusNormalClosure)
	}
	tunnel.mu.Lock()
	defer tunnel.mu.Unlock()
	if bytes.Contains(tunnel.seen.Bytes(), []byte(token)) || strings.Contains(output, token) || strings.Contains(output, "pr0xysecret") {
		t.Errorf("a secret is visible in the tunnel or in the logs:\n%s", output)
	}
}

func deadline(ctx context.Context) time.Time {
	at, _ := ctx.Deadline()
	return at
}
