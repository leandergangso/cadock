package sshx

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/leandergangso/cadock/internal/deploy"
)

// Client intentionally shells out to the native ssh binary.
// That gives cadock support for ~/.ssh/config host aliases, ProxyJump,
// IdentityAgent, AddKeysToAgent, hardware keys, and the user's existing ssh-agent
// without reimplementing OpenSSH behavior in Go.
type Client struct {
	Host         string
	User         string
	Port         int
	IdentityFile string
}

func FromServer(s deploy.Server) Client {
	return Client{Host: s.Host, User: s.User, Port: s.SSHPort, IdentityFile: s.IdentityFile}
}

func (c Client) Target() string {
	if c.User == "" {
		return c.Host
	}
	return c.User + "@" + c.Host
}

func (c Client) baseArgs() []string {
	args := []string{"-o", "BatchMode=yes", "-o", "StrictHostKeyChecking=accept-new"}
	if c.Port > 0 && c.Port != 22 {
		args = append(args, "-p", fmt.Sprintf("%d", c.Port))
	}
	if c.IdentityFile != "" {
		args = append(args, "-i", c.IdentityFile)
	}
	return args
}

func (c Client) Run(ctx context.Context, command string) (string, error) {
	args := append(c.baseArgs(), c.Target(), command)
	cmd := exec.CommandContext(ctx, "ssh", args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	return out.String(), err
}

func (c Client) Stream(ctx context.Context, command string) error {
	args := append(c.baseArgs(), c.Target(), command)
	cmd := exec.CommandContext(ctx, "ssh", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func (c Client) RunScript(ctx context.Context, script string) (string, error) {
	args := append(c.baseArgs(), c.Target(), "bash -se")
	cmd := exec.CommandContext(ctx, "ssh", args...)
	cmd.Stdin = strings.NewReader(script)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	return out.String(), err
}

func (c Client) CopyReader(ctx context.Context, r io.Reader, remotePath string, mode string) (string, error) {
	tmp := remotePath + ".tmp"
	cmdline := fmt.Sprintf("mkdir -p $(dirname %q) && cat > %q && chmod %s %q && mv %q %q", remotePath, tmp, mode, tmp, tmp, remotePath)
	args := append(c.baseArgs(), c.Target(), cmdline)
	cmd := exec.CommandContext(ctx, "ssh", args...)
	cmd.Stdin = r
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	return out.String(), err
}

func (c Client) CopyFile(ctx context.Context, localPath, remotePath, mode string) (string, error) {
	f, err := os.Open(localPath)
	if err != nil {
		return "", err
	}
	defer f.Close()
	return c.CopyReader(ctx, f, remotePath, mode)
}
