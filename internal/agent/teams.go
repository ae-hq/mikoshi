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
	readTimeout = 15 * time.Second
	// bodyTimeout covers a large page on a slow network. The server has the same limit.
	bodyTimeout = time.Minute
	// maxReadSize covers thousands of teams, and more than a page of the largest
	// messages.
	maxReadSize = 16 * protocol.MaxSize
)

// errNotFound means that something does not exist, or that this person cannot see it.
var errNotFound = errors.New("the server answered 404 Not Found")

// Teams asks the server for the teams of the owner of this machine.
func (p *Program) Teams(ctx context.Context) ([]protocol.Team, error) {
	answer, err := read[protocol.Teams](ctx, p, protocol.TeamsPath, nil)
	return answer.Teams, err
}

func (p *Program) teammates(ctx context.Context, team uuid.UUID) ([]protocol.Teammate, error) {
	path := strings.NewReplacer("{team}", team.String()).Replace(protocol.TeammatesPath)
	answer, err := read[protocol.Teammates](ctx, p, path, nil)
	return answer.Teammates, err
}

// thread returns the last messages of a thread, or the ones before a message.
func (p *Program) thread(ctx context.Context, team, id uuid.UUID, before *uuid.UUID) (protocol.Thread, error) {
	path := strings.NewReplacer("{team}", team.String(), "{thread}", id.String()).Replace(protocol.ThreadPath)
	query := url.Values{}
	if before != nil {
		query.Set("before", before.String())
	}
	thread, err := read[protocol.Thread](ctx, p, path, query)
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

// read asks the server for something, with the token of the machine.
func read[T any](ctx context.Context, p *Program, path string, query url.Values) (answer T, err error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	limit := time.AfterFunc(readTimeout, cancel)
	defer limit.Stop()
	address, err := url.JoinPath(p.ServerURL, path) //nolint:gosec // The path only has constants and UUIDs.
	if err != nil {
		return answer, err
	}
	if len(query) > 0 {
		address += "?" + query.Encode()
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return answer, err
	}
	request.Header.Set("Authorization", "Bearer "+p.Token)
	client := &http.Client{CheckRedirect: refuseRedirect}
	response, err := client.Do(request)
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
	if err := json.UnmarshalRead(io.LimitReader(response.Body, maxReadSize), &answer); err != nil {
		return answer, fmt.Errorf("%w: read the answer of the server: %w", errUnavailable, err)
	}
	return answer, nil
}
