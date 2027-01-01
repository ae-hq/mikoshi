package email

import (
	"encoding/json/v2"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestResendSendsTheCode(t *testing.T) {
	var got map[string]any
	var key string
	service := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		key = r.Header.Get("Authorization")
		if err := json.UnmarshalRead(r.Body, &got); err != nil {
			t.Error(err)
		}
	}))
	defer service.Close()
	sender := Resend{Key: "s3cret", From: "Mikoshi <login@example.com>", URL: service.URL}
	if err := sender.Send(t.Context(), SignInCode("ada@example.com", "12345678", "mikoshi.example.com", 10*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if key != "Bearer s3cret" || got["from"] != sender.From || got["subject"] != "Your Mikoshi code: 1234 5678" {
		t.Errorf("key = %q, request = %v", key, got)
	}
	if to, ok := got["to"].([]any); !ok || len(to) != 1 || to[0] != "ada@example.com" {
		t.Errorf("to = %v, want ada only", got["to"])
	}
	for _, part := range []string{"text", "html"} {
		body, _ := got[part].(string)
		for _, want := range []string{"1234 5678", "mikoshi.example.com", "10 minutes"} {
			if !strings.Contains(body, want) {
				t.Errorf("%s = %q, want %q in it", part, body, want)
			}
		}
	}
}

func TestTheErrorsOfResendHideTheEmailAndTheKey(t *testing.T) {
	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"statusCode":403,"name":"validation_error","message":"You cannot write to ada@example.com"}`))
	}))
	sender := Resend{Key: "s3cret", From: "login@example.com", URL: service.URL}
	message := SignInCode("ada@example.com", "12345678", "mikoshi.example.com", time.Minute)
	refused := sender.Send(t.Context(), message)
	service.Close()
	unreachable := sender.Send(t.Context(), message)
	if refused == nil || unreachable == nil {
		t.Fatalf("errors = %v and %v, want both", refused, unreachable)
	}
	if !errors.Is(refused, ErrRefused) || errors.Is(unreachable, ErrRefused) {
		t.Errorf("errors = %v and %v, want only the first one to be a refusal", refused, unreachable)
	}
	if !strings.Contains(refused.Error(), "403") || !strings.Contains(refused.Error(), "validation_error") {
		t.Errorf("error = %v, want what Resend says", refused)
	}
	for _, secret := range []string{"ada@", "1234", "s3cret"} {
		if strings.Contains(refused.Error()+unreachable.Error(), secret) {
			t.Errorf("%q is in %v or %v", secret, refused, unreachable)
		}
	}
}
