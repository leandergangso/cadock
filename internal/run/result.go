package run

import "fmt"

type Result struct {
	Target   string
	Label    string
	Stdout   string
	Stderr   string
	ExitCode int
}

func (r Result) OK() bool {
	return r.ExitCode == 0
}

type ExitError struct {
	Result Result
	Err    error
}

func (e *ExitError) Error() string {
	if e.Result.ExitCode == 255 {
		return e.Err.Error()
	}
	if e.Result.Target != "" {
		return fmt.Sprintf("command %q failed on %s with exit code %d", e.Result.Label, e.Result.Target, e.Result.ExitCode)
	}
	return fmt.Sprintf("command %q failed with exit code %d", e.Result.Label, e.Result.ExitCode)
}

func (e *ExitError) Unwrap() error {
	return e.Err
}
