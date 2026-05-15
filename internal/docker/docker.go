package docker

import (
	"context"
	"fmt"
	"path"
	"path/filepath"
	"strings"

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
	Entrypoint []string
	Command    []string
	Env        map[string]string
	EnvFile    string
	Volumes    []*config.Volume
	Labels     map[string]string
}

func New(runner run.Runner) Docker {
	return Docker{runner}
}

func (d Docker) Build(ctx context.Context, spec BuildSpec, opts ...run.Option) error {
	contextDir := spec.ContextDir
	if contextDir == "" {
		contextDir = "."
	}
	dockerfile := spec.Dockerfile
	if dockerfile == "" {
		dockerfile = "Dockerfile"
	}
	script := fmt.Sprintf("docker build --no-cache -t %s:%s -f %s %s", spec.Image, spec.Tag, dockerfile, contextDir)
	_, err := d.runner.Run(ctx, "docker build", script, opts...)
	return err
}

func (d Docker) Push(ctx context.Context, server string, image string, tag string, opts ...run.Option) error {
	fullImg := path.Join(server, image)
	script := fmt.Sprintf("docker push %s:%s\ndocker push %s:latest", fullImg, tag, fullImg)
	_, err := d.runner.Run(ctx, "docker push", script, opts...)
	return err
}

func (d Docker) Pull(ctx context.Context, image string, opts ...run.Option) error {
	script := "docker pull " + image
	_, err := d.runner.Run(ctx, "docker pull", script, opts...)
	return err
}

func (d Docker) Login(ctx context.Context, server string, username string, password string, opts ...run.Option) error {
	script := fmt.Sprintf("docker login %s -u %s --password-stdin", server, username)
	script = run.PipePayload([]byte(password+"\n"), script)
	_, err := d.runner.Run(ctx, "docker login", script, opts...)
	return err
}

func (d Docker) EnsureNetwork(ctx context.Context, name string, opts ...run.Option) error {
	script := fmt.Sprintf("docker network inspect %s >/dev/null 2>&1 || docker network create %s", name, name)
	_, err := d.runner.Run(ctx, "docker ensure network", script, opts...)
	return err
}

func (d Docker) ContainerHostPorts(ctx context.Context, name string) ([]string, error) {
	script := fmt.Sprintf(
		`docker container inspect %s --format '{{range $port, $bindings := .NetworkSettings.Ports}}{{range $bindings}}{{println .HostPort}}{{end}}{{end}}'`,
		name,
	)
	res, err := d.runner.Run(ctx, "docker container host ports", script)
	stdout := strings.TrimSpace(res.Stdout)
	return strings.Split(stdout, "\n"), err
}

func (d Docker) Create(ctx context.Context, spec ContainerSpec, opts ...run.Option) error {
	// NOTE: example usage with secrets as files instead of env
	// docker create --mount type=bind,source=/run/cadock/secrets/myapp-api-abc123,target=/run/secrets,readonly ...
	// chmod 0700 directories
	// chmod 0400 secret files
	// readonly bind mount
	// cleanup when container is removed

	args := []string{"docker create", "--name", spec.Name, "--restart", "unless-stopped"}

	if spec.Network != "" {
		args = append(args, "--network", spec.Network)
	}
	if spec.Port > 0 {
		mapping := fmt.Sprintf("127.0.0.1::%d", spec.Port)
		args = append(args, "-p", mapping)
	}
	if spec.EnvFile != "" {
		args = append(args, "--env-file", spec.EnvFile)
	}

	for key, value := range spec.Env {
		args = append(args, "--env", key+"="+value)
	}
	for key, value := range spec.Labels {
		args = append(args, "--label", key+"="+value)
	}
	for _, volume := range spec.Volumes {
		args = append(args, "--volume", volume.Target) // FIX:
	}
	for _, entry := range spec.Entrypoint {
		// FIX: is this right?
		args = append(args, "--entrypoint", entry)
	}

	args = append(args, spec.Image)
	args = append(args, spec.Command...)

	script := strings.Join(args, " ")
	_, err := d.runner.Run(ctx, "docker create", script, opts...)
	return err
}

func (d Docker) Start(ctx context.Context, name string, opts ...run.Option) error {
	script := "docker start " + name
	_, err := d.runner.Run(ctx, "docker start", script, opts...)
	return err
}

func (d Docker) Stop(ctx context.Context, name string, opts ...run.Option) error {
	script := "docker stop " + name
	_, err := d.runner.Run(ctx, "docker stop", script, opts...)
	return err
}

func (d Docker) Remove(ctx context.Context, name string, opts ...run.Option) error {
	script := "docker rm -f " + name + " >/dev/null 2>&1 || true"
	_, err := d.runner.Run(ctx, "docker remove", script, opts...)
	return err
}

func (d Docker) StreamLogs(ctx context.Context, name string, tail int, follow bool, opts ...run.Option) error {
	args := []string{"docker", "logs"}

	if tail > 0 {
		args = append(args, "--tail", fmt.Sprintf("%d", tail))
	}
	if follow {
		args = append(args, "--follow")
	}

	args = append(args, name)
	_, err := d.runner.Run(ctx, "docker logs", strings.Join(args, " "), opts...)
	return err
}

func (d Docker) EnsureInstalled(ctx context.Context, opts ...run.Option) error {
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

	_, err := d.runner.Run(ctx, "docker ensure installed", script, opts...)
	return err
}
