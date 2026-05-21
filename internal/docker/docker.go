package docker

import (
	"context"
	"encoding/json"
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
	Image      string
	ContextDir string
	Dockerfile string
}

type ContainerSpec struct {
	Name       string
	Image      string
	Network    string
	Port       int
	Ports      []string
	Entrypoint []string
	Command    []string
	Env        map[string]string
	Volumes    []*config.Volume
}

type ContainerInfo struct {
	ID    string
	Name  string
	Image string
	State string
	IP    string
}

func New(runner run.Runner) Docker {
	return Docker{runner}
}

func FullImage(server string, image string, tag string) string {
	image = config.ResolveImage(image)
	full := path.Join(server, image)
	if tag == "" {
		return full
	}
	return full + ":" + tag
}

func ServiceContainerName(project string, service string, server string, generation string, replica int) string {
	return strings.Join([]string{"cadock", project, service, server, generation, fmt.Sprintf("%d", replica)}, "-")
}

func ServiceContainerPrefix(project string, service string, server string) string {
	return strings.Join([]string{"cadock", project, service, server}, "-") + "-"
}

func AccessoryContainerName(project string, accessory string, server string) string {
	return strings.Join([]string{"cadock", project, accessory, server}, "-")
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
	script := fmt.Sprintf("docker build -t %s -f %s %s", run.ShellQuote(spec.Image), run.ShellQuote(dockerfile), run.ShellQuote(contextDir))
	_, err := d.runner.Run(ctx, "docker build", script)
	return err
}

func (d Docker) Push(ctx context.Context, server string, image string, tag string, latest bool) error {
	fullImg := path.Join(server, image)
	script := fmt.Sprintf("docker push %s", run.ShellQuote(fullImg+":"+tag))
	if latest {
		script += fmt.Sprintf("\ndocker tag %s %s\ndocker push %s",
			run.ShellQuote(fullImg+":"+tag),
			run.ShellQuote(fullImg+":latest"),
			run.ShellQuote(fullImg+":latest"),
		)
	}
	_, err := d.runner.Run(ctx, "docker push", script)
	return err
}

func (d Docker) Pull(ctx context.Context, image string) error {
	script := "docker pull " + run.ShellQuote(image)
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

func (d Docker) ContainerByName(ctx context.Context, name string) (ContainerInfo, error) {
	if name == "" {
		return ContainerInfo{}, fmt.Errorf("container name is required")
	}
	script := fmt.Sprintf("docker inspect --format '{{json .}}' %s", run.ShellQuote(name))
	res, err := d.runner.RunSilent(ctx, "docker inspect container", script)
	if err != nil {
		return ContainerInfo{}, err
	}

	var raw inspectContainer
	if err := json.Unmarshal([]byte(strings.TrimSpace(res.Stdout)), &raw); err != nil {
		return ContainerInfo{}, err
	}
	return raw.containerInfo(), nil
}

func (d Docker) ContainersByPrefix(ctx context.Context, prefix string) ([]ContainerInfo, error) {
	if prefix == "" {
		return nil, fmt.Errorf("container prefix is required")
	}
	filter := "^/" + regexp.QuoteMeta(prefix)
	script := fmt.Sprintf(`
ids="$(docker ps -aq --filter name=%s)"
if [ -z "$ids" ]; then
	exit 0
fi
docker inspect --format '{{json .}}' $ids
`, run.ShellQuote(filter))
	res, err := d.runner.RunSilent(ctx, "docker inspect containers", script)
	if err != nil {
		return nil, err
	}

	var containers []ContainerInfo
	for line := range strings.SplitSeq(strings.TrimSpace(res.Stdout), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var raw inspectContainer
		if err := json.Unmarshal([]byte(line), &raw); err != nil {
			return nil, err
		}
		containers = append(containers, raw.containerInfo())
	}
	return containers, nil
}

func (d Docker) Create(ctx context.Context, spec ContainerSpec) error {
	args := []string{"docker", "create", "--name", spec.Name, "--restart", "unless-stopped"}

	if spec.Network != "" {
		args = append(args, "--network", spec.Network)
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
		if volume == nil {
			continue
		}
		if volume.Name == "" {
			return fmt.Errorf("volume name is required for container %q", spec.Name)
		}
		args = append(args, "--volume", volume.Name+":"+volume.Target)
	}
	if len(spec.Entrypoint) > 1 {
		return fmt.Errorf("entrypoint can contain at most one value for container %q", spec.Name)
	}
	if len(spec.Entrypoint) == 1 {
		args = append(args, "--entrypoint", spec.Entrypoint[0])
	}

	args = append(args, spec.Image)
	args = append(args, spec.Command...)

	script := appendShellArgs(args)
	_, err := d.runner.Run(ctx, "docker create", script)
	return err
}

func (d Docker) Start(ctx context.Context, name string) error {
	script := "docker start " + run.ShellQuote(name)
	_, err := d.runner.Run(ctx, "docker start", script)
	return err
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

func (d Docker) RemoveImage(ctx context.Context, name string) error {
	script := "docker image rm " + run.ShellQuote(name)
	_, err := d.runner.Run(ctx, "docker remove image", script)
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

func (d Docker) StreamLogs(ctx context.Context, name string, tail int, follow bool) error {
	args := []string{"docker", "logs"}

	if tail > 0 {
		args = append(args, "--tail", fmt.Sprintf("%d", tail))
	}
	if follow {
		args = append(args, "--follow")
	}

	args = append(args, name)
	_, err := d.runner.Run(ctx, "docker logs", appendShellArgs(args))
	return err
}

func appendShellArgs(args []string) string {
	quoted := make([]string, 0, len(args))
	for _, arg := range args {
		quoted = append(quoted, run.ShellQuote(arg))
	}
	return strings.Join(quoted, " ")
}

type inspectContainer struct {
	ID              string `json:"Id"`
	Name            string
	Config          inspectConfig
	State           inspectState
	NetworkSettings inspectNetworkSettings
}

type inspectConfig struct {
	Image string
}

type inspectState struct {
	Status string
}

type inspectNetworkSettings struct {
	Ports    map[string][]inspectPortBinding
	Networks map[string]inspectNetwork
}

type inspectPortBinding struct {
	HostIP   string
	HostPort string
}

type inspectNetwork struct {
	IPAddress string
}

func (c inspectContainer) containerInfo() ContainerInfo {
	name := strings.TrimPrefix(c.Name, "/")
	ip := ""
	for _, network := range c.NetworkSettings.Networks {
		if network.IPAddress != "" {
			ip = network.IPAddress
			break
		}
	}
	return ContainerInfo{
		ID:    c.ID,
		Name:  name,
		Image: c.Config.Image,
		State: c.State.Status,
		IP:    ip,
	}
}
