package caddy

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"sort"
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
	LoadBalancing *config.LoadBalancing
	Healthcheck   *config.Healthcheck
}

func RouteName(domains []string, upstreams []string, sshTarget string, sshPort int) string {
	data := strings.Join([]string{
		strings.Join(NormalizeDomains(domains), ","),
		strings.Join(upstreams, ","),
		sshTarget,
		fmt.Sprintf("%d", sshPort),
	}, "\x00")
	h := fnv.New128a()
	_, _ = h.Write([]byte(data))
	sum := h.Sum(nil)
	return fmt.Sprintf("%x", sum)[:12]
}

func NormalizeDomains(domains []string) []string {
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

func New(runner run.Runner) Caddy {
	return Caddy{runner: runner}
}

func (c Caddy) run(ctx context.Context, label string, script string) error {
	_, err := c.runner.Run(ctx, label, script)
	return err
}

func (c Caddy) httpServerName(ctx context.Context) (string, error) {
	script := "curl -fsS " + run.ShellQuote(adminURL+"/config/apps/http/servers")
	res, err := c.runner.Run(ctx, "caddy list http servers", script)
	if err != nil {
		return "", err
	}

	servers := map[string]json.RawMessage{}
	if err := json.Unmarshal([]byte(res.Stdout), &servers); err != nil {
		return "", err
	}
	if len(servers) != 1 {
		if len(servers) == 0 {
			return "", fmt.Errorf("no caddy http servers found")
		}
		names := make([]string, 0, len(servers))
		for name := range servers {
			names = append(names, name)
		}
		sort.Strings(names)
		return "", fmt.Errorf("multiple caddy http servers found: %s", strings.Join(names, ", "))
	}
	for name := range servers {
		return name, nil
	}
	return "", fmt.Errorf("could not resolve caddy http server")
}

func (c Caddy) httpServerPath(ctx context.Context, suffix string) (string, error) {
	name, err := c.httpServerName(ctx)
	if err != nil {
		return "", err
	}
	return adminURL + "/config/apps/http/servers/" + name + suffix, nil
}

func (c Caddy) postJSON(ctx context.Context, label string, url string, body []byte) error {
	script := fmt.Sprintf("printf '%%s' %s | curl -fsS -o /dev/null -X POST %s -H 'Content-Type: application/json' --data-binary @-", run.ShellQuote(string(body)), run.ShellQuote(url))
	return c.run(ctx, label, script)
}

func (c Caddy) EnsureRoute(ctx context.Context, spec RouteSpec) error {
	if spec.Name == "" {
		return fmt.Errorf("route name is required")
	}
	spec.Domains = NormalizeDomains(spec.Domains)
	if len(spec.Domains) == 0 {
		return fmt.Errorf("domains are required")
	}
	upstreams := spec.Upstreams
	if len(upstreams) == 0 {
		return fmt.Errorf("upstreams are required")
	}
	upstreamBodies := make([]map[string]string, 0, len(upstreams))
	for _, upstream := range upstreams {
		upstreamBodies = append(upstreamBodies, map[string]string{"dial": upstream})
	}
	handle := map[string]any{
		"handler":   "reverse_proxy",
		"upstreams": upstreamBodies,
	}
	if spec.LoadBalancing != nil {
		lb := map[string]any{}
		if spec.LoadBalancing.Policy != "" {
			lb["selection_policy"] = map[string]any{"policy": spec.LoadBalancing.Policy}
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
		if len(lb) > 0 {
			handle["load_balancing"] = lb
		}
	}
	if spec.Healthcheck != nil {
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
		"@id": routeID(spec.Name),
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
	idURL := adminURL + "/id/" + routeID(spec.Name)
	routesURL, err := c.httpServerPath(ctx, "/routes")
	if err != nil {
		return err
	}
	script := fmt.Sprintf("curl -fsS -X DELETE %s >/dev/null 2>&1 || true", run.ShellQuote(idURL))
	if err := c.run(ctx, "caddy remove route", script); err != nil {
		return err
	}
	return c.postJSON(ctx, "caddy ensure route", routesURL, body)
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
	routesURL, err := c.httpServerPath(ctx, "/routes")
	if err != nil {
		return false, err
	}
	script := "curl -fsS " + run.ShellQuote(routesURL)
	res, err := c.runner.Run(ctx, "caddy list routes", script)
	if err != nil {
		return false, err
	}

	var routes []json.RawMessage
	if err := json.Unmarshal([]byte(res.Stdout), &routes); err != nil {
		return false, err
	}

	return len(routes) > 0, nil
}

func (c Caddy) DeleteRoute(ctx context.Context, name string) error {
	url := adminURL + "/id/" + routeID(name)
	script := fmt.Sprintf("curl -fsS -X DELETE %s >/dev/null 2>&1 || true", run.ShellQuote(url))
	return c.run(ctx, "caddy delete route", script)
}
