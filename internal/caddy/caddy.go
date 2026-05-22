package caddy

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/run"
)

type Caddy struct {
	runner run.Runner
}

const adminURL = "http://127.0.0.1:2019"

func routeID(name string) string {
	return "cadock-route-" + name
}

type RouteSpec struct {
	Name          string
	Domains       []string
	Upstreams     []string
	LoadBalancing config.LoadBalancing
	Healthcheck   config.Healthcheck
}

func normalizeDomains(domains []string) []string {
	seen := map[string]struct{}{}
	normalized := make([]string, 0, len(domains))
	for _, domain := range domains {
		domain = strings.ToLower(strings.TrimSpace(domain))
		if domain == "" {
			continue
		}
		if _, ok := seen[domain]; ok {
			continue
		}
		seen[domain] = struct{}{}
		normalized = append(normalized, domain)
	}
	return normalized
}

func routeName(spec RouteSpec) string {
	if spec.Name != "" {
		return spec.Name
	}
	sum := sha256.Sum256([]byte(strings.Join(normalizeDomains(spec.Domains), ",") + "\x00" + strings.Join(spec.Upstreams, ",")))
	return hex.EncodeToString(sum[:])[:12]
}

func New(runner run.Runner) Caddy {
	return Caddy{runner: runner}
}

func (c Caddy) run(ctx context.Context, label string, script string) error {
	_, err := c.runner.Run(ctx, label, script)
	return err
}

func (c Caddy) postJSON(ctx context.Context, label string, url string, body []byte) error {
	script := fmt.Sprintf("printf '%%s' %s | curl -fsS -o /dev/null -X POST %s -H 'Content-Type: application/json' --data-binary @-", run.ShellQuote(string(body)), run.ShellQuote(url))
	return c.run(ctx, label, script)
}

func (c Caddy) EnsureRoute(ctx context.Context, spec *RouteSpec) error {
	spec.Domains = normalizeDomains(spec.Domains)
	if len(spec.Domains) == 0 {
		return fmt.Errorf("domains are required")
	}
	if len(spec.Upstreams) == 0 {
		return fmt.Errorf("upstreams are required")
	}
	spec.LoadBalancing.Normalize()
	upstreamBodies := make([]map[string]string, 0, len(spec.Upstreams))
	for _, upstream := range spec.Upstreams {
		upstreamBodies = append(upstreamBodies, map[string]string{"dial": upstream})
	}
	handle := map[string]any{
		"handler":   "reverse_proxy",
		"upstreams": upstreamBodies,
	}
	lb := map[string]any{
		"selection_policy": map[string]any{"policy": spec.LoadBalancing.Policy},
	}
	if spec.LoadBalancing.Retries > 0 {
		lb["retries"] = spec.LoadBalancing.Retries
	}
	if spec.LoadBalancing.TryDuration != "" {
		lb["try_duration"] = spec.LoadBalancing.TryDuration
	}
	if spec.LoadBalancing.TryInterval != "" {
		lb["try_interval"] = spec.LoadBalancing.TryInterval
	}
	handle["load_balancing"] = lb
	if spec.Healthcheck.Path != "" {
		handle["health_checks"] = map[string]any{
			"active": map[string]any{
				"uri":           spec.Healthcheck.Path,
				"interval":      spec.Healthcheck.Interval,
				"timeout":       spec.Healthcheck.Timeout,
				"method":        "GET",
				"expect_status": 200,
			},
		}
	}
	body, err := json.Marshal(map[string]any{
		"@id": routeID(routeName(*spec)),
		"match": []map[string]any{
			{"host": spec.Domains},
		},
		"handle": []map[string]any{
			handle,
		},
	})
	if err != nil {
		return err
	}
	deleteURL := adminURL + "/id/" + routeID(routeName(*spec))
	if err := c.run(ctx, "caddy remove route", fmt.Sprintf("curl -fsS -X DELETE %s >/dev/null 2>&1 || true", run.ShellQuote(deleteURL))); err != nil {
		return err
	}
	return c.postJSON(ctx, "caddy ensure route", adminURL+"/config/apps/http/servers/srv0/routes", body)
}

func (c Caddy) OnDemandTLS(ctx context.Context, ask string) error {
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
		}
	}
	body, err := json.Marshal(map[string]any{
		"automation": automation,
	})
	if err != nil {
		return err
	}
	return c.postJSON(ctx, "caddy configure on-demand tls", adminURL+"/config/apps/tls", body)
}

func (c Caddy) HasRoutes(ctx context.Context) (bool, error) {
	res, err := c.runner.Run(ctx, "caddy list routes", "curl -fsS "+run.ShellQuote(adminURL+"/config/apps/http/servers/srv0/routes"))
	if err != nil {
		return false, err
	}

	var routes []json.RawMessage
	if err := json.Unmarshal([]byte(res.Stdout), &routes); err != nil {
		return false, err
	}

	return len(routes) > 0, nil
}

func (c Caddy) DeleteRoute(ctx context.Context, spec RouteSpec) error {
	url := adminURL + "/id/" + routeID(routeName(spec))
	return c.run(ctx, "caddy delete route", fmt.Sprintf("curl -fsS -X DELETE %s >/dev/null 2>&1 || true", run.ShellQuote(url)))
}
