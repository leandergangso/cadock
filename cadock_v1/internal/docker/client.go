package docker

import (
	"context"
	"fmt"
	"strings"

	"github.com/leandergangso/cadock/internal/remote"
)

// Client runs Docker commands through a remote runner.
type Client struct {
	runner remote.Runner
}

// New creates a Docker client backed by a runner.
func New(runner remote.Runner) *Client {
	return &Client{runner: runner}
}

// Login logs into a registry using docker login --password-stdin.
func (c *Client) Login(ctx context.Context, server string, username string, password string) error {
	if server == "" || username == "" || password == "" {
		return nil
	}

	script := fmt.Sprintf("docker login %s -u %s --password-stdin", remote.ShellQuote(server), remote.ShellQuote(username))
	_, err := c.runner.Run(ctx, script, remote.WithName("Docker login"), remote.WithStdin([]byte(password+"\n")), remote.WithSensitive())
	return err
}

// Build builds an image locally or remotely depending on the runner used.
func (c *Client) Build(ctx context.Context, image string, contextDir string, dockerfile string, noCache bool) error {
	args := []string{"docker", "build", "-t", remote.ShellQuote(image)}

	if dockerfile != "" {
		args = append(args, "-f", remote.ShellQuote(dockerfile))
	}

	if noCache {
		args = append(args, "--no-cache")
	}

	if contextDir == "" {
		contextDir = "."
	}

	args = append(args, remote.ShellQuote(contextDir))
	script := strings.Join(args, " ")

	_, err := c.runner.Run(ctx, script, remote.WithName("Build image"))
	return err
}

// Push pushes an image to its registry.
func (c *Client) Push(ctx context.Context, image string) error {
	script := "docker push " + remote.ShellQuote(image)
	_, err := c.runner.Run(ctx, script, remote.WithName("Push image"))
	return err
}

// Pull pulls an image on the target host.
func (c *Client) Pull(ctx context.Context, image string) error {
	script := "docker pull " + remote.ShellQuote(image)
	_, err := c.runner.Run(ctx, script, remote.WithName("Pull image"))
	return err
}

// EnsureNetwork creates a Docker network if it does not already exist.
func (c *Client) EnsureNetwork(ctx context.Context, name string) error {
	script := fmt.Sprintf("docker network inspect %s >/dev/null 2>&1 || docker network create %s >/dev/null", remote.ShellQuote(name), remote.ShellQuote(name))
	_, err := c.runner.Run(ctx, script, remote.WithName("Ensure Docker network"))
	return err
}

// RemoveContainer removes a container if it exists.
func (c *Client) RemoveContainer(ctx context.Context, name string) error {
	script := fmt.Sprintf("docker rm -f %s >/dev/null 2>&1 || true", remote.ShellQuote(name))
	_, err := c.runner.Run(ctx, script, remote.WithName("Remove container"))
	return err
}

// StopContainer stops a container if it exists.
func (c *Client) StopContainer(ctx context.Context, name string) error {
	script := fmt.Sprintf("docker stop %s >/dev/null 2>&1 || true", remote.ShellQuote(name))
	_, err := c.runner.Run(ctx, script, remote.WithName("Stop container"))
	return err
}

// StartContainer starts an existing container.
func (c *Client) StartContainer(ctx context.Context, name string) error {
	script := fmt.Sprintf("docker start %s >/dev/null", remote.ShellQuote(name))
	_, err := c.runner.Run(ctx, script, remote.WithName("Start container"))
	return err
}

// InspectRunning checks whether a container is running.
func (c *Client) InspectRunning(ctx context.Context, name string) (bool, error) {
	script := fmt.Sprintf("docker inspect -f '{{.State.Running}}' %s", remote.ShellQuote(name))
	result, err := c.runner.Run(ctx, script, remote.WithName("Inspect container"))
	if err != nil {
		return false, err
	}

	return strings.TrimSpace(result.Stdout) == "true", nil
}

// Logs streams or returns Docker logs.
func (c *Client) Logs(ctx context.Context, name string, tail int, follow bool) error {
	args := []string{"docker", "logs"}

	if tail > 0 {
		args = append(args, "--tail", fmt.Sprintf("%d", tail))
	}

	if follow {
		args = append(args, "-f")
	}

	args = append(args, remote.ShellQuote(name))
	script := strings.Join(args, " ")

	_, err := c.runner.Run(ctx, script, remote.WithName("Docker logs"))
	return err
}
