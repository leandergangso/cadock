package docker

import "context"

func (d Docker) EnsureInstalled(ctx context.Context) error {
	script := `
if [ ! -r /etc/os-release ]; then
	echo "cannot detect operating system: /etc/os-release not found" >&2
	exit 1
fi

. /etc/os-release

if command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1; then
	exit 0
fi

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

if [ -n "$SUDO" ]; then
	if ! command -v sudo >/dev/null 2>&1; then
		echo "sudo is required for Docker install" >&2
		exit 1
	fi
	if ! sudo -n true >/dev/null 2>&1; then
		echo "passwordless sudo is required for Docker install" >&2
		exit 1
	fi
fi

if command -v docker >/dev/null 2>&1; then
	$SUDO systemctl enable docker >/dev/null 2>&1 || true
	$SUDO systemctl start docker >/dev/null 2>&1 || true
	if docker info >/dev/null 2>&1; then
		exit 0
	fi
	if [ -n "$SUDO" ]; then
		$SUDO usermod -aG docker "$(id -un)"
		echo "docker is installed, but the current user needs a new login session for docker group access" >&2
		echo "reconnect and run deploy again" >&2
	else
		echo "docker is installed, but docker info failed" >&2
	fi
	exit 1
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

$SUDO tee /etc/apt/sources.list.d/docker.sources >/dev/null <<EOF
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
if [ -n "$SUDO" ]; then
	$SUDO usermod -aG docker "$(id -un)"
fi

if ! docker info >/dev/null 2>&1; then
	if [ -n "$SUDO" ]; then
		echo "docker is installed, but the current user needs a new login session for docker group access" >&2
		echo "reconnect and run deploy again" >&2
	else
		echo "docker is installed, but docker info failed" >&2
	fi
	exit 1
fi
`

	_, err := d.runner.Run(ctx, "docker ensure installed", script)
	return err
}
