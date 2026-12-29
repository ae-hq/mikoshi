// Package databasetest gives a Postgres database to a test.
package databasetest

import (
	"context"
	"net/url"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/madaagain/mikoshi/internal/config"
)

// New creates an empty database for one test, next to the development one, and
// returns its address.
func New(t *testing.T) string {
	t.Helper()
	if testing.Short() {
		t.Skip("needs Postgres")
	}
	cfg, err := config.LoadServer(func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	admin, err := pgx.Connect(t.Context(), cfg.DatabaseURL)
	if err != nil {
		t.Fatalf("start Postgres with \"make db\", or skip these tests with \"go test -short\": %v", err)
	}
	name := pgx.Identifier{"test_" + uuid.New().String()}
	if _, err := admin.Exec(t.Context(), "create database "+name.Sanitize()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		// The context of the test is already canceled here.
		ctx := context.WithoutCancel(t.Context())
		if _, err := admin.Exec(ctx, "drop database "+name.Sanitize()+" with (force)"); err != nil {
			t.Error(err)
		}
		if err := admin.Close(ctx); err != nil {
			t.Error(err)
		}
	})
	address, err := url.Parse(cfg.DatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	address.Path = "/" + name[0]
	return address.String()
}
