package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"path"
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
	Tag        string
	ContextDir string
	Dockerfile string
}

type ContainerSpec struct {
	Name       string
	Image      string
	Network    string
	Port       int
	HostPort   int
	Ports      []string
	Entrypoint []string
	Command    []string
	Env        map[string]string
	EnvFiles   []string
	Volumes    []*config.Volume
	Labels     map[string]string
}

type ContainerInfo struct {
	ID        string
	Name      string
	Image     string
	State     string
	Status    string
	Created   string
	Labels    map[string]string
	HostPorts []string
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
	script := fmt.Sprintf("docker build -t %s -f %s %s", shellQuote(spec.Image), shellQuote(dockerfile), shellQuote(contextDir))
	_, err := d.runner.Run(ctx, "docker build", script)
	return err
}

func FullImage(server string, image string, tag string) string {
	image = config.ResolveImage(image)
	full := path.Join(server, image)
	if tag == "" {
		return full
	}
	return full + ":" + tag
}

func (d Docker) Push(ctx context.Context, server string, image string, tag string) error {
	fullImg := path.Join(server, image)
	script := fmt.Sprintf("docker push %s\ndocker tag %s %s\ndocker push %s",
		shellQuote(fullImg+":"+tag),
		shellQuote(fullImg+":"+tag),
		shellQuote(fullImg+":latest"),
		shellQuote(fullImg+":latest"),
	)
	_, err := d.runner.Run(ctx, "docker push", script)
	return err
}

func (d Docker) Pull(ctx context.Context, image string) error {
	script := "docker pull " + shellQuote(image)
	_, err := d.runner.Run(ctx, "docker pull", script)
	return err
}

func (d Docker) Login(ctx context.Context, server string, username string, password string) error {
	script := fmt.Sprintf("docker login %s -u %s --password-stdin", shellQuote(server), shellQuote(username))
	script = run.PipePayload([]byte(password+"\n"), script)
	_, err := d.runner.Run(ctx, "docker login", script)
	return err
}

func (d Docker) EnsureNetwork(ctx context.Context, name string) error {
	script := fmt.Sprintf("docker network inspect %s >/dev/null 2>&1 || docker network create %s", shellQuote(name), shellQuote(name))
	_, err := d.runner.Run(ctx, "docker ensure network", script)
	return err
}

func (d Docker) ContainerHostPorts(ctx context.Context, name string) ([]string, error) {
	script := fmt.Sprintf(
		`docker container inspect %s --format '{{range $port, $bindings := .NetworkSettings.Ports}}{{range $bindings}}{{println .HostPort}}{{end}}{{end}}'`,
		shellQuote(name),
	)
	res, err := d.runner.Run(ctx, "docker container host ports", script)
	stdout := strings.TrimSpace(res.Stdout)
	if stdout == "" {
		return nil, err
	}
	return strings.Split(stdout, "\n"), err
}

func (d Docker) ServiceContainers(ctx context.Context, project string, service string, server string) ([]ContainerInfo, error) {
	filters := []string{
		"label=cadock.managed=true",
		"label=cadock.project=" + project,
		"label=cadock.service=" + service,
	}
	if server != "" {
		filters = append(filters, "label=cadock.server="+server)
	}
	return d.containers(ctx, filters...)
}

func (d Docker) AccessoryContainers(ctx context.Context, project string, accessory string, server string) ([]ContainerInfo, error) {
	filters := []string{
		"label=cadock.managed=true",
		"label=cadock.project=" + project,
		"label=cadock.accessory=" + accessory,
	}
	if server != "" {
		filters = append(filters, "label=cadock.server="+server)
	}
	return d.containers(ctx, filters...)
}

func (d Docker) ManagedContainers(ctx context.Context, project string) ([]ContainerInfo, error) {
	return d.containers(ctx,
		"label=cadock.managed=true",
		"label=cadock.project="+project,
	)
}

func (d Docker) PS(ctx context.Context, all bool) (string, error) {
	args := []string{"docker", "ps"}
	if all {
		args = append(args, "-a")
	}
	res, err := d.runner.Run(ctx, "docker ps", appendShellArgs(args))
	return res.Stdout, err
}

func (d Docker) Images(ctx context.Context) (string, error) {
	res, err := d.runner.Run(ctx, "docker images", "docker images")
	return res.Stdout, err
}

func (d Docker) containers(ctx context.Context, filters ...string) ([]ContainerInfo, error) {
	args := []string{"docker", "ps", "-aq"}
	for _, filter := range filters {
		args = append(args, "--filter", filter)
	}
	script := fmt.Sprintf(`
ids="$(%s)"
if [ -z "$ids" ]; then
	exit 0
fi
docker inspect --format '{{json .}}' $ids
`, appendShellArgs(args))
	res, err := d.runner.Run(ctx, "docker inspect containers", script)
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
		if spec.HostPort > 0 {
			mapping = fmt.Sprintf("127.0.0.1:%d:%d", spec.HostPort, spec.Port)
		}
		args = append(args, "-p", mapping)
	}
	for _, mapping := range spec.Ports {
		if mapping != "" {
			args = append(args, "-p", mapping)
		}
	}
	for _, envFile := range spec.EnvFiles {
		if envFile != "" {
			args = append(args, "--env-file", envFile)
		}
	}

	for key, value := range spec.Env {
		args = append(args, "--env", key+"="+value)
	}
	for key, value := range spec.Labels {
		args = append(args, "--label", key+"="+value)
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
	for _, entry := range spec.Entrypoint {
		args = append(args, "--entrypoint", entry)
	}

	args = append(args, spec.Image)
	args = append(args, spec.Command...)

	script := appendShellArgs(args)
	_, err := d.runner.Run(ctx, "docker create", script)
	return err
}

func (d Docker) Start(ctx context.Context, name string) error {
	script := "docker start " + shellQuote(name)
	_, err := d.runner.Run(ctx, "docker start", script)
	return err
}

func (d Docker) Stop(ctx context.Context, name string) error {
	script := "docker stop " + shellQuote(name)
	_, err := d.runner.Run(ctx, "docker stop", script)
	return err
}

func (d Docker) Remove(ctx context.Context, name string) error {
	script := "docker rm -f " + shellQuote(name) + " >/dev/null 2>&1 || true"
	_, err := d.runner.Run(ctx, "docker remove", script)
	return err
}

func (d Docker) RemoveWithVolumes(ctx context.Context, name string) error {
	volumes, err := d.MountedVolumes(ctx, name)
	if err != nil {
		return err
	}
	if err := d.Remove(ctx, name); err != nil {
		return err
	}
	if len(volumes) == 0 {
		return nil
	}

	args := append([]string{"docker", "volume", "rm", "-f"}, volumes...)
	script := appendShellArgs(args) + " >/dev/null 2>&1 || true"
	_, err = d.runner.Run(ctx, "docker remove volumes", script)
	return err
}

func (d Docker) StopOldServiceContainers(ctx context.Context, project string, service string, server string, keepName string) error {
	script := fmt.Sprintf(`
containers="$(docker ps -q \
	--filter label=cadock.managed=true \
	--filter label=cadock.project=%s \
	--filter label=cadock.service=%s \
	--filter label=cadock.server=%s)"

if [ -z "$containers" ]; then
	exit 0
fi

for id in $containers; do
	name="$(docker inspect "$id" --format '{{.Name}}' | sed 's#^/##')"
	if [ "$name" = %s ]; then
		continue
	fi
	docker stop "$id" >/dev/null
done
`, shellQuote(project), shellQuote(service), shellQuote(server), shellQuote(keepName))
	_, err := d.runner.Run(ctx, "docker stop old service containers", script)
	return err
}

func (d Docker) PruneServiceContainers(ctx context.Context, project string, service string, server string, keep int) error {
	if keep < 1 {
		keep = 1
	}
	script := fmt.Sprintf(`
docker ps -a \
	--filter label=cadock.managed=true \
	--filter label=cadock.project=%s \
	--filter label=cadock.service=%s \
	--filter label=cadock.server=%s \
	--format '{{.CreatedAt}}\t{{.ID}}' |
	sort -r |
	awk 'NR > %d { print $2 }' |
	xargs -r docker rm -f >/dev/null
`, shellQuote(project), shellQuote(service), shellQuote(server), keep)
	_, err := d.runner.Run(ctx, "docker prune service containers", script)
	return err
}

func (d Docker) MountedVolumes(ctx context.Context, name string) ([]string, error) {
	script := fmt.Sprintf("docker inspect %s --format '{{json .Mounts}}'", shellQuote(name))
	res, err := d.runner.Run(ctx, "docker inspect mounted volumes", script)
	if err != nil {
		return nil, err
	}

	var mounts []inspectMount
	if err := json.Unmarshal([]byte(strings.TrimSpace(res.Stdout)), &mounts); err != nil {
		return nil, err
	}

	volumes := make([]string, 0, len(mounts))
	for _, mount := range mounts {
		if mount.Type == "volume" && mount.Name != "" {
			volumes = append(volumes, mount.Name)
		}
	}
	return volumes, nil
}

func (d Docker) WaitOnHealthy(ctx context.Context, endpoint string) (run.Result, error) {
	return d.WaitOnHTTP(ctx, endpoint, time.Second, 5*time.Second, 60)
}

func (d Docker) WaitOnHTTP(ctx context.Context, endpoint string, interval time.Duration, timeout time.Duration, attempts int) (run.Result, error) {
	if interval <= 0 {
		interval = time.Second
	}
	if timeout <= 0 {
		timeout = 5 * time.Second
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
`, attempts, timeoutSeconds, shellQuote(endpoint), shellQuote(interval.String()), shellQuote(endpoint))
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

func (d Docker) EnsureInstalled(ctx context.Context) error {
	script := `
if command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1; then
	exit 0
fi

if [ ! -r /etc/os-release ]; then
	echo "cannot detect operating system: /etc/os-release not found" >&2
	exit 1
fi

. /etc/os-release

case "$ID" in
	ubuntu|debian)
		;;
	*)
		echo "unsupported operating system for Docker install: $ID" >&2
		exit 1
		;;
esac

if [ "$(id -u)" -ne 0 ]; then
	SUDO="sudo"
else
	SUDO=""
fi

$SUDO apt-get update
$SUDO apt-get install -y ca-certificates curl

$SUDO install -m 0755 -d /etc/apt/keyrings
$SUDO curl -fsSL "https://download.docker.com/linux/$ID/gpg" -o /etc/apt/keyrings/docker.asc
$SUDO chmod a+r /etc/apt/keyrings/docker.asc

CODENAME="${VERSION_CODENAME:-}"
if [ "$ID" = "ubuntu" ] && [ -n "${UBUNTU_CODENAME:-}" ]; then
	CODENAME="$UBUNTU_CODENAME"
fi

if [ -z "$CODENAME" ]; then
	echo "cannot detect distribution codename" >&2
	exit 1
fi

ARCH="$(dpkg --print-architecture)"

# Add Docker's official GPG key:
$SUDO apt-get update
$SUDO apt-get install -y ca-certificates curl
$SUDO install -m 0755 -d /etc/apt/keyrings
$SUDO curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
$SUDO chmod a+r /etc/apt/keyrings/docker.asc

$SUDO tee /etc/apt/sources.list.d/docker.sources <<EOF
Types: deb
URIs: https://download.docker.com/linux/$ID
Suites: $CODENAME
Components: stable
Architectures: $ARCH
Signed-By: /etc/apt/keyrings/docker.asc
EOF

$SUDO apt-get update
$SUDO apt-get install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin

$SUDO systemctl enable docker
$SUDO systemctl start docker

docker info >/dev/null
`

	_, err := d.runner.Run(ctx, "docker ensure installed", script)
	return err
}

func shellQuote(value string) string {
	if value == "" {
		return "''"
	}
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func appendShellArgs(args []string) string {
	quoted := make([]string, 0, len(args))
	for _, arg := range args {
		quoted = append(quoted, shellQuote(arg))
	}
	return strings.Join(quoted, " ")
}

type inspectContainer struct {
	ID              string `json:"Id"`
	Name            string
	Created         string
	Config          inspectConfig
	State           inspectState
	NetworkSettings inspectNetworkSettings
}

type inspectConfig struct {
	Image  string
	Labels map[string]string
}

type inspectState struct {
	Status string
}

type inspectNetworkSettings struct {
	Ports map[string][]inspectPortBinding
}

type inspectMount struct {
	Type string
	Name string
}

type inspectPortBinding struct {
	HostIP   string
	HostPort string
}

func (c inspectContainer) containerInfo() ContainerInfo {
	hostPorts := []string{}
	for _, bindings := range c.NetworkSettings.Ports {
		for _, binding := range bindings {
			if binding.HostPort != "" {
				hostPorts = append(hostPorts, binding.HostPort)
			}
		}
	}

	name := strings.TrimPrefix(c.Name, "/")
	return ContainerInfo{
		ID:        c.ID,
		Name:      name,
		Image:     c.Config.Image,
		State:     c.State.Status,
		Status:    c.State.Status,
		Created:   c.Created,
		Labels:    c.Config.Labels,
		HostPorts: hostPorts,
	}
}
