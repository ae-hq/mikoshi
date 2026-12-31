//go:build !unix

package sessioncopy

import (
	"os"
	"os/exec"
)

// These systems have no group of processes, so only the command itself is ended.
func startGroup(*exec.Cmd) {}

func killGroup(leader *os.Process) { _ = leader.Kill() }
