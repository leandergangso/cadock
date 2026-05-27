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

	output OutputFn
}

func (ssh *SSH) Run(ctx context.Context, label string, script string) (Result, error) {
	host, err := ssh.target()
	if err != nil {
		return Result{}, err
	}

	args, err := ssh.args(host)
	if err != nil {
		return Result{}, err
	}

	command := append(args, "bash", "-s")
	return runScript(ctx, command, script, label, ssh.output)
}

func (ssh SSH) args(host string) ([]string, error) {
	args := []string{
		"-o", "BatchMode=yes",
		"-o", "ConnectTimeout=10",
	}

	if ssh.Port > 0 {
		args = append(args, "-p", strconv.Itoa(ssh.Port))
	}

	if !isCI() {
		controlPath := ssh.controlPath()
		args = append(args,
			"-o", "ControlMaster=auto",
			"-o", "ControlPersist=60s",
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

func (ssh SSH) controlPath() string {
	controlDir := filepath.Join(os.TempDir(), "cadock-ssh")
	return filepath.Join(controlDir, "%C")
}

func isCI() bool {
	return os.Getenv("CI") != "" ||
		os.Getenv("GITHUB_ACTIONS") != "" ||
		os.Getenv("GITLAB_CI") != "" ||
		os.Getenv("BUILDKITE") != "" ||
		os.Getenv("CIRCLECI") != "" ||
		os.Getenv("JENKINS_URL") != "" ||
		os.Getenv("TF_BUILD") != "" ||
		os.Getenv("TEAMCITY_VERSION") != ""
}
