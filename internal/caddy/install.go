package caddy

import "context"

func (c Caddy) EnsureInstalled(ctx context.Context) error {
	script := `
if systemctl is-enabled --quiet caddy 2>/dev/null; then
	echo "caddy.service is enabled; Cadock expects caddy-api" >&2
	exit 1
fi

ensure_srv0() {
	if curl -fsS http://127.0.0.1:2019/config/apps/http/servers/srv0 >/dev/null 2>&1; then
		return 0
	fi

	if ! curl -fsS http://127.0.0.1:2019/config/apps/http >/dev/null 2>&1; then
		cat <<'JSON' | curl -fsS -X PUT http://127.0.0.1:2019/config/apps/http -H 'Content-Type: application/json' --data-binary @-
{
  "servers": {
    "srv0": {
      "listen": [":80"],
      "routes": []
    }
  }
}
JSON
		return 0
	fi

	if ! curl -fsS http://127.0.0.1:2019/config/apps/http/servers >/dev/null 2>&1; then
		cat <<'JSON' | curl -fsS -X PUT http://127.0.0.1:2019/config/apps/http/servers -H 'Content-Type: application/json' --data-binary @-
{
  "srv0": {
    "listen": [":80"],
    "routes": []
  }
}
JSON
		return 0
	fi

	cat <<'JSON' | curl -fsS -X PUT http://127.0.0.1:2019/config/apps/http/servers/srv0 -H 'Content-Type: application/json' --data-binary @-
{
  "listen": [":80"],
  "routes": []
}
JSON
}

if systemctl is-active --quiet caddy-api 2>/dev/null && curl -fsS http://127.0.0.1:2019/config/ >/dev/null 2>&1; then
	ensure_srv0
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
		echo "unsupported operating system for Caddy install: $ID" >&2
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
		echo "sudo is required for Caddy install" >&2
		exit 1
	fi
	if ! sudo -n true >/dev/null 2>&1; then
		echo "passwordless sudo is required for Caddy install" >&2
		exit 1
	fi
fi

$SUDO apt-get update
$SUDO apt-get install -y debian-keyring debian-archive-keyring apt-transport-https curl gpg

curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | $SUDO gpg --dearmor --yes -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | $SUDO tee /etc/apt/sources.list.d/caddy-stable.list >/dev/null

$SUDO chmod o+r /usr/share/keyrings/caddy-stable-archive-keyring.gpg
$SUDO chmod o+r /etc/apt/sources.list.d/caddy-stable.list

$SUDO apt-get update
$SUDO apt-get install -y caddy

if ! $SUDO systemctl disable --now caddy >/dev/null 2>&1; then
	echo "warning: could not disable caddy service" >&2
fi

$SUDO systemctl enable caddy-api
if ! $SUDO systemctl restart caddy-api; then
	echo "warning: caddy-api restart failed; verifying service state" >&2
fi

curl -fsS http://127.0.0.1:2019/config/ >/dev/null

ensure_srv0
`

	_, err := c.runner.Run(ctx, "caddy ensure installed", script)
	return err
}
