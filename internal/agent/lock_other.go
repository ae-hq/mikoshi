//go:build !darwin && !linux

package agent

import (
	"os"
	"path/filepath"
)

// The standard library cannot lock a file on these systems, so two programs that run at
// the same time can both answer a question.
func lock(path string) (unlock func(), err error) {
	return func() {}, os.MkdirAll(filepath.Dir(path), 0o700)
}
