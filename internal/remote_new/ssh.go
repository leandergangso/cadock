package remotenew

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

type SSHFactory struct {
	SSHBin  string
	Verbose bool
}

func NewSSHFactory(sshBin string) *SSHFactory {
	if sshBin == "" {
		sshBin = "ssh"
	}

	return &SSHFactory{
		SSHBin: sshBin,
	}
}

func (f *SSHFactory) Runner(host Host) Runner {
	return &SSHRunner{
		Host:    host,
		SSHBin:  f.SSHBin,
		Verbose: f.Verbose,
	}
}

type SSHRunner struct {
	Host    Host
	SSHBin  string
	Verbose bool
}

func NewSSHRunner(host Host) *SSHRunner {
	return &SSHRunner{
		Host:   host,
		SSHBin: "ssh",
	}
}

func (r *SSHRunner) Run(ctx context.Context, script string, opts ...Option) (Result, error) {
	command := newCommand(script, opts...)

	if command.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, command.Timeout)
		defer cancel()
	}

	remoteScript := buildRemoteScript(command)
	args := r.sshArgs(remoteScript)

	cmd := exec.CommandContext(ctx, r.sshBin(), args...)

	if len(command.Stdin) > 0 {
		cmd.Stdin = bytes.NewReader(command.Stdin)
	}

	var stdoutBuf bytes.Buffer
	var stderrBuf bytes.Buffer

	cmd.Stdout = outputWriter(&stdoutBuf, command.Stdout)
	cmd.Stderr = outputWriter(&stderrBuf, command.Stderr)

	err := cmd.Run()

	result := Result{
		Host:   r.Host.String(),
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

		return result, fmt.Errorf("remote command timed out after %s", command.Timeout)
	}

	return result, &ExitError{
		Result: result,
		Err:    err,
	}
}

func (r *SSHRunner) sshBin() string {
	if r.SSHBin == "" {
		return "ssh"
	}

	return r.SSHBin
}

func (r *SSHRunner) sshArgs(remoteScript string) []string {
	args := []string{
		"-o", "BatchMode=yes",
	}

	if r.Host.Port > 0 && r.Host.Port != 22 {
		args = append(args, "-p", strconv.Itoa(r.Host.Port))
	}

	args = append(args, r.Host.Target())

	// Run a login-ish shell command remotely. This keeps OpenSSH behavior native:
	// ~/.ssh/config, ssh-agent, hardware keys, ProxyJump, ControlMaster, etc.
	args = append(args, "bash", "-lc", shellQuote(remoteScript))

	return args
}

func buildRemoteScript(cmd Command) string {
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
	exitErr, ok := errors.AsType[*exec.ExitError](err)
	if ok {
		if status, ok := exitErr.Sys().(syscall.WaitStatus); ok {
			return status.ExitStatus()
		}
	}

	return 1
}

func shellQuote(s string) string {
	if s == "" {
		return "''"
	}

	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func shellIdentifier(s string) string {
	var b strings.Builder

	for i, r := range s {
		valid := r == '_' ||
			(r >= 'A' && r <= 'Z') ||
			(r >= 'a' && r <= 'z') ||
			(i > 0 && r >= '0' && r <= '9')

		if valid {
			b.WriteRune(r)
		}
	}

	if b.Len() == 0 {
		return "INVALID_ENV_KEY"
	}

	return b.String()
}
