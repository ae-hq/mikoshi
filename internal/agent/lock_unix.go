//go:build darwin || linux

package agent

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
)

// lock takes a file that only one program can have. The system frees it when the program
// ends, even after a crash.
func lock(path string) (unlock func(), err error) {
	unlock = func() {}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return unlock, err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600) //nolint:gosec // The name of the file is a hash.
	if err != nil {
		return unlock, err
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = file.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return unlock, ErrAlreadyRunning
		}
		return unlock, err
	}
	return func() { _ = file.Close() }, nil
}
