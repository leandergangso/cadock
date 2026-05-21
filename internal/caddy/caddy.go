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

func RouteID(project string, service string) string {
	return "cadock-" + project + "-" + service + "-route"
}

type RouteSpec struct {
	RouteID   string
	Domains   []string
	Upstreams []string
}

func New(runner run.Runner) Caddy {
	return Caddy{runner: runner}
}

func (c Caddy) EnsureRoute(ctx context.Context, spec RouteSpec) error {
	upstreams := spec.Upstreams
	if len(upstreams) == 0 {
		return fmt.Errorf("upstreams are required")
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
				"handler":   "reverse_proxy",
				"upstreams": upstreamBodies,
			},
		},
	})
	if err != nil {
		return err
	}
	idURL := adminURL + "/id/" + spec.RouteID
	serverName, err := c.ResolveHTTPServerName(ctx)
	if err != nil {
		return err
	}
	routesURL := adminURL + "/config/apps/http/servers/" + serverName + "/routes"
	payload := run.ShellQuote(string(body))
	script := fmt.Sprintf(`
curl -fsS -X DELETE %s >/dev/null 2>&1 || true
printf '%%s' %s | curl -fsS -o /dev/null -X POST %s -H 'Content-Type: application/json' --data-binary @-
`, run.ShellQuote(idURL), payload, run.ShellQuote(routesURL))
	_, err = c.runner.Run(ctx, "caddy ensure route", script)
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
	script := fmt.Sprintf("printf '%%s' %s | curl -fsS -o /dev/null -X POST %s -H 'Content-Type: application/json' --data-binary @-", run.ShellQuote(string(body)), run.ShellQuote(adminURL+"/config/apps/tls"))
	_, err = c.runner.Run(ctx, "caddy configure on-demand tls", script)
	return err
}

func (c Caddy) HasRoutes(ctx context.Context) (bool, error) {
	serverName, err := c.ResolveHTTPServerName(ctx)
	if err != nil {
		return false, err
	}
	script := "curl -fsS " + run.ShellQuote(adminURL+"/config/apps/http/servers/"+serverName+"/routes")
	res, err := c.runner.RunSilent(ctx, "caddy list routes", script)
	if err != nil {
		return false, err
	}

	var routes []json.RawMessage
	if err := json.Unmarshal([]byte(res.Stdout), &routes); err != nil {
		return false, err
	}

	return len(routes) > 0, nil
}

func (c Caddy) ConfigureHTTPSRedirect(ctx context.Context, enabled bool) error {
	body := []byte(`{}`)
	if !enabled {
		body = []byte(`{"disable_redirects":true}`)
	}
	serverName, err := c.ResolveHTTPServerName(ctx)
	if err != nil {
		return err
	}
	script := fmt.Sprintf("printf '%%s' %s | curl -fsS -o /dev/null -X POST %s -H 'Content-Type: application/json' --data-binary @-", run.ShellQuote(string(body)), run.ShellQuote(adminURL+"/config/apps/http/servers/"+serverName+"/automatic_https"))
	_, err = c.runner.Run(ctx, "caddy configure https redirect", script)
	return err
}

func (c Caddy) DeleteRoute(ctx context.Context, routeID string) error {
	url := adminURL + "/id/" + routeID
	script := fmt.Sprintf("curl -fsS -X DELETE %s >/dev/null 2>&1 || true", run.ShellQuote(url))
	_, err := c.runner.Run(ctx, "caddy delete route", script)
	return err
}

func (c Caddy) ResolveHTTPServerName(ctx context.Context) (string, error) {
	script := "curl -fsS " + run.ShellQuote(adminURL+"/config/apps/http/servers")
	res, err := c.runner.RunSilent(ctx, "caddy list http servers", script)
	if err != nil {
		return "", err
	}

	servers := map[string]json.RawMessage{}
	if err := json.Unmarshal([]byte(res.Stdout), &servers); err != nil {
		return "", err
	}

	if len(servers) != 1 {
		names := make([]string, 0, len(servers))
		for name := range servers {
			names = append(names, name)
		}
		sort.Strings(names)
		if len(names) == 0 {
			return "", fmt.Errorf("no caddy http servers found")
		}
		return "", fmt.Errorf("multiple caddy http servers found: %s", strings.Join(names, ", "))
	}

	for name := range servers {
		return name, nil
	}

	return "", fmt.Errorf("could not resolve caddy http server")
}
