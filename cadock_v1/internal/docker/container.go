package docker

import (
	"context"
	"fmt"
	"strings"

	"github.com/leandergangso/cadock/internal/remote"
)

// ContainerSpec describes a Docker container to create.
type ContainerSpec struct {
	Name       string
	Image      string
	Network    string
	Entrypoint []string
	Command    []string
	Labels     map[string]string
	Volumes    []string
	Ports      []string
	Env        map[string]string
}

// CreateContainer creates a container. Env is sent through stdin as a temporary env file.
func (c *Client) CreateContainer(ctx context.Context, spec ContainerSpec) error {
	envBytes := formatEnv(spec.Env)
	script := createContainerScript(spec)

	_, err := c.runner.Run(ctx, script, remote.WithName("Create container"), remote.WithStdin(envBytes), remote.WithSensitive())
	return err
}

func createContainerScript(spec ContainerSpec) string {
	var args []string

	args = append(args, "docker", "create", "--name", remote.ShellQuote(spec.Name))

	if spec.Network != "" {
		args = append(args, "--network", remote.ShellQuote(spec.Network))
	}

	for key, value := range spec.Labels {
		args = append(args, "--label", remote.ShellQuote(key+"="+value))
	}

	for _, volume := range spec.Volumes {
		args = append(args, "--volume", remote.ShellQuote(volume))
	}

	for _, port := range spec.Ports {
		args = append(args, "--publish", remote.ShellQuote(port))
	}

	for _, entry := range spec.Entrypoint {
		args = append(args, "--entrypoint", remote.ShellQuote(entry))
	}

	args = append(args, "--restart", "unless-stopped")
	args = append(args, "--env-file", "\"$env_file\"")
	args = append(args, remote.ShellQuote(spec.Image))

	for _, part := range spec.Command {
		args = append(args, remote.ShellQuote(part))
	}

	return fmt.Sprintf(`
env_dir="${XDG_RUNTIME_DIR:-/tmp}/cadock"
mkdir -p "$env_dir"
chmod 700 "$env_dir"
env_file="$(mktemp "$env_dir/env.XXXXXX")"
chmod 600 "$env_file"
cat > "$env_file"
cleanup() {
  rm -f "$env_file"
}
trap cleanup EXIT
%s >/dev/null
`, strings.Join(args, " "))
}

func formatEnv(values map[string]string) []byte {
	var b strings.Builder

	for key, value := range values {
		b.WriteString(key)
		b.WriteByte('=')
		b.WriteString(quoteEnv(value))
		b.WriteByte('\n')
	}

	return []byte(b.String())
}

func quoteEnv(value string) string {
	var b strings.Builder
	b.WriteByte('"')

	for _, r := range value {
		if r == '\\' || r == '"' || r == '$' || r == '`' {
			b.WriteByte('\\')
		}

		b.WriteRune(r)
	}

	b.WriteByte('"')
	return b.String()
}
