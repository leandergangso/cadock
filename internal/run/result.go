package run

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
)

type Result struct {
	Label     string
	StdoutRaw string
	StderrRaw string
	ExitCode  int
}

func (r Result) StdoutText() string {
	return strings.TrimSpace(r.StdoutRaw)
}

func (r Result) StderrText() string {
	return strings.TrimSpace(r.StderrRaw)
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

	message := fmt.Sprintf("command %q failed with exit code %d", e.Result.Label, e.Result.ExitCode)
	if stderr := e.Result.StderrText(); stderr != "" {
		message += ": " + stderr
	}
	if stdout := e.Result.StdoutText(); stdout != "" {
		message += ": " + stdout
	}
	//if e.Err != nil {
	//	message += ": " + e.Err.Error()
	//}
	return message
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
