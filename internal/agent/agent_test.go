package agent

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"errors"
	"log"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
	"uuid"

	"github.com/coder/websocket"
	"github.com/jackc/pgx/v5"

	"github.com/madaagain/mikoshi/internal/memorynet"
	"github.com/madaagain/mikoshi/internal/protocol"
	"github.com/madaagain/mikoshi/internal/server"
	"github.com/madaagain/mikoshi/internal/server/database"
	"github.com/madaagain/mikoshi/internal/server/database/store"
)

var token = strings.Repeat("fake", 5)

// network leads to one listener after the other, like a server that restarts.
type network struct {
	listener atomic.Pointer[memorynet.Listener]
	dials    chan time.Time
	// open counts the connections that are not WebSockets.
	open atomic.Int64
}

func newNetwork() *network { return &network{dials: make(chan time.Time, 10_000)} }

func (n *network) listen() *memorynet.Listener {
	listener := memorynet.Listen()
	n.listener.Store(listener)
	return listener
}

func (n *network) dial(ctx context.Context, network, address string) (net.Conn, error) {
	n.dials <- time.Now()
	listener := n.listener.Load()
	if listener == nil {
		return nil, errors.New("connection refused")
	}
	return listener.Dial(ctx, network, address)
}

// start runs a program until the returned function stops it.
func (n *network) start(t *testing.T) (done <-chan error, stop func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	ended := make(chan error, 1)
	program := &Program{ServerURL: "http://mikoshi.test", Token: token, Folder: t.TempDir(), dialer: n.dial}
	go func() { ended <- program.Run(ctx) }()
	return ended, cancel
}

// serve answers the requests with a handler until the test ends.
func (n *network) serve(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	httpServer := &http.Server{Handler: handler, ReadTimeout: time.Minute, ConnState: func(_ net.Conn, state http.ConnState) {
		switch state {
		case http.StateNew:
			n.open.Add(1)
		case http.StateClosed, http.StateHijacked:
			n.open.Add(-1)
		}
	}}
	listener := n.listen()
	go func() { _ = httpServer.Serve(listener) }()
	t.Cleanup(func() { _ = httpServer.Close() })
}

// serveSocket accepts every connection, and gives it to handle.
func (n *network) serveSocket(t *testing.T, handle func(socket *websocket.Conn)) {
	t.Helper()
	n.serve(t, func(w http.ResponseWriter, r *http.Request) {
		socket, err := websocket.Accept(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer func() { _ = socket.CloseNow() }()
		handle(socket)
	})
}

// machines knows one token, until it is revoked.
type machines struct {
	server.Database // The program sends nothing that needs the rest.

	id      uuid.UUID
	revoked atomic.Bool
}

func (m *machines) FindActiveMachine(_ context.Context, hash []byte) (store.Machine, error) {
	want := sha256.Sum256([]byte(token))
	if m.revoked.Load() || !bytes.Equal(hash, want[:]) {
		return store.Machine{}, pgx.ErrNoRows
	}
	return store.Machine{ID: m.id}, nil
}

func (*machines) Next(context.Context, store.Machine, bool) (protocol.Message, error) {
	return protocol.Message{}, database.ErrNoMessage
}

func (*machines) Expire(context.Context, time.Time) ([]uuid.UUID, error) { return nil, nil }

func (*machines) Forget(context.Context) error { return nil }

// serveMikoshi runs the real server until the returned function stops it.
func (n *network) serveMikoshi(t *testing.T, machines *machines) (stop func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	listener := n.listen()
	done := make(chan error, 1)
	go func() { done <- server.Serve(ctx, listener, machines, server.Settings{QuestionExpiry: time.Hour}) }()
	return func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
}

func wantEnd(t *testing.T, done <-chan error, want error, limit time.Duration) {
	t.Helper()
	select {
	case err := <-done:
		if !errors.Is(err, want) {
			t.Errorf("Run() = %v, want %v", err, want)
		}
	case <-time.After(limit):
		t.Fatalf("the program still runs after %v", limit)
	}
}

func wantRunning(t *testing.T, done <-chan error) {
	t.Helper()
	select {
	case err := <-done:
		t.Fatalf("Run() = %v, want it to continue", err)
	default:
	}
}

// captureLogs returns what is logged until the test ends.
func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var logs bytes.Buffer
	previous, output, flags := slog.Default(), log.Writer(), log.Flags()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() {
		slog.SetDefault(previous)
		// SetDefault also redirects the log package.
		log.SetOutput(output)
		log.SetFlags(flags)
	})
	return &logs
}

func TestTheProgramConnectsAgainAfterARestartOfTheServer(t *testing.T) {
	logs := captureLogs(t)
	synctest.Test(t, func(t *testing.T) {
		n, machines := newNetwork(), &machines{id: uuid.New()}
		stopServer := n.serveMikoshi(t, machines)
		done, stop := n.start(t)
		time.Sleep(time.Hour)
		if len(n.dials) != 1 {
			t.Errorf("%d connections in an hour, want 1", len(n.dials))
		}

		stopServer()
		time.Sleep(10 * time.Second)
		stopServer = n.serveMikoshi(t, machines)
		time.Sleep(2 * maxWait)
		connected := len(n.dials)
		time.Sleep(time.Hour)
		if len(n.dials) != connected {
			t.Error("the program is not back online")
		}

		stop()
		wantEnd(t, done, nil, time.Second)
		stopServer()
	})
	if got := strings.Count(logs.String(), "msg=connected"); got != 2 {
		t.Errorf("connected %d times, want 2. Logs:\n%s", got, logs)
	}
	if !strings.Contains(logs.String(), "the server is stopping") {
		t.Errorf("the logs do not say why the connection ended:\n%s", logs)
	}
	if strings.Contains(logs.String(), token) {
		t.Errorf("the token is in the logs:\n%s", logs)
	}
}

func TestTheWaitGrowsUpToAMaximum(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := newNetwork()
		done, stop := n.start(t)
		previous, want, waits := <-n.dials, minWait, map[time.Duration]bool{}
		for attempt := range 20 {
			next := <-n.dials
			wait := next.Sub(previous)
			if wait < want/2 || wait > want {
				t.Errorf("wait %d = %v, want between %v and %v", attempt+1, wait, want/2, want)
			}
			waits[wait] = true
			previous, want = next, min(2*want, maxWait)
		}
		if len(waits) < 15 {
			t.Errorf("%d different waits out of 20, want them to be random", len(waits))
		}
		stop()
		wantEnd(t, done, nil, time.Millisecond)
	})
}

func TestTheWaitOnlyStartsAgainAfterALastingConnection(t *testing.T) {
	for name, test := range map[string]struct {
		lasts   time.Duration
		maximum time.Duration
		minimum time.Duration
	}{
		"dropped at once": {0, maxWait, maxWait / 2},
		"lasting":         {maxWait, minWait, minWait / 2},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				n := newNetwork()
				n.serveSocket(t, func(*websocket.Conn) {
					select {
					case <-time.After(test.lasts):
					case <-t.Context().Done():
					}
				})
				_, stop := n.start(t)
				time.Sleep(time.Hour)
				stop()
				synctest.Wait()
				var last, previous time.Time
				for len(n.dials) > 0 {
					previous, last = last, <-n.dials
				}
				wait := last.Sub(previous) - test.lasts
				if wait < test.minimum || wait > test.maximum {
					t.Errorf("wait = %v, want between %v and %v", wait, test.minimum, test.maximum)
				}
			})
		})
	}
}

func TestARefusedTokenStopsTheProgram(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n, machines := newNetwork(), &machines{id: uuid.New()}
		stopServer := n.serveMikoshi(t, machines)
		defer stopServer()

		done, _ := n.start(t)
		time.Sleep(time.Minute)
		wantRunning(t, done)
		machines.revoked.Store(true)
		wantEnd(t, done, ErrTokenRefused, time.Minute)
		if len(n.dials) != 1 {
			t.Errorf("%d attempts, want 1: the close code says that the token is revoked", len(n.dials))
		}

		done, _ = n.start(t)
		wantEnd(t, done, ErrTokenRefused, time.Second)
	})
}

// Only the server can say that a token is refused. Anything else can be a
// passing failure, for example of the hosting platform.
func TestOtherAnswersAreTriedAgain(t *testing.T) {
	for _, status := range []int{200, 400, 401, 403, 404, 407, 426, 429, 500, 502, 503} {
		synctest.Test(t, func(t *testing.T) {
			n := newNetwork()
			n.serve(t, func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("WWW-Authenticate", `Basic realm="Bearer"`)
				w.WriteHeader(status)
			})
			done, _ := n.start(t)
			time.Sleep(time.Hour)
			wantRunning(t, done)
			if len(n.dials) < 60 {
				t.Errorf("status %d: %d attempts in an hour, want at least 60", status, len(n.dials))
			}
			synctest.Wait()
			if open := n.open.Load(); open > 0 {
				t.Errorf("status %d: %d connections are still open", status, open)
			}
		})
	}
}

func TestTheTokenDoesNotFollowARedirect(t *testing.T) {
	for _, target := range []string{"http://mikoshi.test/elsewhere", "http://evil.test/", "/elsewhere"} {
		synctest.Test(t, func(t *testing.T) {
			n := newNetwork()
			n.serve(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != protocol.ConnectPath || r.URL.RawQuery != "" || r.Host != "mikoshi.test" {
					t.Errorf("request to %s%s, want none", r.Host, r.URL)
				}
				http.Redirect(w, r, target, http.StatusTemporaryRedirect)
			})
			done, _ := n.start(t)
			time.Sleep(time.Minute)
			wantRunning(t, done)
		})
	}
}

func TestAnotherVersionOfTheProtocolStopsTheProgram(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := newNetwork()
		codes := make(chan websocket.StatusCode, 1)
		n.serveSocket(t, func(socket *websocket.Conn) {
			message := `{"version":1,"type":"hello","id":"0197a3c2-7b1e-7c4d-9a52-3f6e8d1b2c4a","body":{}}`
			if err := socket.Write(t.Context(), websocket.MessageText, []byte(message)); err != nil {
				t.Error(err)
			}
			for {
				if _, _, err := socket.Read(context.WithoutCancel(t.Context())); err != nil {
					codes <- websocket.CloseStatus(err)
					return
				}
			}
		})
		done, _ := n.start(t)
		wantEnd(t, done, ErrUnsupportedVersion, time.Second)
		if got := <-codes; got != protocol.CloseUnsupportedVersion {
			t.Errorf("close code = %d, want %d", got, protocol.CloseUnsupportedVersion)
		}

		n.serveSocket(t, func(socket *websocket.Conn) {
			_ = socket.Close(protocol.CloseUnsupportedVersion, "too old")
		})
		done, _ = n.start(t)
		wantEnd(t, done, ErrUnsupportedVersion, time.Second)
	})
}

func TestTwoProgramsWithTheSameTokenDoNotFight(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := newNetwork()
		stopServer := n.serveMikoshi(t, &machines{id: uuid.New()})
		first, stopFirst := n.start(t)
		time.Sleep(time.Hour)
		second, stopSecond := n.start(t)
		time.Sleep(maxWait/2 - time.Second)
		if len(n.dials) != 2 {
			t.Errorf("%d connections, want 2: the first program must not come back at once", len(n.dials))
		}
		time.Sleep(time.Hour)
		wantRunning(t, first)
		wantRunning(t, second)
		if len(n.dials) > 122 {
			t.Errorf("%d connections in an hour, want two a minute at most", len(n.dials))
		}
		stopFirst()
		stopSecond()
		stopServer()
	})
}

// After a sleep of the laptop, nothing says that the connection is lost.
func TestASilentServerIsLeft(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := newNetwork()
		n.serve(t, func(w http.ResponseWriter, r *http.Request) {
			socket, err := websocket.Accept(w, r, nil)
			if err != nil {
				t.Error(err)
				return
			}
			_, _, _ = socket.Read(context.WithoutCancel(t.Context()))
			<-t.Context().Done()
		})
		n.start(t)
		first := <-n.dials
		if took := (<-n.dials).Sub(first); took < silenceLimit || took > silenceLimit+maxWait {
			t.Errorf("connected again after %v, want just over %v", took, silenceLimit)
		}
	})
}

func TestTheProgramStopsQuickly(t *testing.T) {
	forever := func(t *testing.T) { <-t.Context().Done() }
	tests := map[string]func(t *testing.T, n *network){
		"while it waits": func(*testing.T, *network) {},
		"during the handshake": func(t *testing.T, n *network) {
			n.serve(t, func(http.ResponseWriter, *http.Request) { forever(t) })
		},
		"while the server accepts nothing": func(_ *testing.T, n *network) { n.listen() },
		"with a server that ignores the end": func(t *testing.T, n *network) {
			n.serveSocket(t, func(socket *websocket.Conn) {
				_, _, _ = socket.Read(context.WithoutCancel(t.Context()))
				forever(t)
			})
		},
		"with a server that reads nothing": func(t *testing.T, n *network) {
			n.serveSocket(t, func(*websocket.Conn) { forever(t) })
		},
	}
	for name, prepare := range tests {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				n := newNetwork()
				prepare(t, n)
				done, stop := n.start(t)
				time.Sleep(5 * time.Second)
				wantRunning(t, done)
				stop()
				wantEnd(t, done, nil, closeTimeout+time.Millisecond)
			})
		})
	}
}

func TestTheServerLearnsThatTheProgramStops(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := newNetwork()
		codes := make(chan websocket.StatusCode, 1)
		hello, err := protocol.Encode(protocol.New(protocol.Hello{Build: "1.2.3"}))
		if err != nil {
			t.Fatal(err)
		}
		received := 0
		n.serveSocket(t, func(socket *websocket.Conn) {
			if err := socket.Write(t.Context(), websocket.MessageText, hello); err != nil {
				t.Error(err)
			}
			for {
				_, data, err := socket.Read(context.WithoutCancel(t.Context()))
				if err != nil {
					codes <- websocket.CloseStatus(err)
					return
				}
				message, err := protocol.Decode(data)
				if _, ok := message.Body.(protocol.Hello); !ok {
					t.Errorf("received %+v, %v, want a hello", message, err)
				}
				received++
			}
		})
		done, stop := n.start(t)
		time.Sleep(time.Second)
		stop()
		wantEnd(t, done, nil, time.Second)
		if got := <-codes; got != websocket.StatusNormalClosure {
			t.Errorf("close code = %d, want %d", got, websocket.StatusNormalClosure)
		}
		if received != 1 {
			t.Errorf("%d messages received, want the hello only", received)
		}
	})
}

func TestInvalidMessagesAreRefusedWithoutEndingTheConnection(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := newNetwork()
		answers := make(chan protocol.Message, 10)
		hello, err := protocol.Encode(protocol.New(protocol.Hello{Build: "1.2.3"}))
		if err != nil {
			t.Fatal(err)
		}
		n.serveSocket(t, func(socket *websocket.Conn) {
			// Only the first hello counts. The last one is an error, which never gets an error in return.
			go func() {
				for _, message := range []string{string(hello), string(hello), "nonsense", `{"version":1,"type":"error"}`} {
					if err := socket.Write(t.Context(), websocket.MessageText, []byte(message)); err != nil {
						t.Error(err)
					}
				}
			}()
			for {
				_, data, err := socket.Read(context.WithoutCancel(t.Context()))
				if err != nil {
					return
				}
				message, _ := protocol.Decode(data)
				answers <- message
			}
		})
		done, _ := n.start(t)
		time.Sleep(10 * time.Second)
		wantRunning(t, done)
		if len(n.dials) != 1 || len(answers) != 2 {
			t.Fatalf("%d connections and %d messages, want 1 and 2", len(n.dials), len(answers))
		}
		<-answers // The hello.
		if refusal, ok := (<-answers).Body.(protocol.Error); !ok || refusal.Code != protocol.CodeInvalid {
			t.Errorf("answer = %+v, want %s", refusal, protocol.CodeInvalid)
		}
	})
}

func TestAnUnknownCertificateIsRefused(t *testing.T) {
	httpServer := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("the token was sent")
	}))
	defer httpServer.Close()
	_, err := (&Program{ServerURL: httpServer.URL, Token: token}).connect(t.Context())
	if _, ok := errors.AsType[*tls.CertificateVerificationError](err); !ok {
		t.Errorf("connect() = %v, want an error about the certificate", err)
	}
}

// A network that swallows everything must not leave attempts behind.
func TestAnAttemptIsLimitedInTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := newNetwork()
		n.listen()
		done, stop := n.start(t)
		first := <-n.dials
		if took := (<-n.dials).Sub(first); took < dialTimeout || took > dialTimeout+minWait {
			t.Errorf("second attempt after %v, want just over %v", took, dialTimeout)
		}
		stop()
		wantEnd(t, done, nil, time.Millisecond)
	})
}

func TestTheSizeOfAMessageIsLimited(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := newNetwork()
		answers, codes := make(chan protocol.Message, 1), make(chan websocket.StatusCode, 1)
		n.serveSocket(t, func(socket *websocket.Conn) {
			largest := bytes.Repeat([]byte("a"), protocol.MaxSize)
			if err := socket.Write(t.Context(), websocket.MessageText, largest); err != nil {
				t.Error(err)
			}
			_, data, err := socket.Read(t.Context())
			if err != nil {
				t.Error(err)
				return
			}
			answer, _ := protocol.Decode(data)
			answers <- answer
			go func() { _ = socket.Write(t.Context(), websocket.MessageText, append(largest, 'a')) }()
			_, _, err = socket.Read(t.Context())
			codes <- websocket.CloseStatus(err)
			<-t.Context().Done()
		})
		n.start(t)
		if refusal, ok := (<-answers).Body.(protocol.Error); !ok || refusal.Code != protocol.CodeInvalid {
			t.Errorf("answer = %+v, want %s", refusal, protocol.CodeInvalid)
		}
		if got := <-codes; got != websocket.StatusMessageTooBig {
			t.Errorf("close code = %d, want %d", got, websocket.StatusMessageTooBig)
		}
	})
}

// The server sends a message that needs an answer, and never reads the answer.
func TestASlowServerIsLeft(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := newNetwork()
		n.serveSocket(t, func(socket *websocket.Conn) {
			_ = socket.Write(t.Context(), websocket.MessageText, []byte("nonsense"))
			<-t.Context().Done()
		})
		n.start(t)
		first := <-n.dials
		if took := (<-n.dials).Sub(first); took < sendTimeout || took > sendTimeout+minWait {
			t.Errorf("connected again after %v, want just over %v", took, sendTimeout)
		}
	})
}

// The verdict does not depend on whether the server reads the refusal.
func TestAnotherVersionStopsTheProgramWhenTheServerReadsNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := newNetwork()
		n.serveSocket(t, func(socket *websocket.Conn) {
			message := `{"version":1,"type":"hello","id":"0197a3c2-7b1e-7c4d-9a52-3f6e8d1b2c4a","body":{}}`
			_ = socket.Write(t.Context(), websocket.MessageText, []byte(message))
			<-t.Context().Done()
		})
		done, _ := n.start(t)
		wantEnd(t, done, ErrUnsupportedVersion, sendTimeout+closeTimeout+time.Second)
	})
}

func TestTheRefusalsOfTheServerAreLogged(t *testing.T) {
	for message, want := range map[string]string{
		`{"version":1,"type":"error"}`: protocol.ErrUnreadableError.Error(),
		`{"version":1,"type":"error","id":"0197a3c2-7b1e-7c4d-9a52-3f6e8d1b2c4a","body":{"code":"other","message":"no luck"}}`: "no luck",
	} {
		logs := captureLogs(t)
		synctest.Test(t, func(t *testing.T) {
			n := newNetwork()
			n.serveSocket(t, func(socket *websocket.Conn) {
				_ = socket.Write(t.Context(), websocket.MessageText, []byte(message))
				_, _, _ = socket.Read(t.Context())
			})
			done, stop := n.start(t)
			time.Sleep(time.Second)
			stop()
			wantEnd(t, done, nil, time.Second)
		})
		if !strings.Contains(logs.String(), want) {
			t.Errorf("logs = %q, want %q", logs, want)
		}
	}
}

func TestTheSizeOfTheHeadersIsLimited(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := newNetwork()
		n.serve(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("X-Large", strings.Repeat("a", 2*maxHeaderSize))
			w.WriteHeader(http.StatusServiceUnavailable)
		})
		_, err := (&Program{ServerURL: "http://mikoshi.test", Token: token, dialer: n.dial}).connect(t.Context())
		if err == nil || strings.Contains(err.Error(), "503") {
			t.Errorf("connect() = %v, want an error about the size of the headers", err)
		}
	})
}
