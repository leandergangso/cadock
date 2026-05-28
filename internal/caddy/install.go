package caddy

import (
	"context"
)

func (c Caddy) EnsureInstalled(ctx context.Context) error {
	if _, _, err := c.getConfig(ctx); err == nil {
		return c.bootstrapConfig(ctx)
	}

	script := `
if [ "$(id -u)" -ne 0 ]; then
	echo "root is required to install caddy" >&2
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
		echo "unsupported operating system for caddy install: $ID" >&2
		exit 1
		;;
esac

if ! command -v systemctl >/dev/null 2>&1; then
	echo "systemctl is required to install caddy" >&2
	exit 1
fi

	if command -v caddy >/dev/null 2>&1; then
		systemctl disable --now caddy >/dev/null 2>&1 || true
		systemctl enable caddy-api
		systemctl restart caddy-api
		if ! systemctl is-active --quiet caddy-api; then
			echo "caddy-api is not active after restart" >&2
			systemctl status caddy-api --no-pager --full >&2 || true
			exit 1
		fi
		exit 0
	fi

apt-get update
apt-get install -y debian-keyring debian-archive-keyring apt-transport-https curl gpg

curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | gpg --dearmor --yes -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | tee /etc/apt/sources.list.d/caddy-stable.list >/dev/null

chmod o+r /usr/share/keyrings/caddy-stable-archive-keyring.gpg
chmod o+r /etc/apt/sources.list.d/caddy-stable.list

apt-get update
apt-get install -y caddy

if ! systemctl disable --now caddy >/dev/null 2>&1; then
	echo "warning: could not disable caddy service" >&2
fi

systemctl enable caddy-api
if ! systemctl restart caddy-api; then
	echo "caddy-api failed to restart" >&2
	systemctl status caddy-api --no-pager --full >&2 || true
	exit 1
fi

if ! systemctl is-active --quiet caddy-api; then
	echo "caddy-api is not active after restart" >&2
	systemctl status caddy-api --no-pager --full >&2 || true
	exit 1
fi
`

	_, err := c.runner.Run(ctx, "caddy ensure installed", script)
	if err != nil {
		return err
	}

	return c.bootstrapConfig(ctx)
}
