package run

import "fmt"

// Result is the captured result of a local or SSH command.
type Result struct {
	Name     string
	Target   string
	Stdout   string
	Stderr   string
	ExitCode int
}

// OK reports whether the command exited successfully.
func (r Result) OK() bool {
	return r.ExitCode == 0
}

// ExitError wraps a failed command result.
type ExitError struct {
	Result Result
	Err    error
}

// Error returns a human-readable command failure message.
func (e *ExitError) Error() string {
	name := e.Result.Name
	if name == "" {
		name = "command"
	}

	if e.Result.Target != "" {
		return fmt.Sprintf("%s failed on %s with exit code %d", name, e.Result.Target, e.Result.ExitCode)
	}

	return fmt.Sprintf("%s failed with exit code %d", name, e.Result.ExitCode)
}

// Unwrap returns the underlying exec error.
func (e *ExitError) Unwrap() error {
	return e.Err
}
