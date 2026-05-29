package caddy

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/leandergangso/cadock/internal/ui"
)

func (c Caddy) EnsureInstalled(ctx context.Context) error {
	if _, err := c.request(ctx, "caddy read config", "GET", configPath, nil); err == nil {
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

apt-get update -y
apt-get install -y debian-keyring debian-archive-keyring apt-transport-https curl gpg

curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | gpg --dearmor --yes -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | tee /etc/apt/sources.list.d/caddy-stable.list >/dev/null

chmod o+r /usr/share/keyrings/caddy-stable-archive-keyring.gpg
chmod o+r /etc/apt/sources.list.d/caddy-stable.list

apt-get update -y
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

func (c Caddy) bootstrapConfig(ctx context.Context) error {
	configExists, err := c.exists(ctx, configPath)
	if err != nil {
		return err
	}
	if !configExists {
		return c.loadConfig(ctx, nil)
	}

	if _, err := c.runner.Run(ctx, "caddy check service", "systemctl is-active --quiet caddy"); err == nil {
		ok, err := ui.Confirm(ctx, "Caddy is already running. Overwrite it with the Cadock-managed configuration?")
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("caddy configuration already exists")
		}
	}

	return c.loadConfig(ctx, nil)
}

func (c Caddy) loadConfig(ctx context.Context, cfg object) error {
	if cfg == nil {
		cfg = object{}
	}

	apps, _ := cfg["apps"].(object)
	httpApp, _ := apps["http"].(object)
	servers, _ := httpApp["servers"].(object)
	if apps == nil {
		apps = object{}
		cfg["apps"] = apps
	}
	if httpApp == nil {
		httpApp = object{}
		apps["http"] = httpApp
	}
	if servers == nil {
		servers = object{}
		httpApp["servers"] = servers
	}

	servers["cadock"] = object{
		"listen": []any{":443"},
		"routes": []any{},
	}

	body, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	_, err = c.request(ctx, "caddy load config", "POST", loadPath, body)
	return err
}
