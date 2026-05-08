package docker

import (
	"context"
	"fmt"
	"strings"

	"github.com/leandergangso/cadock/internal/run"
)

// Docker wraps Docker CLI commands over a runner.
type Docker struct {
	Run run.Runner
}

// BuildSpec describes a Docker build.
type BuildSpec struct {
	Image      string
	Context    string
	Dockerfile string
}

// ContainerSpec describes a Docker container create/run operation.
type ContainerSpec struct {
	Name       string
	Image      string
	Network    string
	Port       int
	HostPort   string
	Entrypoint []string
	Command    []string
	Env        map[string]string
	Volumes    []string
	Labels     map[string]string
}

// New creates a Docker wrapper.
func New(runner run.Runner) Docker {
	return Docker{Run: runner}
}

// Build builds an image locally.
func (d Docker) Build(ctx context.Context, spec BuildSpec, opts ...run.Option) error {
	contextDir := spec.Context
	if contextDir == "" {
		contextDir = "."
	}

	dockerfile := spec.Dockerfile
	if dockerfile == "" {
		dockerfile = "Dockerfile"
	}

	script := fmt.Sprintf(
		"docker build -t %s -f %s %s",
		run.ShellQuote(spec.Image),
		run.ShellQuote(dockerfile),
		run.ShellQuote(contextDir),
	)

	_, err := d.Run.Run(ctx, script, append([]run.Option{run.WithName("Build image")}, opts...)...)
	return err
}

// Push pushes an image to the configured registry.
func (d Docker) Push(ctx context.Context, image string, opts ...run.Option) error {
	script := "docker push " + run.ShellQuote(image)
	_, err := d.Run.Run(ctx, script, append([]run.Option{run.WithName("Push image")}, opts...)...)
	return err
}

// Pull pulls an image on a remote host.
func (d Docker) Pull(ctx context.Context, image string, opts ...run.Option) error {
	script := "docker pull " + run.ShellQuote(image)
	_, err := d.Run.Run(ctx, script, append([]run.Option{run.WithName("Pull image")}, opts...)...)
	return err
}

// Login logs in to a registry using password over stdin.
func (d Docker) Login(ctx context.Context, server string, username string, password string, opts ...run.Option) error {
	script := fmt.Sprintf(
		"docker login %s -u %s --password-stdin",
		run.ShellQuote(server),
		run.ShellQuote(username),
	)

	base := []run.Option{
		run.WithName("Login to registry"),
		run.WithStdin([]byte(password + "\n")),
		run.WithSensitive(),
	}

	_, err := d.Run.Run(ctx, script, append(base, opts...)...)
	return err
}

// EnsureNetwork creates a Docker network if it does not already exist.
func (d Docker) EnsureNetwork(ctx context.Context, name string, opts ...run.Option) error {
	script := fmt.Sprintf("docker network inspect %s >/dev/null 2>&1 || docker network create %s", run.ShellQuote(name), run.ShellQuote(name))
	_, err := d.Run.Run(ctx, script, append([]run.Option{run.WithName("Ensure Docker network")}, opts...)...)
	return err
}

// Create creates a container.
func (d Docker) Create(ctx context.Context, spec ContainerSpec, opts ...run.Option) error {
	parts := []string{"docker create", "--name", run.ShellQuote(spec.Name), "--restart", "unless-stopped"}

	if spec.Network != "" {
		parts = append(parts, "--network", run.ShellQuote(spec.Network))
	}

	if spec.Port > 0 && spec.HostPort != "" {
		mapping := fmt.Sprintf("127.0.0.1:%s:%d", spec.HostPort, spec.Port)
		parts = append(parts, "-p", run.ShellQuote(mapping))
	}

	for key, value := range spec.Env {
		parts = append(parts, "-e", run.ShellQuote(key+"="+value))
	}

	for key, value := range spec.Labels {
		parts = append(parts, "--label", run.ShellQuote(key+"="+value))
	}

	for _, volume := range spec.Volumes {
		parts = append(parts, "-v", run.ShellQuote(volume))
	}

	for _, entry := range spec.Entrypoint {
		parts = append(parts, "--entrypoint", run.ShellQuote(entry))
	}

	parts = append(parts, run.ShellQuote(spec.Image))

	for _, item := range spec.Command {
		parts = append(parts, run.ShellQuote(item))
	}

	script := strings.Join(parts, " ")
	_, err := d.Run.Run(ctx, script, append([]run.Option{run.WithName("Create container")}, opts...)...)
	return err
}

// Start starts a container.
func (d Docker) Start(ctx context.Context, name string, opts ...run.Option) error {
	script := "docker start " + run.ShellQuote(name)
	_, err := d.Run.Run(ctx, script, append([]run.Option{run.WithName("Start container")}, opts...)...)
	return err
}

// Stop stops a container.
func (d Docker) Stop(ctx context.Context, name string, opts ...run.Option) error {
	script := "docker stop " + run.ShellQuote(name)
	_, err := d.Run.Run(ctx, script, append([]run.Option{run.WithName("Stop container")}, opts...)...)
	return err
}

// Remove removes a container.
func (d Docker) Remove(ctx context.Context, name string, opts ...run.Option) error {
	script := "docker rm -f " + run.ShellQuote(name) + " >/dev/null 2>&1 || true"
	_, err := d.Run.Run(ctx, script, append([]run.Option{run.WithName("Remove container")}, opts...)...)
	return err
}

// Logs streams container logs.
func (d Docker) Logs(ctx context.Context, name string, tail int, follow bool, opts ...run.Option) error {
	args := []string{"docker logs"}

	if tail > 0 {
		args = append(args, "--tail", fmt.Sprintf("%d", tail))
	}

	if follow {
		args = append(args, "--follow")
	}

	args = append(args, run.ShellQuote(name))
	_, err := d.Run.Run(ctx, strings.Join(args, " "), append([]run.Option{run.WithName("Logs")}, opts...)...)
	return err
}
