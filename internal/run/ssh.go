package run

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

func NewSSH(host, user string, port int, output OutputFn) *SSH {
	return &SSH{
		Host:   host,
		User:   user,
		Port:   port,
		output: output,
	}
}

type SSH struct {
	Host string
	User string
	Port int

	DisableMultiplexing bool
	ControlPersist      string
	ControlDir          string

	output OutputFn
}

func (ssh *SSH) Run(ctx context.Context, label string, script string) (Result, error) {
	return ssh.run(ctx, label, script)
}

func (ssh *SSH) run(ctx context.Context, label string, script string) (Result, error) {
	host, err := ssh.target()
	if err != nil {
		return Result{}, err
	}

	args, err := ssh.args(host)
	if err != nil {
		return Result{}, err
	}

	args = append(args, "bash", "-s")
	return runScript(ctx, "ssh", args, script, ssh.output, label, host)
}

func (ssh SSH) args(host string) ([]string, error) {
	args := []string{
		"-o", "BatchMode=yes",
		"-o", "ConnectTimeout=10",
	}

	if ssh.Port > 0 {
		args = append(args, "-p", strconv.Itoa(ssh.Port))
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

func (ssh SSH) target() (string, error) {
	if ssh.Host == "" {
		return "", fmt.Errorf("missing host")
	}
	if ssh.User != "" {
		return ssh.User + "@" + ssh.Host, nil
	}
	return ssh.Host, nil
}

func (ssh SSH) controlPath() (string, error) {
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
