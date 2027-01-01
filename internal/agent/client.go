package agent

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"net"
	"net/http"
	"path/filepath"
	"uuid"

	"github.com/madaagain/mikoshi/internal/protocol"
)

// Client is what the commands use to talk to the program that runs on this machine. Its
// errors are Failures.
type Client struct {
	// Folder is the one of the program.
	Folder string
	Caller Caller
}

// Team returns the team of the caller.
func (c Client) Team(ctx context.Context) (TeamView, error) {
	return call[TeamView](ctx, c, teamPath, teamRequest{Caller: c.Caller})
}

// Thread returns the last messages of a thread, or the ones before a message.
func (c Client) Thread(ctx context.Context, id uuid.UUID, before *uuid.UUID) (protocol.Thread, error) {
	return call[protocol.Thread](ctx, c, threadPath, threadRequest{Caller: c.Caller, Thread: id, Before: before})
}

func call[Answer any](ctx context.Context, c Client, path string, request any) (answer Answer, err error) {
	body, err := json.Marshal(request)
	if err != nil {
		return answer, err
	}
	message, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://mikoshi"+path, bytes.NewReader(body))
	if err != nil {
		return answer, err
	}
	client := &http.Client{Transport: &http.Transport{
		DisableKeepAlives: true,
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", filepath.Join(c.Folder, socketName))
		},
	}}
	response, err := client.Do(message)
	if ctx.Err() != nil {
		return answer, ctx.Err()
	}
	if err != nil {
		return answer, explainCall(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode == http.StatusOK {
		if err := json.UnmarshalRead(response.Body, &answer); err != nil {
			return answer, explainCall(err)
		}
		return answer, nil
	}
	var failure Failure
	if err := json.UnmarshalRead(response.Body, &failure); err != nil || failure.Message == "" {
		return answer, Failure{Unexpected, "The program that runs on this machine is another version of Mikoshi. Start \"mikoshi connect\" again."}
	}
	return answer, failure
}

func explainCall(err error) error {
	if dial, ok := errors.AsType[*net.OpError](err); ok && dial.Op == "dial" {
		return Failure{NotRunning, "Mikoshi does not run on this machine. Its owner can start it with \"mikoshi connect\", in a terminal."}
	}
	return Failure{NotRunning, "Mikoshi stopped before it answered. Its owner can start it with \"mikoshi connect\", in a terminal."}
}
