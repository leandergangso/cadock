package caddy

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/leandergangso/cadock/internal/run"
)

// Client wraps the local Caddy Admin API on a runner host.
type Client struct {
	Runner   run.Runner
	AdminURL string
}

// New creates a Caddy client.
func New(runner run.Runner) Client {
	return Client{Runner: runner, AdminURL: "http://127.0.0.1:2019"}
}

// RouteSpec describes the Caddy route Cadock owns for a service.
type RouteSpec struct {
	Project  string
	Service  string
	Domains  []string
	Upstream string
}

// EnsureRoute ensures the service route exists with stable @id values.
func (client Client) EnsureRoute(ctx context.Context, spec RouteSpec) error {
	body, err := json.Marshal(routeJSON(spec))
	if err != nil {
		return err
	}

	script := fmt.Sprintf(`
if curl -fsS %s/id/%s >/dev/null 2>&1; then
  curl -fsS -X PATCH %s/id/%s -H 'Content-Type: application/json' --data-binary @-
else
  curl -fsS -X POST %s/config/apps/http/servers/srv0/routes -H 'Content-Type: application/json' --data-binary @-
fi
`, run.ShellQuote(client.AdminURL), run.ShellQuote(RouteID(spec.Project, spec.Service)), run.ShellQuote(client.AdminURL), run.ShellQuote(RouteID(spec.Project, spec.Service)), run.ShellQuote(client.AdminURL))

	_, err = client.Runner.Run(ctx, script, run.WithName("Ensure Caddy route"), run.WithStdin(body))
	return err
}

// PatchUpstream switches the reverse proxy upstream for a service.
func (client Client) PatchUpstream(ctx context.Context, project string, service string, upstream string) error {
	body, err := json.Marshal([]map[string]string{{"dial": upstream}})
	if err != nil {
		return err
	}

	id := ProxyID(project, service)
	script := fmt.Sprintf("curl -fsS -X PATCH %s/id/%s/upstreams -H 'Content-Type: application/json' --data-binary @-", run.ShellQuote(client.AdminURL), run.ShellQuote(id))

	_, err = client.Runner.Run(ctx, script, run.WithName("Switch Caddy upstream"), run.WithStdin(body))
	return err
}

// RemoveRoute removes a Cadock-owned route.
func (client Client) RemoveRoute(ctx context.Context, project string, service string) error {
	id := RouteID(project, service)
	script := fmt.Sprintf("curl -fsS -X DELETE %s/id/%s >/dev/null 2>&1 || true", run.ShellQuote(client.AdminURL), run.ShellQuote(id))
	_, err := client.Runner.Run(ctx, script, run.WithName("Remove Caddy route"))
	return err
}

func routeJSON(spec RouteSpec) map[string]any {
	return map[string]any{
		"@id": RouteID(spec.Project, spec.Service),
		"match": []map[string]any{
			{"host": spec.Domains},
		},
		"handle": []map[string]any{
			{
				"@id":     ProxyID(spec.Project, spec.Service),
				"handler": "reverse_proxy",
				"upstreams": []map[string]string{
					{"dial": spec.Upstream},
				},
			},
		},
	}
}
