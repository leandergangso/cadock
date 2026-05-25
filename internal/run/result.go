package run

import (
	"errors"
	"fmt"
	"os/exec"
	"syscall"
)

type Result struct {
	Target   string // NOTE: can probably be removed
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

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		if status, ok := exitErr.Sys().(syscall.WaitStatus); ok {
			return status.ExitStatus()
		}
	}
	return 1
}
