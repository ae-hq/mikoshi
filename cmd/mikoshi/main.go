// Command mikoshi is the Mikoshi server and local program in one binary.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/madaagain/mikoshi/internal/cli"
)

func main() {
	os.Exit(run())
}

func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	err := cli.Run(ctx, os.Args[1:], cli.Env{Stdout: os.Stdout, Getenv: os.Getenv})
	if err == nil {
		return 0
	}
	fmt.Fprintln(os.Stderr, "mikoshi:", err)
	if errors.Is(err, cli.ErrUsage) {
		return 2
	}
	return 1
}
