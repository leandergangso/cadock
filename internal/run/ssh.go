package run

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func NewSSH(host, user string, port int, output OutputFn) *SSH {
	return &SSH{
		Host:   host,
		User:   user,
		Port:   port,
		output: output,
	}
}

func NewSSHTarget(target string, port int, output OutputFn) *SSH {
	return &SSH{
		Target:    target,
		Port:      port,
		rawTarget: true,
		output:    output,
	}
}

type SSH struct {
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

func (ssh *SSH) Run(ctx context.Context, label string, script string) (Result, error) {
	var result Result

	host, err := ssh.target()
	if err != nil {
		return result, err
	}

	script, err = normalizeScript(script)
	if err != nil {
		return result, err
	}

	args, err := ssh.args(host)
	if err != nil {
		return result, err
	}

	args = append(args, "bash", "-s")

	proc, err := StartCommand(ctx, CommandSpec{
		Program: "ssh",
		Args:    args,
		Stdin:   strings.NewReader(script),
		Output:  ssh.output,
		Label:   label,
		Target:  host,
	})
	if err != nil {
		return result, err
	}

	return proc.Wait()
}

func (ssh *SSH) RunSilent(ctx context.Context, label string, script string) (Result, error) {
	var result Result

	host, err := ssh.target()
	if err != nil {
		return result, err
	}

	script, err = normalizeScript(script)
	if err != nil {
		return result, err
	}

	args, err := ssh.args(host)
	if err != nil {
		return result, err
	}

	args = append(args, "bash", "-s")

	proc, err := StartCommand(ctx, CommandSpec{
		Program: "ssh",
		Args:    args,
		Stdin:   strings.NewReader(script),
		Output:  nil,
		Label:   label,
		Target:  host,
	})
	if err != nil {
		return result, err
	}

	return proc.Wait()
}

func (ssh SSH) args(host string) ([]string, error) {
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
	} else if ssh.Port > 0 {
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
