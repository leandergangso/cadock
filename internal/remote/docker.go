package remote

import (
	"context"
	"encoding/base64"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/leandergangso/cadock/internal/sshx"
)

type Docker struct{ SSH sshx.Client }

type Container struct {
	Name   string
	Labels map[string]string
}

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

func (d Docker) Login(ctx context.Context, server, username, password string) (string, error) {
	cmd := fmt.Sprintf("printf %%s %s | docker login %s --username %s --password-stdin", sh(password), sh(server), sh(username))
	out, err := d.SSH.Run(ctx, cmd)
	if err != nil {
		return out, fmt.Errorf("docker login: %w", err)
	}
	return out, nil
}

func (d Docker) Pull(ctx context.Context, image string) (string, error) {
	out, err := d.SSH.Run(ctx, "docker pull "+sh(image))
	if err != nil {
		return out, fmt.Errorf("docker pull %s: %w", image, err)
	}
	return out, nil
}

func (d Docker) Remove(ctx context.Context, name string) error {
	_, _ = d.SSH.Run(ctx, "docker rm -f "+sh(name)+" >/dev/null 2>&1 || true")
	return nil
}

func (d Docker) Restart(ctx context.Context, name string) (string, error) {
	out, err := d.SSH.Run(ctx, "docker restart "+sh(name))
	if err != nil {
		return out, fmt.Errorf("docker restart %s: %w", name, err)
	}
	return out, nil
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
		return out, fmt.Errorf("docker run %s: %w", s.Name, err)
	}
	return strings.TrimSpace(out), nil
}

func (d Docker) FindOne(ctx context.Context, labels map[string]string) (Container, error) {
	args := []string{"docker ps -a --format '{{.Names}}|{{.Label \"cadock.slot\"}}|{{.Label \"cadock.generation\"}}'"}
	for k, v := range labels {
		args = append(args, "--filter", sh("label="+k+"="+v))
	}
	out, err := d.SSH.Run(ctx, strings.Join(args, " "))
	if err != nil {
		return Container{}, err
	}
	lines := nonEmptyLines(out)
	if len(lines) == 0 {
		return Container{}, nil
	}
	sort.SliceStable(lines, func(i, j int) bool {
		pi := strings.Split(lines[i], "|")
		pj := strings.Split(lines[j], "|")
		gi, gj := "", ""
		if len(pi) > 2 {
			gi = pi[2]
		}
		if len(pj) > 2 {
			gj = pj[2]
		}
		return gi > gj
	})
	parts := strings.Split(lines[0], "|")
	c := Container{Name: parts[0], Labels: map[string]string{}}
	if len(parts) > 1 {
		c.Labels["cadock.slot"] = parts[1]
	}
	if len(parts) > 2 {
		c.Labels["cadock.generation"] = parts[2]
	}
	return c, nil
}

func (d Docker) PruneByGeneration(ctx context.Context, labels map[string]string, keepContainer string, retain int) error {
	if retain < 0 {
		return nil
	}
	args := []string{"docker ps -a --format '{{.Names}}|{{.Label \"cadock.generation\"}}'"}
	for k, v := range labels {
		args = append(args, "--filter", sh("label="+k+"="+v))
	}
	out, err := d.SSH.Run(ctx, strings.Join(args, " "))
	if err != nil {
		return err
	}
	lines := nonEmptyLines(out)
	sort.SliceStable(lines, func(i, j int) bool {
		pi := strings.Split(lines[i], "|")
		pj := strings.Split(lines[j], "|")
		gi, gj := "", ""
		if len(pi) > 1 {
			gi = pi[1]
		}
		if len(pj) > 1 {
			gj = pj[1]
		}
		return gi > gj
	})
	kept := 0
	for _, line := range lines {
		name := strings.Split(line, "|")[0]
		if name == keepContainer {
			continue
		}
		if kept < retain {
			kept++
			continue
		}
		_ = d.Remove(ctx, name)
	}
	return nil
}

func (d Docker) Status(ctx context.Context, labels map[string]string) (string, error) {
	args := []string{"docker ps -a --format 'table {{.Names}}\\t{{.Image}}\\t{{.Status}}\\t{{.Ports}}'"}
	for k, v := range labels {
		args = append(args, "--filter", sh("label="+k+"="+v))
	}
	out, err := d.SSH.Run(ctx, strings.Join(args, " "))
	if err != nil {
		return out, fmt.Errorf("docker ps: %w", err)
	}
	return out, nil
}

func (d Docker) Logs(ctx context.Context, name string, tail int, follow bool) error {
	if tail <= 0 {
		tail = 100
	}
	cmd := fmt.Sprintf("docker logs --tail %d", tail)
	if follow {
		cmd += " -f"
	}
	cmd += " " + sh(name)
	return d.SSH.Stream(ctx, cmd)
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

func (d Docker) CaddyRequest(ctx context.Context, method, adminURL, path string, body []byte) (string, error) {
	url := strings.TrimRight(adminURL, "/") + "/" + strings.TrimLeft(path, "/")
	cmd := "curl -fsS -X " + sh(method)
	if len(body) > 0 {
		encoded := base64.StdEncoding.EncodeToString(body)
		cmd = fmt.Sprintf("printf %%s %s | base64 -d | %s -H 'Content-Type: application/json' --data-binary @-", sh(encoded), cmd)
	}
	cmd += " " + sh(url)
	out, err := d.SSH.Run(ctx, cmd)
	if err != nil {
		return out, fmt.Errorf("caddy %s %s: %w", method, path, err)
	}
	return out, nil
}

func nonEmptyLines(out string) []string {
	var lines []string
	for line := range strings.SplitSeq(strings.TrimSpace(out), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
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
