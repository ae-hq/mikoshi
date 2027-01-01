// Package email sends the emails of the server.
package email

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"
)

// ErrRefused means that the service answered, and did not take the email. After any other
// error, such as a lost answer, the email may still arrive.
var ErrRefused = errors.New("the service refused the email")

// Email is one message to one person.
type Email struct {
	To, Subject, Text, HTML string
}

// Sender sends an email, or says why it cannot. It has its own time limit.
type Sender interface {
	Send(ctx context.Context, email Email) error
}

// Log writes the emails in the logs instead of sending them. It is only for a server
// that nobody else can reach, because the codes are in them.
type Log struct{}

// Send implements Sender.
func (Log) Send(_ context.Context, email Email) error {
	slog.Info("this server sends no email, so here it is", "to", email.To, "subject", email.Subject)
	return nil
}

const (
	resendURL     = "https://api.resend.com/emails"
	sendTimeout   = 10 * time.Second
	maxErrorBytes = 4 << 10
)

// Resend sends emails through the HTTP API of https://resend.com.
type Resend struct {
	// Key is an API key that is allowed to send.
	Key string
	// From is the sender, such as "Mikoshi <login@example.com>".
	From string
	// URL replaces the address of the API in the tests.
	URL string
}

// Send implements Sender. Its errors never contain the email or the key.
func (r Resend) Send(ctx context.Context, email Email) error {
	body, err := json.Marshal(struct {
		From    string   `json:"from"`
		To      []string `json:"to"`
		Subject string   `json:"subject"`
		Text    string   `json:"text"`
		HTML    string   `json:"html"`
	}{r.From, []string{email.To}, email.Subject, email.Text, email.HTML})
	if err != nil {
		return fmt.Errorf("write the request to Resend: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	address := r.URL
	if address == "" {
		address = resendURL
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, address, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("write the request to Resend: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+r.Key)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("User-Agent", "mikoshi")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return fmt.Errorf("reach Resend: %w", err)
	}
	// Nothing can be done about a response that does not close.
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode == http.StatusOK {
		return nil
	}
	// The message of Resend can contain the address of a person, so only its name is kept.
	var refusal struct {
		Name string `json:"name"`
	}
	_ = json.UnmarshalRead(io.LimitReader(response.Body, maxErrorBytes), &refusal)
	return fmt.Errorf("%w: Resend answers %d, %q", ErrRefused, response.StatusCode, refusal.Name)
}
