package agent

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/madaagain/mikoshi/internal/protocol"
)

const (
	requestTimeout = 15 * time.Second
	// bodyTimeout covers a large page on a slow network. The server has the same limit.
	bodyTimeout = time.Minute
	// maxAnswerSize covers thousands of teams, and more than a page of the largest
	// messages.
	maxAnswerSize = 16 * protocol.MaxSize
)

// errNotFound means that something does not exist, or that this person cannot see it.
var errNotFound = errors.New("the server answered 404 Not Found")

// Teams asks the server for the teams of the owner of this machine.
func (p *Program) Teams(ctx context.Context) ([]protocol.Team, error) {
	answer, err := request[protocol.Teams](ctx, p, http.MethodGet, protocol.TeamsPath, nil)
	return answer.Teams, err
}

func (p *Program) teammates(ctx context.Context, team uuid.UUID) ([]protocol.Teammate, error) {
	path := strings.NewReplacer("{team}", team.String()).Replace(protocol.TeammatesPath)
	answer, err := request[protocol.Teammates](ctx, p, http.MethodGet, path, nil)
	return answer.Teammates, err
}

// Thread returns the last messages of a thread, or the ones before a message.
func (p *Program) Thread(ctx context.Context, team, id uuid.UUID, before *uuid.UUID) (protocol.Thread, error) {
	query := url.Values{}
	if before != nil {
		query.Set("before", before.String())
	}
	return p.askThread(ctx, http.MethodGet, protocol.ThreadPath, team, id, query)
}

func (p *Program) closeThread(ctx context.Context, team, id uuid.UUID) (protocol.Thread, error) {
	return p.askThread(ctx, http.MethodPost, protocol.ClosePath, team, id, nil)
}

func (p *Program) askThread(ctx context.Context, method, path string, team, id uuid.UUID, query url.Values) (protocol.Thread, error) {
	path = strings.NewReplacer("{team}", team.String(), "{thread}", id.String()).Replace(path)
	thread, err := request[protocol.Thread](ctx, p, method, path, query)
	if err != nil {
		return thread, err
	}
	// A state is shown as it is, so it cannot be any text.
	states := []protocol.State{thread.State}
	for _, message := range thread.Messages {
		states = append(states, message.State)
	}
	if slices.ContainsFunc(states, func(state protocol.State) bool { return !state.Exists() }) {
		return protocol.Thread{}, fmt.Errorf("%w: a state that does not exist", errUnavailable)
	}
	return thread, nil
}

// request asks the server for something, with the token of the machine.
func request[T any](ctx context.Context, p *Program, method, path string, query url.Values) (answer T, err error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	limit := time.AfterFunc(requestTimeout, cancel)
	defer limit.Stop()
	address, err := url.JoinPath(p.ServerURL, path) //nolint:gosec // The path only has constants and UUIDs.
	if err != nil {
		return answer, err
	}
	if len(query) > 0 {
		address += "?" + query.Encode()
	}
	asked, err := http.NewRequestWithContext(ctx, method, address, nil)
	if err != nil {
		return answer, err
	}
	asked.Header.Set("Authorization", "Bearer "+p.Token)
	client := &http.Client{CheckRedirect: refuseRedirect}
	response, err := client.Do(asked)
	if err != nil {
		return answer, fmt.Errorf("%w: %w", errUnavailable, err)
	}
	limit.Reset(bodyTimeout)
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode == http.StatusNotFound {
		return answer, errNotFound
	}
	if response.StatusCode != http.StatusOK {
		return answer, explainStatus(response)
	}
	if err := json.UnmarshalRead(io.LimitReader(response.Body, maxAnswerSize), &answer); err != nil {
		return answer, fmt.Errorf("%w: read the answer of the server: %w", errUnavailable, err)
	}
	return answer, nil
}
