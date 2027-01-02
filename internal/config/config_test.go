package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoadServer(t *testing.T) {
	tests := map[string]struct {
		port    string
		want    uint16
		wantErr bool
	}{
		"default":      {port: "", want: 8080},
		"custom":       {port: "3000", want: 3000},
		"highest port": {port: "65535", want: 65535},
		"zero":         {port: "0", wantErr: true},
		"too high":     {port: "65536", wantErr: true},
		"not a number": {port: "http", wantErr: true},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := LoadServer(func(name string) string {
				if name == "PORT" {
					return test.port
				}
				return ""
			})
			if (err != nil) != test.wantErr {
				t.Fatalf("LoadServer() error = %v, wantErr %v", err, test.wantErr)
			}
			if got.Port != test.want {
				t.Errorf("Port = %d, want %d", got.Port, test.want)
			}
		})
	}
}

func TestLoadServerReadsTheDatabaseURL(t *testing.T) {
	const want = "postgres://db.internal/mikoshi"
	got, err := LoadServer(func(name string) string {
		if name == "DATABASE_URL" {
			return want
		}
		return ""
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.DatabaseURL != want {
		t.Errorf("DatabaseURL = %q, want %q", got.DatabaseURL, want)
	}
}

func TestLoadAgent(t *testing.T) {
	const secret = "s3cret"
	tests := map[string]struct {
		url, token string
		want       string // The server. Empty when the configuration is refused.
	}{
		"https":                    {"https://mikoshi.example.com", secret, "https://mikoshi.example.com"},
		"https with a path":        {"https://example.com/mikoshi/", secret, "https://example.com/mikoshi/"},
		"http on this machine":     {"http://127.0.0.1:3000", secret, "http://127.0.0.1:3000"},
		"http on this machine, v6": {"http://[::1]:3000", secret, "http://[::1]:3000"},

		"http elsewhere":          {"http://mikoshi.example.com", secret, ""},
		"http on the network":     {"http://192.168.1.20:8080", secret, ""},
		"http on every interface": {"http://0.0.0.0:8080", secret, ""},
		"name like localhost":     {"http://localhost.example.com", secret, ""},
		"localhost as a user":     {"http://localhost@example.com", secret, ""},
		"address like loopback":   {"http://127.0.0.1.example.com", secret, ""},
		"other scheme":            {"ws://localhost:8080", secret, ""},
		"no scheme":               {"mikoshi.example.com", secret, ""},
		"no host":                 {"https:///path", secret, ""},
		"not an address":          {"https://user:s3cret@%zz", secret, ""},
		"password":                {"https://user:s3cret@example.com", secret, ""},
		"token in the query":      {"https://example.com?token=s3cret", secret, ""},
		"fragment":                {"https://example.com#s3cret", secret, ""},
		"port 0":                  {"https://example.com:0", secret, ""},
		"port too high":           {"https://example.com:65536", secret, ""},
		"missing":                 {"", secret, ""},

		"no token":              {"https://example.com", "", ""},
		"token with a new line": {"https://example.com", secret + "\n", ""},
		"token with a space":    {"https://example.com", "Bearer " + secret, ""},
		"token with an accent":  {"https://example.com", secret + "é", ""},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := LoadAgent(func(name string) string {
				return map[string]string{"MIKOSHI_SERVER_URL": test.url, "MIKOSHI_TOKEN": test.token}[name]
			})
			if got.ServerURL != test.want || (err == nil) != (test.want != "") {
				t.Errorf("LoadAgent() = %q, %v, want %q", got.ServerURL, err, test.want)
			}
			if err != nil && strings.Contains(err.Error(), secret) {
				t.Errorf("the secret is in the error: %v", err)
			}
		})
	}
}

func TestLoadAgentReadsTheTimeToAnswer(t *testing.T) {
	for value, want := range map[string]time.Duration{
		"": 5 * time.Minute, "1s": time.Second, "1m30s": 90 * time.Second,
		"999ms": 0, "0": 0, "-1m": 0, "5": 0, "5 minutes": 0,
	} {
		t.Run(value, func(t *testing.T) {
			got, err := LoadAgent(func(name string) string {
				return map[string]string{
					"MIKOSHI_SERVER_URL": "https://example.com", "MIKOSHI_TOKEN": "s3cret", "MIKOSHI_ANSWER_TIMEOUT": value,
				}[name]
			})
			if got.AnswerTimeout != want || (err == nil) != (want != 0) {
				t.Errorf("LoadAgent() = %v, %v, want %v", got.AnswerTimeout, err, want)
			}
		})
	}
}

func TestLoadServerReadsTheExpiryOfQuestions(t *testing.T) {
	for value, want := range map[string]time.Duration{
		"": 72 * time.Hour, "1m": time.Minute, "36h30m": 36*time.Hour + 30*time.Minute,
		"59s": 0, "0": 0, "-1h": 0, "3 days": 0, "72": 0,
	} {
		t.Run(value, func(t *testing.T) {
			got, err := LoadServer(func(name string) string {
				return map[string]string{"MIKOSHI_QUESTION_EXPIRY": value}[name]
			})
			if got.QuestionExpiry != want || (err == nil) != (want != 0) {
				t.Errorf("LoadServer() = %v, %v, want %v", got.QuestionExpiry, err, want)
			}
		})
	}
}

func TestAPublicServerMustSendItsCodes(t *testing.T) {
	const key, from, public = "re_s3cret", "Mikoshi <login@example.com>", "https://mikoshi.example.com"
	tests := map[string]struct {
		public, key, from string
		wantLocal         bool
		wantErr           string
	}{
		"nothing":                   {wantLocal: true},
		"this machine":              {public: "http://localhost:5173", wantLocal: true},
		"this machine, with emails": {public: "http://127.0.0.1:8080", key: key, from: from, wantLocal: true},
		"public":                    {public: public, key: key, from: from},
		"public with a slash":       {public: public + "/", key: key, from: "login@example.com"},

		"public without emails":        {public: public, wantErr: "RESEND_API_KEY"},
		"public without a key":         {public: public, from: from, wantErr: "RESEND_API_KEY"},
		"public without a sender":      {public: public, key: key, wantErr: "MIKOSHI_EMAIL_FROM"},
		"key without a sender":         {key: key, wantErr: "MIKOSHI_EMAIL_FROM"},
		"sender without a key":         {from: from, wantErr: "RESEND_API_KEY"},
		"sender that is not one":       {key: key, from: "Mikoshi", wantErr: "MIKOSHI_EMAIL_FROM"},
		"key with a new line":          {key: key + "\n", from: from, wantErr: "RESEND_API_KEY"},
		"public without encryption":    {public: "http://mikoshi.example.com", key: key, from: from, wantErr: "HTTPS"},
		"name like localhost":          {public: "http://localhost.example.com", key: key, from: from, wantErr: "HTTPS"},
		"every interface":              {public: "http://0.0.0.0:8080", wantErr: "HTTPS"},
		"public with a path":           {public: public + "/mikoshi", key: key, from: from, wantErr: "path"},
		"public address without https": {public: "mikoshi.example.com", key: key, from: from, wantErr: "MIKOSHI_PUBLIC_URL"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := LoadServer(func(name string) string {
				return map[string]string{
					"PORT": "3000", "MIKOSHI_PUBLIC_URL": test.public, "RESEND_API_KEY": test.key, "MIKOSHI_EMAIL_FROM": test.from,
				}[name]
			})
			if test.wantErr == "" {
				if err != nil || got.IsLocal != test.wantLocal {
					t.Errorf("LoadServer() = %+v, %v, want local %v", got, err, test.wantLocal)
				}
				if test.public == "" && got.PublicURL.String() != "http://localhost:3000" {
					t.Errorf("PublicURL = %v, want the port of the server", got.PublicURL.String())
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.wantErr) || strings.Contains(err.Error(), "s3cret") {
				t.Errorf("error = %v, want %q and no secret", err, test.wantErr)
			}
		})
	}
}
