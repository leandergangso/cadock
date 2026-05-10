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
	// curl -sS --fail-with-body -X METHOD ...
	script := fmt.Sprintf("curl -fsS -X PUT %s -H 'Content-Type: application/json' --data-binary @-", url)
	script = run.PipePayload(body, script)
	_, err = c.runner.Run(ctx, script, opts...)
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
	_, err = c.runner.Run(ctx, script, opts...)
	return err
}

// Status verifies the Caddy Admin API is reachable.
func (c Caddy) Status(ctx context.Context, opts ...run.Option) error {
	url := c.AdminURL + "/config/"
	script := fmt.Sprintf("curl -fsS %s >/dev/null", url)
	_, err := c.runner.Run(ctx, script, opts...)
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
