package run

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// Host describes a remote SSH destination. Host may be a ~/.ssh/config alias.
type Host struct {
	Name string
	Host string
	User string
	Port int
}

// Target returns the SSH target string.
func (host Host) Target() string {
	target := host.Host
	if target == "" {
		target = host.Name
	}

	if host.User != "" && !strings.Contains(target, "@") {
		target = host.User + "@" + target
	}

	return target
}

// String returns a readable SSH destination.
func (host Host) String() string {
	target := host.Target()

	if host.Port > 0 && host.Port != 22 {
		return fmt.Sprintf("%s:%d", target, host.Port)
	}

	return target
}

// SSH runs scripts on a remote host using the native ssh binary.
type SSH struct {
	Host   Host
	SSHBin string
}

// Run executes a script through OpenSSH, preserving ~/.ssh/config, agent, ProxyJump, and hardware key support.
func (runner SSH) Run(ctx context.Context, script string, opts ...Option) (Result, error) {
	command := newCommand(script, opts...)
	remoteScript := BuildScript(command)

	if command.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, command.Timeout)
		defer cancel()
	}

	sshBin := runner.SSHBin
	if sshBin == "" {
		sshBin = "ssh"
	}

	args := runner.args(remoteScript)
	cmd := exec.CommandContext(ctx, sshBin, args...)

	if len(command.Stdin) > 0 {
		cmd.Stdin = bytes.NewReader(command.Stdin)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cmd.Stdout = combinedWriter(&stdout, command.Stdout)
	cmd.Stderr = combinedWriter(&stderr, command.Stderr)

	err := cmd.Run()

	result := Result{
		Target: runner.Host.String(),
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

func (runner SSH) args(script string) []string {
	args := []string{
		"-o", "BatchMode=yes",
	}

	if runner.Host.Port > 0 && runner.Host.Port != 22 {
		args = append(args, "-p", strconv.Itoa(runner.Host.Port))
	}

	args = append(args, runner.Host.Target())
	args = append(args, "bash", "-lc", ShellQuote(script))

	return args
}
