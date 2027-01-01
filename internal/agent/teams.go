package agent

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/madaagain/mikoshi/internal/protocol"
)

const (
	teamsTimeout = 15 * time.Second
	// maxTeamsSize covers thousands of teams.
	maxTeamsSize = 1024 * 1024
)

// Teams asks the server for the teams of the owner of this machine.
func (p *Program) Teams(ctx context.Context) ([]protocol.Team, error) {
	ctx, cancel := context.WithTimeout(ctx, teamsTimeout)
	defer cancel()
	address, err := url.JoinPath(p.ServerURL, protocol.TeamsPath)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+p.Token)
	client := &http.Client{CheckRedirect: refuseRedirect}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return nil, explainStatus(response)
	}
	var answer protocol.Teams
	if err := json.UnmarshalRead(io.LimitReader(response.Body, maxTeamsSize), &answer); err != nil {
		return nil, fmt.Errorf("read the teams that the server sent: %w", err)
	}
	return answer.Teams, nil
}
