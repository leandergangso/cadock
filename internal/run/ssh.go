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
		host:   host,
		user:   user,
		port:   port,
		output: output,
	}
}

type SSH struct {
	host   string
	user   string
	port   int
	output OutputFn
}

func (ssh *SSH) Run(ctx context.Context, label string, script string) (Result, error) {
	target, err := ssh.target()
	if err != nil {
		return Result{}, err
	}

	args, err := ssh.args(target)
	if err != nil {
		return Result{}, err
	}

	command := append([]string{"ssh"}, args...)
	command = append(command, "bash", "-s")
	return runScript(ctx, command, script, label, ssh.output)
}

func (ssh SSH) args(target string) ([]string, error) {
	args := []string{
		"-o", "BatchMode=yes",
		"-o", "ConnectTimeout=10",
		"-o", "StrictHostKeyChecking=accept-new",
	}

	if ssh.port > 0 {
		args = append(args, "-p", strconv.Itoa(ssh.port))
	}

	if !isCI() {
		controlPath := ssh.controlPath()
		args = append(args,
			"-o", "ControlMaster=auto",
			"-o", "ControlPersist=60s",
			"-o", "ControlPath="+controlPath,
		)
	}

	args = append(args, target)

	return args, nil
}

func (ssh SSH) target() (string, error) {
	if ssh.host == "" {
		return "", fmt.Errorf("missing host")
	}
	if ssh.user != "" {
		return ssh.user + "@" + ssh.host, nil
	}
	return ssh.host, nil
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
