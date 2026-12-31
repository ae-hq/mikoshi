// Command mikoshi is the Mikoshi server and local program in one binary.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"os/user"
	"syscall"

	"github.com/madaagain/mikoshi/internal/cli"
)

func main() {
	os.Exit(run())
}

// home does not trust the HOME variable, which a repository can set for an agent.
func home() (string, error) {
	current, err := user.Current()
	if err != nil {
		return "", err
	}
	return current.HomeDir, nil
}

func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	err := cli.Run(ctx, os.Args[1:], cli.Env{Stdout: os.Stdout, Getenv: os.Getenv, Home: home})
	if err == nil {
		return 0
	}
	fmt.Fprintln(os.Stderr, "mikoshi:", err)
	if errors.Is(err, cli.ErrUsage) {
		return 2
	}
	return 1
}
