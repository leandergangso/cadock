package docker

import (
	"context"
)

func (d Docker) CheckReady(ctx context.Context) error {
	script := `
if docker info >/dev/null 2>&1; then
	exit 0
fi

if command -v docker >/dev/null 2>&1; then
	if [ "$(id -u)" -ne 0 ]; then
		echo "docker is installed but not reachable for this user; add the user to the docker group or run bootstrap with --user as root" >&2
	else
		echo "docker daemon is not reachable; run bootstrap to install and start Docker" >&2
	fi
else
	echo "docker is not installed; run bootstrap first" >&2
fi
exit 1
	`

	_, err := d.runner.Run(ctx, "docker check ready", script)
	return err
}

func (d Docker) EnsureInstalled(ctx context.Context) error {
	script := `
if command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1; then
	exit 0
fi

if [ "$(id -u)" -ne 0 ]; then
	if command -v docker >/dev/null 2>&1; then
		echo "docker is installed but not reachable for this user; add the user to the docker group or run as root" >&2
	else
		echo "root is required to install docker" >&2
	fi
	exit 1
fi

if command -v docker >/dev/null 2>&1; then
	if command -v systemctl >/dev/null 2>&1; then
		systemctl enable docker >/dev/null 2>&1 || true
		systemctl start docker >/dev/null 2>&1 || true
	fi
	if docker info >/dev/null 2>&1; then
		exit 0
	fi
	echo "docker is installed but the daemon is not reachable" >&2
	if command -v systemctl >/dev/null 2>&1; then
		systemctl status docker --no-pager --full >&2 || true
	fi
	exit 1
fi

if [ ! -r /etc/os-release ]; then
	echo "cannot detect operating system" >&2
	exit 1
fi

. /etc/os-release

case "$ID" in
	ubuntu|debian)
		;;
	*)
		echo "unsupported operating system for docker install: $ID" >&2
		exit 1
		;;
esac

if ! command -v systemctl >/dev/null 2>&1; then
	echo "systemctl is required to install docker" >&2
	exit 1
fi

apt-get update -y
apt-get install -y ca-certificates curl

install -m 0755 -d /etc/apt/keyrings
curl -fsSL "https://download.docker.com/linux/$ID/gpg" -o /etc/apt/keyrings/docker.asc
chmod a+r /etc/apt/keyrings/docker.asc

CODENAME="${VERSION_CODENAME:-}"
if [ "$ID" = "ubuntu" ] && [ -n "${UBUNTU_CODENAME:-}" ]; then
	CODENAME="$UBUNTU_CODENAME"
fi

if [ -z "$CODENAME" ]; then
	echo "cannot detect distribution codename" >&2
	exit 1
fi

ARCH="$(dpkg --print-architecture)"

tee /etc/apt/sources.list.d/docker.sources >/dev/null <<EOF
Types: deb
URIs: https://download.docker.com/linux/$ID
Suites: $CODENAME
Components: stable
Architectures: $ARCH
Signed-By: /etc/apt/keyrings/docker.asc
EOF

apt-get update -y
apt-get install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin

systemctl enable docker
systemctl start docker

if ! docker info >/dev/null 2>&1; then
	echo "docker is installed but the daemon is not reachable after install" >&2
	exit 1
fi
`

	_, err := d.runner.Run(ctx, "docker ensure installed", script)
	return err
}
