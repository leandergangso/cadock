package docker

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/run"
)

type Docker struct {
	runner run.Runner
}

type BuildSpec struct {
	Registry   string
	Image      string
	Tag        string
	ContextDir string
	Dockerfile string
}

type ContainerSpec struct {
	Name        string
	Alias       string
	VolumeOwner string
	Registry    string
	Image       string
	Tag         string
	Network     string
	Port        int
	Ports       []string
	Entrypoint  []string
	Command     []string
	Env         map[string]string
	Volumes     []config.Volume
}

func New(runner run.Runner) Docker {
	return Docker{runner}
}

func (d Docker) Build(ctx context.Context, spec BuildSpec) error {
	contextDir := spec.ContextDir
	if contextDir == "" {
		contextDir = "."
	}
	dockerfile := spec.Dockerfile
	if dockerfile == "" {
		dockerfile = "Dockerfile"
	}
	imageRef := imageRef(spec.Registry, spec.Image, spec.Tag)
	script := fmt.Sprintf("docker build -t %s -f %s %s", run.ShellQuote(imageRef), run.ShellQuote(dockerfile), run.ShellQuote(contextDir))
	_, err := d.runner.Run(ctx, "docker build", script)
	return err
}

func (d Docker) Push(ctx context.Context, server string, image string, tag string, latest bool) error {
	fullImg := imageRef(server, image, tag)
	script := fmt.Sprintf("docker push %s", run.ShellQuote(fullImg))
	if latest {
		script += fmt.Sprintf("\ndocker tag %s %s\ndocker push %s",
			run.ShellQuote(fullImg),
			run.ShellQuote(imageRef(server, image, "latest")),
			run.ShellQuote(imageRef(server, image, "latest")),
		)
	}
	_, err := d.runner.Run(ctx, "docker push", script)
	return err
}

func (d Docker) Pull(ctx context.Context, registry string, image string, tag string) error {
	script := "docker pull " + run.ShellQuote(imageRef(registry, image, tag))
	_, err := d.runner.Run(ctx, "docker pull", script)
	return err
}

func (d Docker) Login(ctx context.Context, server string, username string, password string) error {
	if strings.TrimSpace(password) == "" {
		return fmt.Errorf("registry password is empty")
	}
	script := fmt.Sprintf("printf '%%s' %s | docker login %s -u %s --password-stdin >/dev/null", run.ShellQuote(password), run.ShellQuote(server), run.ShellQuote(username))
	_, err := d.runner.Run(ctx, "docker login", script)
	return err
}

func (d Docker) EnsureNetwork(ctx context.Context, name string) error {
	script := fmt.Sprintf("docker network inspect %s >/dev/null 2>&1 || docker network create %s", run.ShellQuote(name), run.ShellQuote(name))
	_, err := d.runner.Run(ctx, "docker ensure network", script)
	return err
}

func (d Docker) ContainerHostPort(ctx context.Context, name string, containerPort int) (string, bool, error) {
	if containerPort <= 0 {
		return "", false, fmt.Errorf("container port is required for %q", name)
	}

	script := fmt.Sprintf(`
for i in $(seq 1 20); do
	output="$(docker port %s %d/tcp 2>/dev/null || true)"
	if [ -n "$output" ]; then
		printf '%%s\n' "$output"
		exit 0
	fi
	sleep 0.1
done
exit 0
`, run.ShellQuote(name), containerPort)
	res, err := d.runner.Run(ctx, "docker container host port", script)
	if err != nil {
		return "", false, err
	}

	output := strings.TrimSpace(res.Stdout)
	if output == "" {
		return "", false, nil
	}
	lines := strings.SplitSeq(output, "\n")
	for line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		_, hostPort, err := net.SplitHostPort(line)
		if err != nil {
			return "", false, fmt.Errorf("invalid docker port output for %q: %w", name, err)
		}
		return hostPort, true, nil
	}

	return "", false, nil
}

func (d Docker) ContainersByPrefix(ctx context.Context, prefix string) ([]string, error) {
	if prefix == "" {
		return nil, fmt.Errorf("container prefix is required")
	}
	filter := "^/" + regexp.QuoteMeta(prefix)
	script := fmt.Sprintf("docker ps -a --filter name=%s --format '{{.Names}}\\t{{.Image}}\\t{{.State}}'", run.ShellQuote(filter))
	res, err := d.runner.Run(ctx, "docker list containers", script)
	if err != nil {
		return nil, err
	}

	return parseContainerNames(strings.TrimSpace(res.Stdout))
}

func (d Docker) Create(ctx context.Context, spec ContainerSpec) error {
	args := []string{"docker", "create", "--name", spec.Name, "--restart", "unless-stopped"}

	if spec.Network != "" {
		args = append(args, "--network", spec.Network)
	}
	if spec.Alias != "" {
		args = append(args, "--network-alias", spec.Alias)
	}
	if spec.Port > 0 {
		mapping := fmt.Sprintf("127.0.0.1::%d", spec.Port)
		args = append(args, "-p", mapping)
	}
	for _, mapping := range spec.Ports {
		if mapping != "" {
			args = append(args, "-p", mapping)
		}
	}

	if len(spec.Env) > 0 {
		keys := make([]string, 0, len(spec.Env))
		for key := range spec.Env {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			args = append(args, "--env", key+"="+spec.Env[key])
		}
	}
	for _, volume := range spec.Volumes {
		resolved := volume
		if resolved.Name == "" {
			volumeNameOwner := spec.VolumeOwner
			if volumeNameOwner == "" {
				volumeNameOwner = spec.Name
			}
			resolved.Name = volumeName(volumeNameOwner, resolved.Target)
		}
		args = append(args, "--volume", resolved.Name+":"+resolved.Target)
	}
	if len(spec.Entrypoint) > 1 {
		return fmt.Errorf("entrypoint can contain at most one value for container %q", spec.Name)
	}
	if len(spec.Entrypoint) == 1 {
		args = append(args, "--entrypoint", spec.Entrypoint[0])
	}

	args = append(args, imageRef(spec.Registry, spec.Image, spec.Tag))
	args = append(args, spec.Command...)

	script := run.ShellJoin(args)
	_, err := d.runner.Run(ctx, "docker create", script)
	return err
}

func (d Docker) Start(ctx context.Context, name string) error {
	script := "docker start " + run.ShellQuote(name)
	_, err := d.runner.Run(ctx, "docker start", script)
	return err
}

func (d Docker) Running(ctx context.Context, name string) (bool, error) {
	script := "docker inspect -f '{{.State.Running}}' " + run.ShellQuote(name)
	result, err := d.runner.Run(ctx, "docker running", script)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(result.Stdout) == "true", nil
}

func (d Docker) Stop(ctx context.Context, name string) error {
	script := "docker stop " + run.ShellQuote(name)
	_, err := d.runner.Run(ctx, "docker stop", script)
	return err
}

func (d Docker) Remove(ctx context.Context, name string) error {
	script := "docker rm -f " + run.ShellQuote(name)
	_, err := d.runner.Run(ctx, "docker remove", script)
	return err
}

func (d Docker) WaitOnHTTP(ctx context.Context, endpoint string, interval time.Duration, timeout time.Duration, attempts int) (run.Result, error) {
	if interval <= 0 {
		interval = time.Second
	}
	if timeout <= 0 {
		timeout = time.Second * 5
	}
	if attempts <= 0 {
		attempts = 60
	}

	timeoutSeconds := max(int(timeout.Seconds()), 1)

	script := fmt.Sprintf(`
for i in $(seq 1 %d); do
	if curl -fsS --max-time %d %s >/dev/null; then
		exit 0
	fi
	sleep %s
done

echo "healthcheck failed for %s" >&2
exit 1
`, attempts, timeoutSeconds, run.ShellQuote(endpoint), run.ShellQuote(interval.String()), run.ShellQuote(endpoint))
	return d.runner.Run(ctx, "docker wait healthy", script)
}

func parseContainerNames(output string) ([]string, error) {
	if output == "" {
		return nil, nil
	}
	lines := strings.Split(output, "\n")
	containers := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) != 3 {
			return nil, fmt.Errorf("invalid docker ps output: %q", line)
		}
		containers = append(containers, strings.TrimPrefix(parts[0], "/"))
	}
	return containers, nil
}

func ManagedContainerPrefix(project string, workload string, server string) string {
	return fmt.Sprintf("cadock-%s-%s-%s-", project, workload, server)
}

func ManagedProjectPrefix(project string) string {
	return fmt.Sprintf("cadock-%s-", project)
}

func ManagedContainerName(project string, workload string, server string, revision string, replica int) string {
	if replica > 0 {
		return fmt.Sprintf("cadock-%s-%s-%s-%s-%d", project, workload, server, revision, replica)
	}
	return fmt.Sprintf("cadock-%s-%s-%s-%s", project, workload, server, revision)
}

func imageRef(registry string, image string, tag string) string {
	if strings.TrimSpace(registry) == "" && tag == "" {
		return strings.TrimLeft(strings.TrimSpace(image), "/")
	}
	image = resolveImage(image)
	if strings.TrimSpace(registry) != "" {
		image = strings.TrimRight(registry, "/") + "/" + strings.TrimLeft(image, "/")
	}
	if tag != "" {
		image += ":" + tag
	}
	return image
}

func resolveImage(image string) string {
	image = strings.TrimSpace(image)
	image = strings.TrimLeft(image, "/")

	image = stripDigest(image)
	image = stripRegistryHost(image)
	image = stripTag(image)

	return image
}

func stripRegistryHost(image string) string {
	parts := strings.Split(image, "/")
	if len(parts) < 2 {
		return image
	}
	if hasRegistryHost(parts[0]) {
		return strings.Join(parts[1:], "/")
	}
	return image
}

func hasRegistryHost(first string) bool {
	return strings.Contains(first, ".") ||
		strings.Contains(first, ":") ||
		first == "localhost" ||
		first == "127.0.0.1"
}

func stripTag(image string) string {
	lastSlash := strings.LastIndex(image, "/")
	lastColon := strings.LastIndex(image, ":")
	if lastColon > lastSlash {
		return image[:lastColon]
	}
	return image
}

func stripDigest(image string) string {
	before, _, ok := strings.Cut(image, "@")
	if ok {
		return before
	}
	return image
}

func volumeName(containerName string, target string) string {
	normalizedTarget := path.Clean(strings.TrimSpace(target))
	if normalizedTarget == "." || normalizedTarget == "/" {
		normalizedTarget = strings.TrimSpace(target)
	}

	base := strings.Join([]string{
		"cadock",
		containerName,
		strings.TrimPrefix(normalizedTarget, "/"),
	}, "-")
	base = normalizeVolumeName(base)

	sum := sha256.Sum256([]byte(containerName + "\x00" + normalizedTarget))
	return base + "-" + hex.EncodeToString(sum[:])[:12]
}

func normalizeVolumeName(value string) string {
	value = strings.ToLower(value)

	var builder strings.Builder
	builder.Grow(len(value))

	lastDash := false
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
			builder.WriteRune(r)
			lastDash = false
		case r >= '0' && r <= '9':
			builder.WriteRune(r)
			lastDash = false
		case r == '_' || r == '.':
			builder.WriteRune(r)
			lastDash = false
		default:
			if !lastDash {
				builder.WriteByte('-')
				lastDash = true
			}
		}
	}

	name := strings.Trim(builder.String(), "-.")
	if name == "" {
		return "cadock-volume"
	}
	return name
}
