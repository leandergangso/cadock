package run

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strconv"
)

// Host describes an SSH target.
type Host struct {
	Name string
	Host string
	User string
	Port int
}

// Target returns the SSH target string.
func (h Host) Target() string {
	target := h.Host
	if target == "" {
		target = h.Name
	}

	if h.User != "" && !containsAt(target) {
		target = h.User + "@" + target
	}

	return target
}

// SSH executes scripts on a host through the native ssh binary.
type SSH struct {
	Host   Host
	SSHBin string
}

// Run executes a script on the SSH host.
func (r SSH) Run(ctx context.Context, script string, opts ...Option) (Result, error) {
	commandContext := NewContext(opts...)

	if commandContext.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, commandContext.Timeout)
		defer cancel()
	}

	sshBin := r.SSHBin
	if sshBin == "" {
		sshBin = "ssh"
	}

	prepared := prepareScript(commandContext, script)
	args := r.args(prepared)
	cmd := exec.CommandContext(ctx, sshBin, args...)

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
		Target:   r.Host.Target(),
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

func (r SSH) args(script string) []string {
	args := []string{"-o", "BatchMode=yes"}

	if r.Host.Port > 0 && r.Host.Port != 22 {
		args = append(args, "-p", strconv.Itoa(r.Host.Port))
	}

	args = append(args, r.Host.Target(), "bash", "-lc", ShellQuote(script))

	return args
}

func containsAt(value string) bool {
	for _, item := range value {
		if item == '@' {
			return true
		}
	}

	return false
}
