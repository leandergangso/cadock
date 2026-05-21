package caddy

import "context"

func (c Caddy) EnsureInstalled(ctx context.Context) error {
	script := `
caddy_api_ready=0
if systemctl is-active --quiet caddy-api 2>/dev/null && curl -fsS http://127.0.0.1:2019/config/ >/dev/null 2>&1; then
	caddy_api_ready=1
	servers="$(curl -fsS http://127.0.0.1:2019/config/apps/http/servers 2>/dev/null || true)"
	if [ -n "$servers" ] && [ "$servers" != "{}" ]; then
		exit 0
	fi
fi

if [ "$caddy_api_ready" -ne 1 ]; then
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
fi

curl -fsS http://127.0.0.1:2019/config/ >/dev/null

servers="$(curl -fsS http://127.0.0.1:2019/config/apps/http/servers 2>/dev/null || true)"
if [ -z "$servers" ] || [ "$servers" = "{}" ]; then
	cat <<'JSON' | curl -fsS -X POST http://127.0.0.1:2019/load -H 'Content-Type: application/json' --data-binary @-
{
  "apps": {
    "http": {
      "servers": {
        "srv0": {
          "listen": [":80", ":443"],
          "routes": [],
          "tls_connection_policies": [{}],
          "automatic_https": {}
        }
      }
    },
    "tls": {
      "automation": {
        "policies": [{}]
      }
    }
  }
}
JSON
fi
`

	_, err := c.runner.Run(ctx, "caddy ensure installed", script)
	return err
}
