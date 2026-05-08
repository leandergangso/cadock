package run

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"syscall"
)

// Local runs scripts on the local machine using a shell.
type Local struct {
	Shell string
}

// Run executes a local shell script.
func (runner Local) Run(ctx context.Context, script string, opts ...Option) (Result, error) {
	command := newCommand(script, opts...)
	command.Script = BuildScript(command)

	if command.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, command.Timeout)
		defer cancel()
	}

	shell := runner.Shell
	if shell == "" {
		shell = "bash"
	}

	cmd := exec.CommandContext(ctx, shell, "-lc", command.Script)

	if len(command.Stdin) > 0 {
		cmd.Stdin = bytes.NewReader(command.Stdin)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cmd.Stdout = combinedWriter(&stdout, command.Stdout)
	cmd.Stderr = combinedWriter(&stderr, command.Stderr)

	err := cmd.Run()

	result := Result{
		Target: "local",
		Name:   command.Name,
		Stdout: stdout.String(),
		Stderr: stderr.String(),
	}

	if err == nil {
		result.ExitCode = 0
		return result, nil
	}

	result.ExitCode = exitCode(err)

	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return result, fmt.Errorf("%s timed out", commandName(command))
	}

	return result, &Error{Result: result, Err: err}
}

func combinedWriter(buffer *bytes.Buffer, stream io.Writer) io.Writer {
	if stream == nil {
		return buffer
	}

	return io.MultiWriter(buffer, stream)
}

func exitCode(err error) int {
	var exitErr *exec.ExitError
	ok := errors.As(err, &exitErr)
	if !ok {
		return 1
	}

	status, ok := exitErr.Sys().(syscall.WaitStatus)
	if !ok {
		return 1
	}

	return status.ExitStatus()
}

func commandName(command Command) string {
	if command.Name == "" {
		return "command"
	}

	return command.Name
}
