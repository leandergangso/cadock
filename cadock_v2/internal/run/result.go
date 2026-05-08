package run

import "fmt"

// Result contains the output and exit status from a local or SSH command.
type Result struct {
	Target   string
	Name     string
	Stdout   string
	Stderr   string
	ExitCode int
}

// OK reports whether the command exited successfully.
func (r Result) OK() bool {
	return r.ExitCode == 0
}

// Error describes a failed command while preserving its Result.
type Error struct {
	Result Result
	Err    error
}

func (e *Error) Error() string {
	name := e.Result.Name
	if name == "" {
		name = "command"
	}

	if e.Result.Target == "" {
		return fmt.Sprintf("%s failed with exit code %d", name, e.Result.ExitCode)
	}

	return fmt.Sprintf("%s failed on %s with exit code %d", name, e.Result.Target, e.Result.ExitCode)
}

func (e *Error) Unwrap() error {
	return e.Err
}
