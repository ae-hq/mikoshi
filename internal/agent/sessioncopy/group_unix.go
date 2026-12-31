//go:build unix

package sessioncopy

import (
	"os"
	"os/exec"
	"syscall"
)

// startGroup puts a command and the processes that it will start in their own group.
func startGroup(command *exec.Cmd) { command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

// killGroup ends every process of the group. It fails when none is left, which is the
// goal.
func killGroup(leader *os.Process) { _ = syscall.Kill(-leader.Pid, syscall.SIGKILL) }
