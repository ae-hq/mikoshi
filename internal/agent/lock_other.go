//go:build !darwin && !linux

package agent

// The standard library cannot lock a file on these systems, so two programs that run at
// the same time can both answer a question.
func lock(string) (unlock func(), err error) { return func() {}, nil }
