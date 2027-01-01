package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"github.com/madaagain/mikoshi/internal/agent"
	"github.com/madaagain/mikoshi/internal/protocol"
)

// defaultWait ends before the two minutes that Claude Code gives to a command.
const defaultWait = 90 * time.Second

func ask(ctx context.Context, env Env, args []string) error {
	return send(ctx, env, "ask", args, func(teammate string, request *agent.Request) error {
		request.Teammate, request.Thread = teammate, uuid.New()
		if strings.TrimSpace(teammate) == "" {
			return fmt.Errorf("%w: the name of the teammate is empty", ErrUsage)
		}
		return nil
	})
}

func reply(ctx context.Context, env Env, args []string) error {
	return send(ctx, env, "reply", args, func(text string, request *agent.Request) error {
		var err error
		request.Thread, err = parseThread(text)
		return err
	})
}

// send sends the question that is in the standard input to what the only argument names.
func send(ctx context.Context, env Env, name string, args []string, address func(string, *agent.Request) error) error {
	var asJSON bool
	wait := defaultWait
	others, err := parse(name, args, func(flags *flag.FlagSet) {
		flags.BoolVar(&asJSON, "json", false, "")
		flags.DurationVar(&wait, "wait", defaultWait, "")
	})
	if err != nil {
		return err
	}
	if len(others) != 1 {
		return fmt.Errorf("%w: %s takes one name or ID, and reads the question from its standard input", ErrUsage, name)
	}
	if wait < 0 {
		return fmt.Errorf("%w: --wait must not be negative", ErrUsage)
	}
	request := agent.Request{Wait: wait.Milliseconds()}
	if err := address(others[0], &request); err != nil {
		return err
	}
	if request.Text, err = readQuestion(ctx, env.Stdin); err != nil {
		return err
	}
	client, err := newClient(env)
	if err != nil {
		return err
	}
	got, err := client.Ask(ctx, request)
	if err != nil {
		return err
	}
	if asJSON {
		err = printJSON(env.Stdout, got)
	} else {
		err = printReply(env.Stdout, got)
	}
	if err == nil && (got.State == protocol.StateFailed || got.State == protocol.StateRejected) {
		return agent.Failure{Kind: agent.NoAnswer, Message: fmt.Sprintf("the question is %s", got.State)}
	}
	return err
}

func readQuestion(ctx context.Context, input io.Reader) (string, error) {
	var data []byte
	var err error
	read := make(chan struct{})
	go func() {
		defer close(read)
		data, err = io.ReadAll(io.LimitReader(input, protocol.MaxSize+1))
	}()
	select {
	case <-read:
	case <-ctx.Done(): // Nothing can stop the read, which ends with the command.
		return "", errors.New("interrupted, so the question was not sent")
	}
	if err != nil {
		return "", fmt.Errorf("read the question: %w", err)
	}
	if len(data) > protocol.MaxSize {
		return "", agent.Failure{Kind: agent.Refused, Message: "the question is too long. Ask about less at once"}
	}
	if !utf8.Valid(data) {
		return "", fmt.Errorf("%w: the question is not a text in UTF-8", ErrUsage)
	}
	if strings.TrimSpace(string(data)) == "" {
		return "", fmt.Errorf("%w: the question is empty. Write it in the standard input", ErrUsage)
	}
	return string(data), nil
}

func printReply(w io.Writer, got agent.Reply) error {
	var b strings.Builder
	switch {
	case len(got.Parts) > 0:
		fmt.Fprintf(&b, "%q, thread %s: %s\n%s\n", got.Teammate, got.Thread, got.State, strings.TrimSuffix(notInstructions, "\n"))
		for _, part := range got.Parts {
			b.WriteString(indent(part.Text))
		}
	case !got.Online:
		fmt.Fprintf(&b, "%q is offline. The question is pending until their machine is back.\nRead the answer later: mikoshi read %s\n", got.Teammate, got.Thread)
	default:
		fmt.Fprintf(&b, "%q has not answered yet. The question is still pending.\nRead the answer later: mikoshi read %s\n", got.Teammate, got.Thread)
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func closeThread(ctx context.Context, env Env, args []string) error {
	others, err := parse("close", args, func(*flag.FlagSet) {})
	if err != nil {
		return err
	}
	if len(others) != 1 {
		return fmt.Errorf("%w: close takes the ID of one thread", ErrUsage)
	}
	id, err := parseThread(others[0])
	if err != nil {
		return err
	}
	client, err := newClient(env)
	if err != nil {
		return err
	}
	thread, err := client.Close(ctx, id)
	if err != nil {
		return err
	}
	if !thread.Closed {
		return errors.New("the server did not close the thread")
	}
	_, err = fmt.Fprintf(env.Stdout, "The thread with %q is closed. It takes no new question.\n", thread.Teammate)
	return err
}
