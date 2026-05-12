package caddy

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/leandergangso/cadock/internal/run"
)

// Caddy wraps the local Caddy Admin API on a host.
type Caddy struct {
	runner   run.Runner
	AdminURL string
}

// RouteSpec describes a Caddy route managed by Cadock.
type RouteSpec struct {
	RouteID  string
	ProxyID  string
	Domains  []string
	Upstream string
}

// New creates a Caddy wrapper.
func New(runner run.Runner) Caddy {
	return Caddy{
		runner:   runner,
		AdminURL: "http://127.0.0.1:2019",
	}
}

// RouteID returns the deterministic route id for a service.
func RouteID(project string, service string) string {
	return "cadock-" + project + "-" + service + "-route"
}

// ProxyID returns the deterministic reverse proxy id for a service.
func ProxyID(project string, service string) string {
	return "cadock-" + project + "-" + service + "-proxy"
}

// EnsureRoute upserts a Cadock-owned route.
func (c Caddy) EnsureRoute(ctx context.Context, spec RouteSpec, opts ...run.Option) error {
	body, err := json.Marshal(c.routeJSON(spec))
	if err != nil {
		return err
	}
	url := c.AdminURL + "/id/" + spec.RouteID
	// NOTE: curl -sS --fail-with-body -X METHOD ...
	script := fmt.Sprintf("curl -fsS -X PUT %s -H 'Content-Type: application/json' --data-binary @-", url)
	script = run.PipePayload(body, script)
	_, err = c.runner.Run(ctx, "caddy ensure route", script, opts...)
	return err
}

// PatchUpstream changes the upstreams of a reverse_proxy handler by @id.
func (c Caddy) PatchUpstream(ctx context.Context, proxyID string, upstream string, opts ...run.Option) error {
	body, err := json.Marshal([]map[string]string{{"dial": upstream}})
	if err != nil {
		return err
	}
	url := c.AdminURL + "/id/" + proxyID + "/upstreams"
	script := fmt.Sprintf("curl -fsS -X PATCH %s -H 'Content-Type: application/json' --data-binary @-", url)
	script = run.PipePayload(body, script)
	_, err = c.runner.Run(ctx, "caddy patch upstream", script, opts...)
	return err
}

// Status verifies the Caddy Admin API is reachable.
func (c Caddy) Status(ctx context.Context, opts ...run.Option) error {
	url := c.AdminURL + "/config/"
	script := fmt.Sprintf("curl -fsS %s >/dev/null", url)
	_, err := c.runner.Run(ctx, "caddy status", script, opts...)
	return err
}

func (c Caddy) routeJSON(spec RouteSpec) map[string]any {
	return map[string]any{
		"@id": spec.RouteID,
		"match": []map[string]any{
			{"host": spec.Domains},
		},
		"handle": []map[string]any{
			{
				"@id":     spec.ProxyID,
				"handler": "reverse_proxy",
				"upstreams": []map[string]string{
					{"dial": spec.Upstream},
				},
			},
		},
	}
}

func (c Caddy) EnsureInstalled(ctx context.Context, opts ...run.Option) error {
	script := `
if command -v caddy >/dev/null 2>&1 && caddy version >/dev/null 2>&1; then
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

$SUDO apt-get update
$SUDO apt install -y debian-keyring debian-archive-keyring apt-transport-https curl

curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | $SUDO gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | $SUDO tee /etc/apt/sources.list.d/caddy-stable.list >/dev/null

$SUDO chmod o+r /usr/share/keyrings/caddy-stable-archive-keyring.gpg
$SUDO chmod o+r /etc/apt/sources.list.d/caddy-stable.list

$SUDO apt-get update
$SUDO apt-get install -y caddy

$SUDO systemctl disable --now caddy >/dev/null 2>&1 || true
$SUDO systemctl enable caddy-api
$SUDO systemctl restart caddy-api

caddy version >/dev/null
curl -fsS http://127.0.0.1:2019/config/ >/dev/null
`

	_, err := c.runner.Run(ctx, "caddy ensure installed", script, opts...)
	return err
}
