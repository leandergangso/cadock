package docker

import (
	"fmt"
	"strings"

	"github.com/leandergangso/cadock/internal/run"
)

// ContainerSpec describes a docker run command.
type ContainerSpec struct {
	Name       string
	Image      string
	Network    string
	EnvFile    []byte
	Ports      []string
	Volumes    []string
	Labels     map[string]string
	Entrypoint []string
	Command    []string
}

func (spec ContainerSpec) script() string {
	parts := []string{
		"set -euo pipefail",
		"tmp=''",
		"cleanup() { if [ -n \"$tmp\" ]; then rm -f \"$tmp\"; fi }",
		"trap cleanup EXIT",
	}

	if len(spec.EnvFile) > 0 {
		parts = append(parts, "tmp=$(mktemp ${XDG_RUNTIME_DIR:-/tmp}/cadock-env.XXXXXX)")
		parts = append(parts, "chmod 600 \"$tmp\"")
		parts = append(parts, "cat > \"$tmp\"")
	}

	runParts := []string{"docker", "run", "-d", "--restart", "unless-stopped", "--name", spec.Name}

	if spec.Network != "" {
		runParts = append(runParts, "--network", spec.Network)
	}

	if len(spec.EnvFile) > 0 {
		runParts = append(runParts, "--env-file", "$tmp")
	}

	for _, port := range spec.Ports {
		runParts = append(runParts, "-p", port)
	}

	for _, volume := range spec.Volumes {
		runParts = append(runParts, "-v", volume)
	}

	for key, value := range spec.Labels {
		runParts = append(runParts, "--label", key+"="+value)
	}

	if len(spec.Entrypoint) > 0 {
		runParts = append(runParts, "--entrypoint", strings.Join(spec.Entrypoint, " "))
	}

	runParts = append(runParts, spec.Image)
	runParts = append(runParts, spec.Command...)

	parts = append(parts, quoteCommand(runParts))

	return strings.Join(parts, "\n")
}

func quoteCommand(parts []string) string {
	quoted := make([]string, 0, len(parts))
	for _, part := range parts {
		if part == "$tmp" {
			quoted = append(quoted, part)
			continue
		}

		quoted = append(quoted, run.ShellQuote(part))
	}

	return strings.Join(quoted, " ")
}

// ContainerName returns the deterministic Cadock container name.
func ContainerName(project string, service string, slot string) string {
	return fmt.Sprintf("cadock-%s-%s-%s", project, service, slot)
}

// NetworkName returns the deterministic Cadock Docker network name.
func NetworkName(project string) string {
	return fmt.Sprintf("cadock-%s", project)
}
