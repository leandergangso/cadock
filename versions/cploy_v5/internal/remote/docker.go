package remote

import (
	"context"
	"encoding/base64"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/leander/cadock/internal/sshx"
)

type Docker struct{ SSH sshx.Client }

type ContainerSpec struct {
	Name          string
	Image         string
	Command       string
	Env           map[string]string
	Labels        map[string]string
	ContainerPort int
	HostPort      int
	Volumes       []string
	HealthCmd     string
}

func (d Docker) Login(ctx context.Context, server, username, password string) error {
	cmd := fmt.Sprintf("printf %%s %s | docker login %s --username %s --password-stdin", sh(password), sh(server), sh(username))
	out, err := d.SSH.Run(ctx, cmd)
	if err != nil {
		return fmt.Errorf("docker login: %w\n%s", err, out)
	}
	return nil
}

func (d Docker) Pull(ctx context.Context, image string) error {
	out, err := d.SSH.Run(ctx, "docker pull "+sh(image))
	if err != nil {
		return fmt.Errorf("docker pull %s: %w\n%s", image, err, out)
	}
	return nil
}

func (d Docker) Remove(ctx context.Context, name string) error {
	_, _ = d.SSH.Run(ctx, "docker rm -f "+sh(name)+" >/dev/null 2>&1 || true")
	return nil
}

func (d Docker) Start(ctx context.Context, s ContainerSpec) (string, error) {
	args := []string{"docker run -d", "--name", sh(s.Name), "--restart unless-stopped"}
	if s.ContainerPort > 0 && s.HostPort > 0 {
		args = append(args, "-p", sh(fmt.Sprintf("127.0.0.1:%d:%d", s.HostPort, s.ContainerPort)))
	}
	for _, v := range s.Volumes {
		args = append(args, "-v", sh(v))
	}
	keys := make([]string, 0, len(s.Env))
	for k := range s.Env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		args = append(args, "-e", sh(k+"="+s.Env[k]))
	}
	labelKeys := make([]string, 0, len(s.Labels))
	for k := range s.Labels {
		labelKeys = append(labelKeys, k)
	}
	sort.Strings(labelKeys)
	for _, k := range labelKeys {
		args = append(args, "--label", sh(k+"="+s.Labels[k]))
	}
	if s.HealthCmd != "" {
		args = append(args, "--health-cmd", sh(s.HealthCmd), "--health-interval 10s", "--health-timeout 5s", "--health-retries 6")
	}
	args = append(args, sh(s.Image))
	if s.Command != "" {
		args = append(args, s.Command)
	}
	out, err := d.SSH.Run(ctx, strings.Join(args, " "))
	if err != nil {
		return "", fmt.Errorf("docker run %s: %w\n%s", s.Name, err, out)
	}
	return strings.TrimSpace(out), nil
}

func (d Docker) FindColor(ctx context.Context, labels map[string]string) (string, error) {
	args := []string{"docker ps -a --format '{{.Label \"cadock.color\"}}'"}
	for k, v := range labels {
		args = append(args, "--filter", sh("label="+k+"="+v))
	}
	out, err := d.SSH.Run(ctx, strings.Join(args, " "))
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "blue" || line == "green" {
			return line, nil
		}
	}
	return "", nil
}

func (d Docker) InspectHealth(ctx context.Context, name string) (string, error) {
	out, err := d.SSH.Run(ctx, "docker inspect --format '{{if .State.Health}}{{.State.Health.Status}}{{else}}{{.State.Status}}{{end}}' "+sh(name))
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

func (d Docker) ExecHTTP(ctx context.Context, url string, timeout string) error {
	cmd := fmt.Sprintf("curl -fsS --max-time %s %s >/dev/null", sh(timeout), sh(url))
	out, err := d.SSH.Run(ctx, cmd)
	if err != nil {
		return fmt.Errorf("remote healthcheck %s: %w\n%s", url, err, out)
	}
	return nil
}

func (d Docker) UploadEnvFile(ctx context.Context, env map[string]string, remotePath string) error {
	var b strings.Builder
	keys := make([]string, 0, len(env))
	for k := range env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(envQuote(env[k]))
		b.WriteByte('\n')
	}
	_, err := d.SSH.CopyReader(ctx, strings.NewReader(b.String()), remotePath, "0600")
	return err
}

func (d Docker) LoadCaddy(ctx context.Context, adminURL string, jsonConfig []byte) error {
	encoded := base64.StdEncoding.EncodeToString(jsonConfig)
	cmd := fmt.Sprintf("printf %%s %s | base64 -d | curl -fsS -X POST -H 'Content-Type: application/json' --data-binary @- %s/load >/dev/null", sh(encoded), sh(strings.TrimRight(adminURL, "/")))
	out, err := d.SSH.Run(ctx, cmd)
	if err != nil {
		return fmt.Errorf("caddy load: %w\n%s", err, out)
	}
	return nil
}

var safe = regexp.MustCompile(`^[a-zA-Z0-9_./:@%+=,-]+$`)

func sh(s string) string {
	if safe.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}
func envQuote(s string) string     { return strconvQuote(s) }
func strconvQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }
