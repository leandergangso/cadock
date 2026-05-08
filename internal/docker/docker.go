package docker

import (
	"context"
	"fmt"
	"strings"

	"github.com/leandergangso/cadock/internal/run"
)

// Docker wraps Docker CLI commands over a runner.
type Docker struct {
	run.Runner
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
	return Docker{runner}
}

// Build builds an image with docker.
func (d Docker) Build(ctx context.Context, spec BuildSpec, opts ...run.Option) error {
	contextDir := spec.Context
	if contextDir == "" {
		contextDir = "."
	}

	dockerfile := spec.Dockerfile
	if dockerfile == "" {
		dockerfile = "Dockerfile"
	}

	script := fmt.Sprintf("docker build -t %s -f %s %s", spec.Image, dockerfile, contextDir)
	_, err := d.Run(ctx, script, opts...)
	return err
}

// Push pushes an image to the configured registry.
func (d Docker) Push(ctx context.Context, image string, opts ...run.Option) error {
	script := "docker push " + image
	_, err := d.Run(ctx, script, opts...)
	return err
}

// Pull pulls an image on a remote host.
func (d Docker) Pull(ctx context.Context, image string, opts ...run.Option) error {
	script := "docker pull " + image
	_, err := d.Run(ctx, script, opts...)
	return err
}

// Login logs in to a registry using password over stdin.
func (d Docker) Login(ctx context.Context, server string, username string, password string, opts ...run.Option) error {
	script := fmt.Sprintf("docker login %s -u %s --password-stdin", server, username)
	script = run.PipePayload([]byte(password+"\n"), script)
	_, err := d.Run(ctx, script, opts...)
	return err
}

// EnsureNetwork creates a Docker network if it does not already exist.
func (d Docker) EnsureNetwork(ctx context.Context, name string, opts ...run.Option) error {
	script := fmt.Sprintf("docker network inspect %s >/dev/null 2>&1 || docker network create %s", name, name)
	_, err := d.Run(ctx, script, opts...)
	return err
}

// Create creates a container.
func (d Docker) Create(ctx context.Context, spec ContainerSpec, opts ...run.Option) error {
	parts := []string{"docker create", "--name", spec.Name, "--restart", "unless-stopped"}

	if spec.Network != "" {
		parts = append(parts, "--network", spec.Network)
	}

	if spec.Port > 0 && spec.HostPort != "" {
		mapping := fmt.Sprintf("127.0.0.1:%s:%d", spec.HostPort, spec.Port)
		parts = append(parts, "-p", mapping)
	}

	for key, value := range spec.Env {
		parts = append(parts, "-e", key+"="+value)
	}

	for key, value := range spec.Labels {
		parts = append(parts, "--label", key+"="+value)
	}

	for _, volume := range spec.Volumes {
		parts = append(parts, "-v", volume)
	}

	for _, entry := range spec.Entrypoint {
		parts = append(parts, "--entrypoint", entry)
	}

	parts = append(parts, spec.Image)
	parts = append(parts, spec.Command...)

	script := strings.Join(parts, " ")
	_, err := d.Run(ctx, script, opts...)
	return err
}

// Start starts a container.
func (d Docker) Start(ctx context.Context, name string, opts ...run.Option) error {
	script := "docker start " + name
	_, err := d.Run(ctx, script, opts...)
	return err
}

// Stop stops a container.
func (d Docker) Stop(ctx context.Context, name string, opts ...run.Option) error {
	script := "docker stop " + name
	_, err := d.Run(ctx, script, opts...)
	return err
}

// Remove removes a container.
func (d Docker) Remove(ctx context.Context, name string, opts ...run.Option) error {
	script := "docker rm -f " + name + " >/dev/null 2>&1 || true"
	_, err := d.Run(ctx, script, opts...)
	return err
}

// Logs streams container logs.
func (d Docker) Logs(ctx context.Context, name string, tail int, follow bool, opts ...run.Option) error {
	args := []string{"docker", "logs"}

	if tail > 0 {
		args = append(args, "--tail", fmt.Sprintf("%d", tail))
	}
	if follow {
		args = append(args, "--follow")
	}

	args = append(args, name)
	_, err := d.Run(ctx, strings.Join(args, " "), opts...)
	return err
}
