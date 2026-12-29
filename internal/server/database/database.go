// Package database holds the schema of the server and applies its migrations.
//
// The migrations and the queries are written in SQL. "make generate" checks them
// against each other and turns the queries into the store package.
package database

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"

	_ "github.com/jackc/pgx/v5/stdlib" // Registers the driver that goose uses.
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Migrate applies the migrations that the database at url does not have yet, and
// returns their names. Two servers can call it at the same time.
func Migrate(ctx context.Context, url string) (applied []string, err error) {
	provider, err := newProvider(url)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, provider.Close()) }()

	results, err := provider.Up(ctx)
	if err != nil {
		return nil, fmt.Errorf("apply the migrations: %w", err)
	}
	for _, result := range results {
		applied = append(applied, result.Source.Path)
	}
	return applied, nil
}

// newProvider opens the database at url. Closing the provider closes it.
func newProvider(url string) (*goose.Provider, error) {
	files, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return nil, err
	}
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("pgx", url)
	if err != nil {
		return nil, err
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, db, files, goose.WithSessionLocker(locker))
	if err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return provider, nil
}
