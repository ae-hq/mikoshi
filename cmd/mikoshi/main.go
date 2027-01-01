// Command mikoshi is the Mikoshi server and local program in one binary.
package main

import (
	"context"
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
	signals := []os.Signal{os.Interrupt, syscall.SIGTERM}
	// The copies of the sessions must end with the terminal, unless nohup protects them.
	if !signal.Ignored(syscall.SIGHUP) {
		signals = append(signals, syscall.SIGHUP)
	}
	ctx, stop := signal.NotifyContext(context.Background(), signals...)
	defer stop()

	err := cli.Run(ctx, os.Args[1:], cli.Env{Stdin: os.Stdin, Stdout: os.Stdout, Getenv: os.Getenv, Home: home})
	if err != nil {
		fmt.Fprintln(os.Stderr, "mikoshi:", err)
	}
	return cli.ExitCodeOf(err)
}
