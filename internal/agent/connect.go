package agent

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/coder/websocket"

	"github.com/madaagain/mikoshi/internal/protocol"
	"github.com/madaagain/mikoshi/internal/version"
)

const (
	dialTimeout = 15 * time.Second
	sendTimeout = 10 * time.Second

	// silenceLimit is how long the server can send nothing. It sends a ping every
	// 30 seconds, so the connection is lost after that.
	silenceLimit = time.Minute

	// closeTimeout is how long the server has to agree to the end of the
	// connection.
	closeTimeout = 3 * time.Second

	// The server cannot fill the memory or the logs.
	maxHeaderSize = 64 * 1024
	maxLogged     = 500
)

// connect opens a connection and keeps it until it ends. It returns how long the
// connection lasted, and why it ended.
func (p Program) connect(ctx context.Context) (time.Duration, error) {
	connection, err := p.dial(ctx)
	if err != nil {
		return 0, err
	}
	start := time.Now()
	defer func() { _ = connection.socket.CloseNow() }()
	stop := context.AfterFunc(ctx, func() {
		connection.close(websocket.StatusNormalClosure, "the local program is stopping")
	})
	defer stop()

	// Canceling a read cuts the connection before the server learns why.
	err = connection.receive(context.WithoutCancel(ctx))
	return time.Since(start), explain(err)
}

// connection is an open WebSocket to the server.
type connection struct {
	socket *websocket.Conn
	tcp    net.Conn
}

func (p Program) dial(ctx context.Context) (*connection, error) {
	ctx, cancel := context.WithTimeout(ctx, dialTimeout)
	defer cancel()
	address, err := url.JoinPath(p.ServerURL, protocol.ConnectPath)
	if err != nil {
		return nil, err
	}
	dialer := p.dialer
	if dialer == nil {
		dialer = (&net.Dialer{}).DialContext
	}

	var tcp net.Conn
	var keep func() bool
	client := &http.Client{
		Transport: &http.Transport{
			Proxy: http.ProxyFromEnvironment,
			// The context that the transport gives outlives a canceled request, and so
			// would a TLS handshake. Here, the connection ends with the attempt.
			DialContext: func(_ context.Context, network, address string) (net.Conn, error) {
				conn, err := dialer(ctx, network, address)
				if err != nil {
					return nil, err
				}
				tcp = watchedConn{conn}
				keep = context.AfterFunc(ctx, func() { _ = conn.Close() })
				return tcp, nil
			},
			MaxResponseHeaderBytes: maxHeaderSize,
		},
		CheckRedirect: refuseRedirect,
	}
	socket, response, err := websocket.Dial(ctx, address, &websocket.DialOptions{
		HTTPClient: client,
		HTTPHeader: http.Header{"Authorization": {"Bearer " + p.Token}},
	})
	if response != nil && response.Body != nil { // There is none after a success.
		_ = response.Body.Close()
	}
	if err == nil {
		keep()
		socket.SetReadLimit(protocol.MaxSize)
		return &connection{socket: socket, tcp: tcp}, nil
	}
	if response == nil || response.StatusCode == http.StatusSwitchingProtocols {
		return nil, err
	}
	return nil, explainStatus(response)
}

// refuseRedirect keeps the token from another server, or from a request without TLS.
func refuseRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

// explainStatus turns a response that is not the expected one into an error.
func explainStatus(response *http.Response) error {
	// Something in front of the server, such as a proxy, can also answer 401.
	scheme, _, _ := strings.Cut(response.Header.Get("WWW-Authenticate"), " ")
	if response.StatusCode == http.StatusUnauthorized && strings.EqualFold(scheme, "Bearer") {
		return ErrTokenRefused
	}
	return fmt.Errorf("the server answered %d %s", response.StatusCode, http.StatusText(response.StatusCode))
}

// receive reads messages until the connection ends, and returns why.
func (c *connection) receive(ctx context.Context) error {
	greeted := false
	for {
		_, data, err := c.socket.Read(ctx)
		if err != nil {
			return err
		}
		message, err := protocol.Decode(data)
		if refusal, refused := errors.AsType[protocol.Error](err); refused {
			err := c.send(ctx, refusal)
			if refusal.Code == protocol.CodeUnsupportedVersion {
				c.close(protocol.CloseUnsupportedVersion, refusal.Message)
				return ErrUnsupportedVersion
			}
			if err != nil {
				return err
			}
			continue
		}
		if err != nil {
			slog.Warn("the server refused a message", "error", err)
			continue
		}
		switch body := message.Body.(type) {
		case protocol.Hello:
			if greeted {
				continue
			}
			greeted = true
			slog.Info("connected", "server_version", shorten(body.Build))
			// The server speaks first, so that the two never wait for each other to read.
			if err := c.send(ctx, protocol.Hello{Build: version.Get().Version}); err != nil {
				return err
			}
		case protocol.Error:
			slog.Warn("the server refused a message", "code", shorten(string(body.Code)), "message", shorten(body.Message))
		}
	}
}

func (c *connection) send(ctx context.Context, body protocol.Body) error {
	data, err := protocol.Encode(protocol.New(body))
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	return c.socket.Write(ctx, websocket.MessageText, data)
}

// close tells the server why the connection ends, and waits a little for it.
func (c *connection) close(code websocket.StatusCode, reason string) {
	cut := time.AfterFunc(closeTimeout, func() { _ = c.tcp.Close() })
	defer cut.Stop()
	// The connection is over in both cases, so an error changes nothing.
	_ = c.socket.Close(code, reason)
}

// explain turns the end of a connection into an error for a person.
func explain(err error) error {
	if errors.Is(err, os.ErrDeadlineExceeded) {
		return fmt.Errorf("the server sent nothing for %v", silenceLimit)
	}
	closed, ok := errors.AsType[websocket.CloseError](err)
	if !ok {
		return err
	}
	switch closed.Code {
	case protocol.CloseRevoked:
		return ErrTokenRefused
	case protocol.CloseUnsupportedVersion:
		return ErrUnsupportedVersion
	case protocol.CloseReplaced:
		return errReplaced
	}
	return fmt.Errorf("the server closed the connection with code %d: %s", closed.Code, closed.Reason)
}

// shorten limits what the server can write in the logs.
func shorten(text string) string {
	if len(text) <= maxLogged {
		return text
	}
	return strings.ToValidUTF8(text[:maxLogged], "") + "..."
}

// watchedConn fails when nothing arrives for too long. Without it, a connection
// that a sleeping laptop has lost would look open forever.
type watchedConn struct{ net.Conn }

func (c watchedConn) Read(p []byte) (int, error) {
	if err := c.SetReadDeadline(time.Now().Add(silenceLimit)); err != nil {
		return 0, err
	}
	return c.Conn.Read(p)
}
