package remote

import "fmt"

// Result contains process output and exit status.
type Result struct {
	Host     string
	Name     string
	Stdout   string
	Stderr   string
	ExitCode int
}

// OK reports whether the command exited successfully.
func (r Result) OK() bool {
	return r.ExitCode == 0
}

// ExitError wraps a non-zero command exit.
type ExitError struct {
	Result Result
	Err    error
}

// Error returns a human-readable error.
func (e *ExitError) Error() string {
	if e.Result.Name != "" {
		return fmt.Sprintf("%s failed on %s with exit code %d", e.Result.Name, e.Result.Host, e.Result.ExitCode)
	}

	return fmt.Sprintf("remote command failed on %s with exit code %d", e.Result.Host, e.Result.ExitCode)
}

// Unwrap returns the original process error.
func (e *ExitError) Unwrap() error {
	return e.Err
}
