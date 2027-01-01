package cli

import (
	"testing"

	"github.com/madaagain/mikoshi/internal/config"
	"github.com/madaagain/mikoshi/internal/server/email"
)

func TestOnlyALocalServerWritesItsCodesInTheLogs(t *testing.T) {
	const public = "https://mikoshi.example.com"
	for name, test := range map[string]struct {
		public, key, from string
		address           string
		emails            email.Sender
	}{
		"local":             {address: "127.0.0.1:8080", emails: email.Log{}},
		"local with emails": {key: "key", from: "a@example.com", address: "127.0.0.1:8080", emails: email.Resend{Key: "key", From: "a@example.com"}},
		"public":            {public: public, key: "key", from: "a@example.com", address: ":8080", emails: email.Resend{Key: "key", From: "a@example.com"}},
	} {
		t.Run(name, func(t *testing.T) {
			cfg, err := config.LoadServer(func(name string) string {
				return map[string]string{"MIKOSHI_PUBLIC_URL": test.public, "RESEND_API_KEY": test.key, "MIKOSHI_EMAIL_FROM": test.from}[name]
			})
			if err != nil {
				t.Fatal(err)
			}
			if address, emails := reach(cfg); address != test.address || emails != test.emails {
				t.Errorf("reach() = %q, %#v, want %q, %#v", address, emails, test.address, test.emails)
			}
		})
	}
}
