package remote

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
)

// Runner executes scripts either locally or over SSH.
type Runner interface {
	Run(ctx context.Context, script string, opts ...Option) (Result, error)
}

// SSHRunner runs scripts on a host using the native ssh binary.
type SSHRunner struct {
	Host   Host
	SSHBin string
}

// NewSSHRunner creates a runner for an SSH host.
func NewSSHRunner(host Host) *SSHRunner {
	return &SSHRunner{
		Host:   host,
		SSHBin: "ssh",
	}
}

// LocalRunner runs scripts on the local machine.
type LocalRunner struct{}

// NewLocalRunner creates a local shell runner.
func NewLocalRunner() *LocalRunner {
	return &LocalRunner{}
}

// Run executes a script through SSH.
func (r *SSHRunner) Run(ctx context.Context, script string, opts ...Option) (Result, error) {
	command := newCommand(script, opts...)
	ctx, cancel := contextWithOptionalTimeout(ctx, command)
	defer cancel()

	remoteScript := buildScript(command)
	args := r.sshArgs(remoteScript)
	cmd := exec.CommandContext(ctx, r.sshBin(), args...)

	return runCommand(ctx, cmd, r.Host.String(), command)
}

// Run executes a script locally with bash.
func (r *LocalRunner) Run(ctx context.Context, script string, opts ...Option) (Result, error) {
	command := newCommand(script, opts...)
	ctx, cancel := contextWithOptionalTimeout(ctx, command)
	defer cancel()

	localScript := buildScript(command)
	cmd := exec.CommandContext(ctx, "bash", "-lc", localScript)

	return runCommand(ctx, cmd, "local", command)
}

func (r *SSHRunner) sshBin() string {
	if r.SSHBin == "" {
		return "ssh"
	}

	return r.SSHBin
}

func (r *SSHRunner) sshArgs(script string) []string {
	args := []string{
		"-o", "BatchMode=yes",
	}

	if r.Host.Port > 0 && r.Host.Port != 22 {
		args = append(args, "-p", strconv.Itoa(r.Host.Port))
	}

	args = append(args, r.Host.Target())
	args = append(args, "bash", "-lc", shellQuote(script))

	return args
}

func contextWithOptionalTimeout(ctx context.Context, command Command) (context.Context, context.CancelFunc) {
	if command.Timeout <= 0 {
		return context.WithCancel(ctx)
	}

	return context.WithTimeout(ctx, command.Timeout)
}

func runCommand(ctx context.Context, cmd *exec.Cmd, host string, command Command) (Result, error) {
	if len(command.Stdin) > 0 {
		cmd.Stdin = bytes.NewReader(command.Stdin)
	}

	var stdoutBuf bytes.Buffer
	var stderrBuf bytes.Buffer

	cmd.Stdout = outputWriter(&stdoutBuf, command.Stdout)
	cmd.Stderr = outputWriter(&stderrBuf, command.Stderr)

	err := cmd.Run()

	result := Result{
		Host:   host,
		Name:   command.Name,
		Stdout: stdoutBuf.String(),
		Stderr: stderrBuf.String(),
	}

	if err == nil {
		result.ExitCode = 0
		return result, nil
	}

	result.ExitCode = exitCode(err)

	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		if command.Name != "" {
			return result, fmt.Errorf("%s timed out after %s", command.Name, command.Timeout)
		}

		return result, fmt.Errorf("command timed out after %s", command.Timeout)
	}

	return result, &ExitError{
		Result: result,
		Err:    err,
	}
}

func buildScript(cmd Command) string {
	var b strings.Builder

	b.WriteString("set -euo pipefail\n")

	for key, value := range cmd.Env {
		b.WriteString("export ")
		b.WriteString(shellIdentifier(key))
		b.WriteString("=")
		b.WriteString(shellQuote(value))
		b.WriteString("\n")
	}

	if cmd.WorkingDir != "" {
		b.WriteString("cd ")
		b.WriteString(shellQuote(cmd.WorkingDir))
		b.WriteString("\n")
	}

	b.WriteString(cmd.Script)
	b.WriteString("\n")

	return b.String()
}

func outputWriter(buf *bytes.Buffer, stream io.Writer) io.Writer {
	if stream == nil {
		return buf
	}

	return io.MultiWriter(buf, stream)
}

func exitCode(err error) int {
	var exitErr *exec.ExitError
	matched := errors.As(err, &exitErr)
	if matched {
		status, ok := exitErr.Sys().(syscall.WaitStatus)
		if ok {
			return status.ExitStatus()
		}
	}

	return 1
}

// ShellQuote returns a safely single-quoted shell string.
func ShellQuote(s string) string {
	return shellQuote(s)
}

func shellQuote(s string) string {
	if s == "" {
		return "''"
	}

	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func shellIdentifier(s string) string {
	var b strings.Builder

	for index, r := range s {
		valid := r == '_' ||
			(r >= 'A' && r <= 'Z') ||
			(r >= 'a' && r <= 'z') ||
			(index > 0 && r >= '0' && r <= '9')

		if valid {
			b.WriteRune(r)
		}
	}

	if b.Len() == 0 {
		return "INVALID_ENV_KEY"
	}

	return b.String()
}
