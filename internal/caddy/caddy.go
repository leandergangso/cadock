package caddy

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/leandergangso/cadock/internal/run"
)

type Caddy struct {
	runner run.Runner
}

const adminURL = "http://127.0.0.1:2019"

type RouteSpec struct {
	RouteID  string
	ProxyID  string
	Domains  []string
	Upstream string
}

func New(runner run.Runner) Caddy {
	return Caddy{runner: runner}
}

func (c Caddy) EnsureRoute(ctx context.Context, spec RouteSpec) error {
	body, err := json.Marshal(c.routeJSON(spec))
	if err != nil {
		return err
	}
	idURL := adminURL + "/id/" + spec.RouteID
	routesURL := adminURL + "/config/apps/http/servers/srv0/routes"
	script := fmt.Sprintf(`
body="$(cat)"
if curl -fsS %s >/dev/null 2>&1; then
	printf '%%s' "$body" | curl -fsS -X PUT %s -H 'Content-Type: application/json' --data-binary @-
else
	printf '%%s' "$body" | curl -fsS -X POST %s -H 'Content-Type: application/json' --data-binary @-
fi
`, run.ShellQuote(idURL), run.ShellQuote(idURL), run.ShellQuote(routesURL))
	script = run.PipePayload(body, script)
	_, err = c.runner.Run(ctx, "caddy ensure route", script)
	return err
}

func (c Caddy) PatchUpstream(ctx context.Context, proxyID string, upstream string) error {
	body, err := json.Marshal([]map[string]string{{"dial": upstream}})
	if err != nil {
		return err
	}
	url := adminURL + "/id/" + proxyID + "/upstreams"
	script := fmt.Sprintf("curl -fsS -X PATCH %s -H 'Content-Type: application/json' --data-binary @-", run.ShellQuote(url))
	script = run.PipePayload(body, script)
	_, err = c.runner.Run(ctx, "caddy patch upstream", script)
	return err
}

func (c Caddy) DeleteRoute(ctx context.Context, routeID string) error {
	url := adminURL + "/id/" + routeID
	script := fmt.Sprintf("curl -fsS -X DELETE %s >/dev/null 2>&1 || true", run.ShellQuote(url))
	_, err := c.runner.Run(ctx, "caddy delete route", script)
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
