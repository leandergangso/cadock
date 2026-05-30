package caddy

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/leandergangso/cadock/internal/ui"
)

func (c Caddy) CheckReady(ctx context.Context) error {
	script := `
if systemctl is-active --quiet caddy; then
	echo "caddy service is active; run bootstrap to switch to caddy-api service" >&2
	exit 1
fi
if ! systemctl is-active --quiet caddy-api; then
	echo "caddy-api is not active; run bootstrap first" >&2
	exit 1
fi
`
	if _, err := c.runner.Run(ctx, "caddy check service", script); err != nil {
		return err
	}

	if _, err := c.runner.Run(ctx, "caddy check admin api", fmt.Sprintf("curl -fsS -o /dev/null %s", configPath)); err != nil {
		return err
	}

	status, err := c.status(ctx, cadockServerPath)
	if err != nil {
		return err
	}
	if status != "200" {
		return fmt.Errorf("caddy admin API is reachable but cadock server is not configured")
	}

	return nil
}

func (c Caddy) EnsureInstalled(ctx context.Context) error {
	preexisting, err := c.hasCaddyBinary(ctx)
	if err != nil {
		return err
	}

	if preexisting {
		running, err := c.hasRunningAPI(ctx)
		if err != nil {
			return err
		}
		if running {
			status, err := c.status(ctx, cadockServerPath)
			if err != nil {
				return err
			}
			if status == "200" {
				return nil
			}

			ok, err := ui.Confirm(ctx, "Caddy is already running. Load the Cadock-managed configuration and preserve the existing config?")
			if err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("caddy configuration does not include cadock server")
			}
		}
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

	_, err = c.runner.Run(ctx, "caddy ensure installed", script)
	if err != nil {
		return err
	}

	if preexisting {
		return c.ensureExistingCadockServer(ctx)
	}
	return c.loadInitialConfig(ctx)
}

func (c Caddy) hasCaddyBinary(ctx context.Context) (bool, error) {
	res, err := c.runner.Run(ctx, "check caddy binary", "command -v caddy >/dev/null 2>&1 && echo yes || echo no")
	if err != nil {
		return false, err
	}
	return res.StdoutText() == "yes", nil
}

func (c Caddy) hasRunningAPI(ctx context.Context) (bool, error) {
	status, err := c.status(ctx, configPath)
	if err != nil {
		return false, nil
	}
	return status != "", nil
}

func (c Caddy) ensureExistingCadockServer(ctx context.Context) error {
	status, err := c.status(ctx, cadockServerPath)
	if err != nil {
		return err
	}
	if status == "200" {
		return nil
	}

	ok, err := ui.Confirm(ctx, "Caddy is already running. Load the Cadock-managed configuration and preserve the existing config?")
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("caddy configuration does not include cadock server")
	}

	status, err = c.status(ctx, configPath)
	if err != nil {
		return err
	}
	if status != "200" {
		return c.loadInitialConfig(ctx)
	}

	cfg, err := c.readConfig(ctx)
	if err != nil {
		return err
	}
	ensureCadockServer(cfg)
	return c.loadConfig(ctx, cfg)
}

func (c Caddy) loadInitialConfig(ctx context.Context) error {
	cfg := object{}
	ensureCadockServer(cfg)
	return c.loadConfig(ctx, cfg)
}

func (c Caddy) readConfig(ctx context.Context) (object, error) {
	res, err := c.request(ctx, "caddy read config", "GET", configPath, nil)
	if err != nil {
		return nil, err
	}
	var cfg object
	if err := json.Unmarshal([]byte(res.StdoutRaw), &cfg); err != nil {
		return nil, err
	}
	if cfg == nil {
		cfg = object{}
	}
	return cfg, nil
}

func (c Caddy) loadConfig(ctx context.Context, cfg object) error {
	if cfg == nil {
		cfg = object{}
	}
	body, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	_, err = c.request(ctx, "caddy load config", "POST", loadPath, body)
	return err
}

func ensureCadockServer(cfg object) {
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
}
