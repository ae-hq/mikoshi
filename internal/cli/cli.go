// Package cli implements the mikoshi command line.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/madaagain/mikoshi/internal/agent"
	"github.com/madaagain/mikoshi/internal/config"
	"github.com/madaagain/mikoshi/internal/server"
	"github.com/madaagain/mikoshi/internal/server/database"
	"github.com/madaagain/mikoshi/internal/server/database/store"
	"github.com/madaagain/mikoshi/internal/version"
)

// ErrUsage reports a command line that could not be understood.
var ErrUsage = errors.New("invalid usage")

// Env is what a command can use from the outside world.
type Env struct {
	Stdout io.Writer
	Getenv func(string) string
}

// Command is one subcommand. The CLI reference in the docs and the help text
// are both generated from Commands.
type Command struct {
	Name        string
	Summary     string
	Description string
	run         func(ctx context.Context, env Env) error
}

// Commands lists every subcommand.
func Commands() []Command {
	return []Command{
		{
			Name:        "serve",
			Summary:     "Run the server.",
			Description: "Starts the HTTP server and stops cleanly on Ctrl+C or SIGTERM. It is configured with environment variables.",
			run:         serve,
		},
		{
			Name:        "migrate",
			Summary:     "Update the database.",
			Description: "Creates or updates the tables in the Postgres database at `DATABASE_URL`, then stops. It is safe to run again.",
			run:         migrate,
		},
		{
			Name:    "connect",
			Summary: "Connect this machine to the server.",
			Description: "Keeps this machine connected to the server at `MIKOSHI_SERVER_URL` with its `MIKOSHI_TOKEN`, " +
				"and stops cleanly on Ctrl+C or SIGTERM. It does not answer questions yet.\n\n" +
				"When the connection is lost, it connects again by itself, after a delay that grows from one second to one minute. " +
				"It stops when the server refuses the token, or uses another version of the protocol.",
			run: connect,
		},
		{
			Name:        "version",
			Summary:     "Print the version and commit.",
			Description: "Prints the version and the commit this binary was built from.",
			run:         printVersion,
		},
	}
}

// Run executes the subcommand named by args.
func Run(ctx context.Context, args []string, env Env) error {
	if len(args) == 0 {
		return printHelp(env.Stdout)
	}
	name := args[0]
	if name == "help" || name == "--help" || name == "-h" {
		return printHelp(env.Stdout)
	}
	for _, command := range Commands() {
		if command.Name != name {
			continue
		}
		if len(args) > 1 {
			return fmt.Errorf("%w: %s takes no arguments", ErrUsage, name)
		}
		return command.run(ctx, env)
	}
	return fmt.Errorf("%w: unknown command %q, run \"mikoshi help\"", ErrUsage, name)
}

func printHelp(w io.Writer) error {
	if _, err := fmt.Fprint(w, "Usage: mikoshi <command>\n\nCommands:\n"); err != nil {
		return err
	}
	for _, command := range Commands() {
		if _, err := fmt.Fprintf(w, "  %-10s %s\n", command.Name, command.Summary); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "  %-10s %s\n", "help", "Show this help.")
	return err
}

func printVersion(_ context.Context, env Env) error {
	_, err := fmt.Fprintln(env.Stdout, version.Get())
	return err
}

func serve(ctx context.Context, env Env) error {
	cfg, err := config.LoadServer(env.Getenv)
	if err != nil {
		return err
	}
	// The pool connects when it is first used, so the server starts without the
	// database and recovers when it comes back.
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(ctx, "tcp", ":"+strconv.Itoa(int(cfg.Port)))
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(env.Stdout, "Listening on http://localhost:%d\n", cfg.Port); err != nil {
		return err
	}
	return server.Serve(ctx, listener, store.New(pool))
}

func connect(ctx context.Context, env Env) error {
	cfg, err := config.LoadAgent(env.Getenv)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(env.Stdout, "Connecting to %s\n", cfg.ServerURL); err != nil {
		return err
	}
	err = agent.Program{ServerURL: cfg.ServerURL, Token: cfg.Token}.Run(ctx)
	if errors.Is(err, agent.ErrTokenRefused) {
		return fmt.Errorf("%w. Set MIKOSHI_TOKEN to a valid token, then run \"mikoshi connect\" again", err)
	}
	return err
}

func migrate(ctx context.Context, env Env) error {
	cfg, err := config.LoadServer(env.Getenv)
	if err != nil {
		return err
	}
	applied, err := database.Migrate(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	for _, name := range applied {
		if _, err := fmt.Fprintln(env.Stdout, "Applied", name); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintln(env.Stdout, "The database is up to date.")
	return err
}
