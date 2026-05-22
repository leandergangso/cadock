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

func routeName(domains []string, upstreams []string) string {
	sum := sha256.Sum256([]byte(strings.Join(normalizeDomains(domains), ",") + "\x00" + strings.Join(upstreams, ",")))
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

func (c Caddy) EnsureRoute(ctx context.Context, domains []string, upstreams []string, loadBalancing config.LoadBalancing, healthcheck config.Healthcheck) error {
	domains = normalizeDomains(domains)
	if len(domains) == 0 {
		return fmt.Errorf("domains are required")
	}
	if len(upstreams) == 0 {
		return fmt.Errorf("upstreams are required")
	}
	loadBalancing.Normalize()
	upstreamBodies := make([]map[string]string, 0, len(upstreams))
	for _, upstream := range upstreams {
		upstreamBodies = append(upstreamBodies, map[string]string{"dial": upstream})
	}
	handle := map[string]any{
		"handler":   "reverse_proxy",
		"upstreams": upstreamBodies,
	}
	lb := map[string]any{
		"selection_policy": map[string]any{"policy": loadBalancing.Policy},
	}
	if loadBalancing.Retries > 0 {
		lb["retries"] = loadBalancing.Retries
	}
	if loadBalancing.TryDuration != "" {
		lb["try_duration"] = loadBalancing.TryDuration
	}
	if loadBalancing.TryInterval != "" {
		lb["try_interval"] = loadBalancing.TryInterval
	}
	handle["load_balancing"] = lb
	if healthcheck.Path != "" {
		handle["health_checks"] = map[string]any{
			"active": map[string]any{
				"uri":           healthcheck.Path,
				"interval":      healthcheck.Interval,
				"timeout":       healthcheck.Timeout,
				"method":        "GET",
				"expect_status": 200,
			},
		}
	}
	body, err := json.Marshal(map[string]any{
		"@id": routeID(routeName(domains, upstreams)),
		"match": []map[string]any{
			{"host": domains},
		},
		"handle": []map[string]any{
			handle,
		},
	})
	if err != nil {
		return err
	}
	deleteURL := adminURL + "/id/" + routeID(routeName(domains, upstreams))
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

func (c Caddy) DeleteRoute(ctx context.Context, domains []string, upstreams []string) error {
	url := adminURL + "/id/" + routeID(routeName(domains, upstreams))
	return c.run(ctx, "caddy delete route", fmt.Sprintf("curl -fsS -X DELETE %s >/dev/null 2>&1 || true", run.ShellQuote(url)))
}
