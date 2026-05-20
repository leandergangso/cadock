package run

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

func NewSSH(host, user string, port int, output OutputFn) *ssh {
	return &ssh{
		Host:   host,
		User:   user,
		Port:   port,
		output: output,
	}
}

func NewSSHTarget(target string, output OutputFn) *ssh {
	return &ssh{
		Target:    target,
		rawTarget: true,
		output:    output,
	}
}

type ssh struct {
	Host string
	User string
	Port int

	Target    string
	rawTarget bool

	DisableMultiplexing bool
	ControlPersist      string
	ControlDir          string

	output OutputFn
}

func (ssh *ssh) Run(ctx context.Context, label string, script string, opts ...Option) (Result, error) {
	var result Result

	host, err := ssh.target()
	if err != nil {
		return result, err
	}

	cmdCtx := newContext(opts...)

	if cmdCtx.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, cmdCtx.Timeout)
		defer cancel()
	}

	script = strings.TrimSpace(script)
	if script == "" {
		return result, fmt.Errorf("script is empty")
	}
	script = "set -euo pipefail\n" + script + "\n"

	args, err := ssh.args(host)
	if err != nil {
		return result, err
	}

	args = append(args, "bash", "-s")

	cmd := exec.CommandContext(ctx, "ssh", args...)
	cmd.Stdin = strings.NewReader(script)

	stdout := newStreamWriter(ssh.output)
	stderr := newStreamWriter(ssh.output)

	cmd.Stdout = stdout
	cmd.Stderr = stderr

	waitErr := cmd.Run()

	stdout.Flush()
	stderr.Flush()

	result = Result{
		Target:   host,
		Label:    label,
		Stdout:   stdout.Text(),
		Stderr:   stderr.Text(),
		ExitCode: exitCode(waitErr),
	}

	if ctx.Err() != nil {
		if errors.Is(ctx.Err(), context.Canceled) {
			return result, fmt.Errorf("interrupted")
		}
		return result, ctx.Err()
	}

	if waitErr != nil {
		return result, &ExitError{Result: result, Err: waitErr}
	}

	return result, nil
}

func (ssh ssh) args(host string) ([]string, error) {
	args := []string{
		"-o", "BatchMode=yes",
		"-o", "ConnectTimeout=10",
	}

	if !ssh.rawTarget {
		port := ssh.Port
		if port == 0 {
			port = 22
		}
		args = append(args, "-p", strconv.Itoa(port))
	}

	if !ssh.DisableMultiplexing {
		controlPath, err := ssh.controlPath()
		if err != nil {
			return nil, err
		}

		persist := ssh.ControlPersist
		if persist == "" {
			persist = "60s"
		}

		args = append(args,
			"-o", "ControlMaster=auto",
			"-o", "ControlPersist="+persist,
			"-o", "ControlPath="+controlPath,
		)
	}

	args = append(args, host)

	return args, nil
}

func (ssh ssh) target() (string, error) {
	if ssh.rawTarget {
		if ssh.Target == "" {
			return "", fmt.Errorf("missing target")
		}
		return ssh.Target, nil
	}
	if ssh.Host == "" {
		return "", fmt.Errorf("missing host")
	}
	if ssh.User != "" {
		return ssh.User + "@" + ssh.Host, nil
	}
	return ssh.Host, nil
}

func (ssh ssh) controlPath() (string, error) {
	controlDir := ssh.ControlDir
	if controlDir == "" {
		controlDir = filepath.Join(os.TempDir(), "cadock-ssh")
	}

	if err := os.MkdirAll(controlDir, 0700); err != nil {
		return "", err
	}

	if err := os.Chmod(controlDir, 0700); err != nil {
		return "", err
	}

	return filepath.Join(controlDir, "%C"), nil
}
