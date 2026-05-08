package docker

import (
	"context"
	"fmt"
	"strings"

	"github.com/leandergangso/cadock/internal/run"
)

// Client wraps Docker CLI commands executed by a runner.
type Client struct {
	Runner run.Runner
}

// New creates a Docker client using local or SSH execution.
func New(runner run.Runner) Client {
	return Client{Runner: runner}
}

// Pull pulls an image on the runner host.
func (client Client) Pull(ctx context.Context, image string) error {
	_, err := client.Runner.Run(ctx, "docker pull "+run.ShellQuote(image), run.WithName("Pull image"))
	return err
}

// Build builds a local Docker image.
func (client Client) Build(ctx context.Context, image string, contextDir string, dockerfile string) error {
	if contextDir == "" {
		contextDir = "."
	}

	if dockerfile == "" {
		dockerfile = "Dockerfile"
	}

	script := fmt.Sprintf("docker build -t %s -f %s %s", run.ShellQuote(image), run.ShellQuote(dockerfile), run.ShellQuote(contextDir))
	_, err := client.Runner.Run(ctx, script, run.WithName("Build image"))
	return err
}

// Push pushes an image from the runner host.
func (client Client) Push(ctx context.Context, image string) error {
	_, err := client.Runner.Run(ctx, "docker push "+run.ShellQuote(image), run.WithName("Push image"))
	return err
}

// Login logs into a Docker registry using password-stdin.
func (client Client) Login(ctx context.Context, server string, username string, password string) error {
	script := fmt.Sprintf("docker login %s -u %s --password-stdin", run.ShellQuote(server), run.ShellQuote(username))
	_, err := client.Runner.Run(ctx, script, run.WithName("Docker login"), run.WithStdin([]byte(password+"\n")), run.WithSensitive())
	return err
}

// EnsureNetwork creates a Docker network if it does not already exist.
func (client Client) EnsureNetwork(ctx context.Context, name string) error {
	script := fmt.Sprintf("docker network inspect %s >/dev/null 2>&1 || docker network create %s >/dev/null", run.ShellQuote(name), run.ShellQuote(name))
	_, err := client.Runner.Run(ctx, script, run.WithName("Ensure Docker network"))
	return err
}

// RunContainer starts a container from a spec.
func (client Client) RunContainer(ctx context.Context, spec ContainerSpec) error {
	script := spec.script()
	_, err := client.Runner.Run(ctx, script, run.WithName("Start container"), run.WithStdin(spec.EnvFile), run.WithSensitive())
	return err
}

// Stop stops a container if it exists.
func (client Client) Stop(ctx context.Context, name string) error {
	script := fmt.Sprintf("docker stop %s >/dev/null 2>&1 || true", run.ShellQuote(name))
	_, err := client.Runner.Run(ctx, script, run.WithName("Stop container"))
	return err
}

// Remove removes a container if it exists.
func (client Client) Remove(ctx context.Context, name string) error {
	script := fmt.Sprintf("docker rm -f %s >/dev/null 2>&1 || true", run.ShellQuote(name))
	_, err := client.Runner.Run(ctx, script, run.WithName("Remove container"))
	return err
}

// Logs streams or reads logs from a container.
func (client Client) Logs(ctx context.Context, name string, follow bool, tail int) error {
	args := []string{"docker", "logs"}
	if follow {
		args = append(args, "-f")
	}

	if tail > 0 {
		args = append(args, "--tail", fmt.Sprintf("%d", tail))
	}

	args = append(args, name)

	quoted := make([]string, 0, len(args))
	for _, arg := range args {
		quoted = append(quoted, run.ShellQuote(arg))
	}

	_, err := client.Runner.Run(ctx, strings.Join(quoted, " "), run.WithName("Show logs"))
	return err
}
