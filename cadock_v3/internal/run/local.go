package run

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
)

// Local executes scripts on the local machine.
type Local struct {
	Shell string
}

// Run executes a script locally with bash by default.
func (r Local) Run(ctx context.Context, script string, opts ...Option) (Result, error) {
	commandContext := NewContext(opts...)

	if commandContext.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, commandContext.Timeout)
		defer cancel()
	}

	shell := r.Shell
	if shell == "" {
		shell = "bash"
	}

	prepared := prepareScript(commandContext, script)
	cmd := exec.CommandContext(ctx, shell, "-lc", prepared)
	cmd.Dir = commandContext.Dir

	if len(commandContext.Stdin) > 0 {
		cmd.Stdin = bytes.NewReader(commandContext.Stdin)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return Result{}, err
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return Result{}, err
	}

	err = cmd.Start()
	if err != nil {
		return Result{}, err
	}

	stdoutCh := make(chan streamResult, 1)
	stderrCh := make(chan streamResult, 1)

	go func() {
		text, streamErr := streamReader(stdout, commandContext.Output, commandContext.Stdout)
		stdoutCh <- streamResult{text: text, err: streamErr}
	}()

	go func() {
		text, streamErr := streamReader(stderr, commandContext.ErrorOutput, commandContext.Stderr)
		stderrCh <- streamResult{text: text, err: streamErr}
	}()

	waitErr := cmd.Wait()
	stdoutResult := <-stdoutCh
	stderrResult := <-stderrCh

	result := Result{
		Name:     commandContext.Name,
		Target:   "local",
		Stdout:   stdoutResult.text,
		Stderr:   stderrResult.text,
		ExitCode: exitCode(waitErr),
	}

	err = errors.Join(stdoutResult.err, stderrResult.err)
	if err != nil {
		return result, err
	}

	if waitErr != nil {
		return result, &ExitError{Result: result, Err: waitErr}
	}

	return result, nil
}

type streamResult struct {
	text string
	err  error
}

func prepareScript(ctx Context, script string) string {
	var builder strings.Builder
	builder.WriteString("set -euo pipefail\n")

	for key, value := range ctx.Env {
		builder.WriteString("export ")
		builder.WriteString(ShellIdentifier(key))
		builder.WriteString("=")
		builder.WriteString(ShellQuote(value))
		builder.WriteString("\n")
	}

	builder.WriteString(script)
	builder.WriteString("\n")

	return builder.String()
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}

	var exitErr *exec.ExitError
	ok := errors.As(err, &exitErr)
	if ok {
		status, statusOK := exitErr.Sys().(syscall.WaitStatus)
		if statusOK {
			return status.ExitStatus()
		}
	}

	return 1
}

// CommandLabel returns a redacted debug label for a script.
func CommandLabel(ctx Context, script string) string {
	if ctx.Sensitive {
		return "<redacted>"
	}

	if ctx.Name != "" {
		return fmt.Sprintf("%s: %s", ctx.Name, script)
	}

	return script
}
