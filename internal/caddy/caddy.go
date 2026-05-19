package caddy

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/leandergangso/cadock/internal/run"
)

type Caddy struct {
	runner   run.Runner
	AdminURL string
}

type RouteSpec struct {
	RouteID  string
	ProxyID  string
	Domains  []string
	Upstream string
}

func New(runner run.Runner) Caddy {
	return Caddy{
		runner:   runner,
		AdminURL: "http://127.0.0.1:2019", // NOTE: should i allow custom adminURL or just only support the default is used?
	}
}

func RouteID(project string, service string) string {
	return "cadock-" + project + "-" + service + "-route"
}

func ProxyID(project string, service string) string {
	return "cadock-" + project + "-" + service + "-proxy"
}

func (c Caddy) EnsureRoute(ctx context.Context, spec RouteSpec) error {
	body, err := json.Marshal(c.routeJSON(spec))
	if err != nil {
		return err
	}
	idURL := c.AdminURL + "/id/" + spec.RouteID
	routesURL := c.AdminURL + "/config/apps/http/servers/srv0/routes"
	script := fmt.Sprintf(`
body="$(cat)"
if curl -fsS %s >/dev/null 2>&1; then
	printf '%%s' "$body" | curl -fsS -X PUT %s -H 'Content-Type: application/json' --data-binary @-
else
	printf '%%s' "$body" | curl -fsS -X POST %s -H 'Content-Type: application/json' --data-binary @-
fi
`, shellQuote(idURL), shellQuote(idURL), shellQuote(routesURL))
	script = run.PipePayload(body, script)
	_, err = c.runner.Run(ctx, "caddy ensure route", script)
	return err
}

func (c Caddy) PatchUpstream(ctx context.Context, proxyID string, upstream string) error {
	body, err := json.Marshal([]map[string]string{{"dial": upstream}})
	if err != nil {
		return err
	}
	url := c.AdminURL + "/id/" + proxyID + "/upstreams"
	script := fmt.Sprintf("curl -fsS -X PATCH %s -H 'Content-Type: application/json' --data-binary @-", shellQuote(url))
	script = run.PipePayload(body, script)
	_, err = c.runner.Run(ctx, "caddy patch upstream", script)
	return err
}

func (c Caddy) CurrentUpstream(ctx context.Context, proxyID string) (string, error) {
	url := c.AdminURL + "/id/" + proxyID + "/upstreams/0/dial"
	script := fmt.Sprintf("curl -fsS %s", shellQuote(url))
	res, err := c.runner.Run(ctx, "caddy current upstream", script)
	if err != nil {
		return "", err
	}
	return strings.Trim(strings.TrimSpace(res.Stdout), `"`), nil
}

func (c Caddy) Config(ctx context.Context) (string, error) {
	url := c.AdminURL + "/config/"
	script := fmt.Sprintf("curl -fsS %s", shellQuote(url))
	res, err := c.runner.Run(ctx, "caddy config", script)
	return res.Stdout, err
}

func (c Caddy) Routes(ctx context.Context) (string, error) {
	url := c.AdminURL + "/config/apps/http/servers/srv0/routes"
	script := fmt.Sprintf("curl -fsS %s", shellQuote(url))
	res, err := c.runner.Run(ctx, "caddy routes", script)
	return res.Stdout, err
}

func (c Caddy) Status(ctx context.Context) error {
	url := c.AdminURL + "/config/"
	script := fmt.Sprintf("curl -fsS %s >/dev/null", shellQuote(url))
	_, err := c.runner.Run(ctx, "caddy status", script)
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

func (c Caddy) EnsureInstalled(ctx context.Context) error {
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

	_, err := c.runner.Run(ctx, "caddy ensure installed", script)
	return err
}

func shellQuote(value string) string {
	if value == "" {
		return "''"
	}
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}
