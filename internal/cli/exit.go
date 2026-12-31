package cli

import (
	"errors"

	"github.com/madaagain/mikoshi/internal/agent"
)

// ExitCode is what the binary returns to say what went wrong.
type ExitCode struct {
	Code        int
	Description string
	kind        agent.Kind
}

const (
	otherError = 1
	usageError = 2
)

// ExitCodes lists every code of the commands, except 0 for a success.
func ExitCodes() []ExitCode {
	return []ExitCode{
		{otherError, "Something else went wrong.", agent.Unexpected},
		{usageError, "The command does not exist, or its arguments are wrong.", ""},
		{3, "`mikoshi connect` does not run on this machine.", agent.NotRunning},
		{4, "The folder or the session has no team.", agent.NoTeam},
		{5, "The server cannot be reached, or refuses the token.", agent.Unreachable},
		{6, "What the command names does not exist, or this person cannot see it.", agent.NotFound},
		{7, "The thread is closed.", agent.Closed},
		{8, "The agent of the teammate refused or failed to answer. The output says why.", agent.NoAnswer},
		{9, "The question was not sent. The message says why.", agent.Refused},
	}
}

// ExitCodeOf returns the code of an error, or 0 without one.
func ExitCodeOf(err error) int {
	if err == nil {
		return 0
	}
	if errors.Is(err, ErrUsage) {
		return usageError
	}
	if failure, ok := errors.AsType[agent.Failure](err); ok {
		for _, code := range ExitCodes() {
			if code.kind == failure.Kind {
				return code.Code
			}
		}
	}
	return otherError
}
