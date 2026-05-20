package caddy

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/leandergangso/cadock/internal/run"
)

type Caddy struct {
	runner run.Runner
}

const adminURL = "http://127.0.0.1:2019"

type RouteSpec struct {
	RouteID   string
	ProxyID   string
	Domains   []string
	Upstreams []string
}

func New(runner run.Runner) Caddy {
	return Caddy{runner: runner}
}

func (c Caddy) EnsureRoute(ctx context.Context, spec RouteSpec) error {
	upstreams := spec.Upstreams
	if len(upstreams) == 0 {
		upstreams = []string{"127.0.0.1:1"}
	}
	upstreamBodies := make([]map[string]string, 0, len(upstreams))
	for _, upstream := range upstreams {
		upstreamBodies = append(upstreamBodies, map[string]string{"dial": upstream})
	}
	body, err := json.Marshal(map[string]any{
		"@id": spec.RouteID,
		"match": []map[string]any{
			{"host": spec.Domains},
		},
		"handle": []map[string]any{
			{
				"@id":       spec.ProxyID,
				"handler":   "reverse_proxy",
				"upstreams": upstreamBodies,
			},
		},
	})
	if err != nil {
		return err
	}
	idURL := adminURL + "/id/" + spec.RouteID
	serverName, err := c.HTTPServerName(ctx)
	if err != nil {
		return err
	}
	routesURL := adminURL + "/config/apps/http/servers/" + serverName + "/routes"
	script := fmt.Sprintf(`
if curl -fsS %s >/dev/null 2>&1; then
	printf '%%s' "$body" | curl -fsS -o /dev/null -X PUT %s -H 'Content-Type: application/json' --data-binary @-
else
	printf '%%s' "$body" | curl -fsS -o /dev/null -X POST %s -H 'Content-Type: application/json' --data-binary @-
fi
`, run.ShellQuote(idURL), run.ShellQuote(idURL), run.ShellQuote(routesURL))
	script = run.PipePayload(body, script)
	_, err = c.runner.Run(ctx, "caddy ensure route", script)
	return err
}

func (c Caddy) PatchUpstream(ctx context.Context, proxyID string, upstream string) error {
	return c.PatchUpstreams(ctx, proxyID, []string{upstream})
}

func (c Caddy) PatchUpstreams(ctx context.Context, proxyID string, upstreams []string) error {
	body := make([]map[string]string, 0, len(upstreams))
	for _, upstream := range upstreams {
		body = append(body, map[string]string{"dial": upstream})
	}
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	url := adminURL + "/id/" + proxyID + "/upstreams"
	script := fmt.Sprintf("curl -fsS -o /dev/null -X PATCH %s -H 'Content-Type: application/json' --data-binary @-", run.ShellQuote(url))
	script = run.PipePayload(data, script)
	_, err = c.runner.Run(ctx, "caddy patch upstream", script)
	return err
}

func (c Caddy) ConfigureOnDemandTLS(ctx context.Context, ask string) error {
	policies := []map[string]any{{}}
	automation := map[string]any{
		"policies": policies,
	}
	if ask != "" {
		automation["on_demand"] = map[string]string{
			"ask": ask,
		}
		automation["policies"] = []map[string]any{
			{"on_demand": true},
			{},
		}
	}
	body, err := json.Marshal(map[string]any{
		"automation": automation,
	})
	if err != nil {
		return err
	}
	script := fmt.Sprintf("curl -fsS -o /dev/null -X PUT %s -H 'Content-Type: application/json' --data-binary @-", run.ShellQuote(adminURL+"/config/apps/tls"))
	script = run.PipePayload(body, script)
	_, err = c.runner.Run(ctx, "caddy configure on-demand tls", script)
	return err
}

func (c Caddy) ConfigureHTTPSRedirect(ctx context.Context, enabled bool) error {
	body := []byte(`{}`)
	if !enabled {
		body = []byte(`{"disable_redirects":true}`)
	}
	serverName, err := c.HTTPServerName(ctx)
	if err != nil {
		return err
	}
	script := fmt.Sprintf("curl -fsS -o /dev/null -X PUT %s -H 'Content-Type: application/json' --data-binary @-", run.ShellQuote(adminURL+"/config/apps/http/servers/"+serverName+"/automatic_https"))
	script = run.PipePayload(body, script)
	_, err = c.runner.Run(ctx, "caddy configure https redirect", script)
	return err
}

func (c Caddy) DeleteRoute(ctx context.Context, routeID string) error {
	url := adminURL + "/id/" + routeID
	script := fmt.Sprintf("curl -fsS -X DELETE %s >/dev/null 2>&1 || true", run.ShellQuote(url))
	_, err := c.runner.Run(ctx, "caddy delete route", script)
	return err
}

func (c Caddy) HTTPServerName(ctx context.Context) (string, error) {
	script := "curl -fsS " + run.ShellQuote(adminURL+"/config/apps/http/servers")
	res, err := c.runner.Run(ctx, "caddy list http servers", script, run.WithOutput(nil))
	if err != nil {
		return "", err
	}

	servers := map[string]json.RawMessage{}
	if err := json.Unmarshal([]byte(res.Stdout), &servers); err != nil {
		return "", err
	}

	if len(servers) == 0 {
		return "srv0", nil
	}
	if len(servers) > 1 {
		names := make([]string, 0, len(servers))
		for name := range servers {
			names = append(names, name)
		}
		sort.Strings(names)
		return "", fmt.Errorf("multiple caddy http servers found: %s", strings.Join(names, ", "))
	}
	if _, ok := servers["srv0"]; ok {
		return "srv0", nil
	}

	names := make([]string, 0, len(servers))
	for name := range servers {
		names = append(names, name)
	}
	sort.Strings(names)

	return names[0], nil
}
