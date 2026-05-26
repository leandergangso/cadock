package caddy

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/run"
)

type Caddy struct {
	runner run.Runner
}

const adminURL = "http://127.0.0.1:2019"

func New(runner run.Runner) Caddy {
	return Caddy{runner: runner}
}

func (c Caddy) EnsureRoute(ctx context.Context, name string, domains []string, upstreams []string, loadBalancing config.LoadBalancing, healthcheck config.Healthcheck) error {
	domains = normalizeDomains(domains)
	name = routeID(name)
	if len(domains) == 0 {
		return fmt.Errorf("domains are required")
	}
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
		"@id": name,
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
	err = c.deleteManagedRoutesForDomains(ctx, name, domains)
	if err != nil {
		return err
	}
	_, err = c.request(ctx, "caddy ensure route", "POST", adminURL+"/config/apps/http/servers/srv0/routes", body)
	return err
}

func (c Caddy) OnDemandTLS(ctx context.Context, ask string) error {
	hasTLSConfig, err := c.HasTLSConfig(ctx)
	if err != nil {
		return err
	}
	if hasTLSConfig {
		return fmt.Errorf("caddy tls automation already exists")
	}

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
	_, err = c.request(ctx, "caddy configure on-demand tls", "POST", adminURL+"/config/apps/tls", body)
	return err
}

func (c Caddy) HasTLSConfig(ctx context.Context) (bool, error) {
	res, err := c.request(ctx, "caddy read config", "GET", adminURL+"/config/", nil)
	if err != nil {
		return false, err
	}
	var cfg struct {
		Apps map[string]json.RawMessage `json:"apps"`
	}
	if err := json.Unmarshal([]byte(res.StdoutRaw), &cfg); err != nil {
		return false, err
	}
	_, ok := cfg.Apps["tls"]
	return ok, nil
}

func (c Caddy) OnDemandTLSAsk(ctx context.Context) (string, bool, error) {
	res, err := c.request(ctx, "caddy read config", "GET", adminURL+"/config/", nil)
	if err != nil {
		return "", false, err
	}

	var cfg struct {
		Apps struct {
			TLS struct {
				Automation struct {
					OnDemand struct {
						Ask string `json:"ask"`
					} `json:"on_demand"`
				} `json:"automation"`
			} `json:"tls"`
		} `json:"apps"`
	}
	if err := json.Unmarshal([]byte(res.StdoutRaw), &cfg); err != nil {
		return "", false, err
	}

	ask := cfg.Apps.TLS.Automation.OnDemand.Ask
	return ask, ask != "", nil
}

func (c Caddy) HasRoutes(ctx context.Context) (bool, error) {
	res, err := c.request(ctx, "caddy list routes", "GET", adminURL+"/config/apps/http/servers/srv0/routes", nil)
	if err != nil {
		return false, err
	}

	var routes []json.RawMessage
	if err := json.Unmarshal([]byte(res.StdoutRaw), &routes); err != nil {
		return false, err
	}

	return len(routes) > 0, nil
}

func (c Caddy) DeleteRoute(ctx context.Context, name string) error {
	managedRouteID := routeID(name)
	exists, err := c.hasRoute(ctx, managedRouteID)
	if err != nil || !exists {
		return err
	}
	_, err = c.request(ctx, "caddy delete route", "DELETE", adminURL+"/id/"+managedRouteID, nil)
	return err
}

func (c Caddy) request(ctx context.Context, label string, method string, url string, body []byte) (run.Result, error) {
	if method == "GET" {
		return c.runner.Run(ctx, label, run.ShellJoin([]string{"curl", "-fsS", url}))
	}

	curlArgs := []string{"curl", "-fsS", "-X", method, "-o", "/dev/null"}
	if len(body) > 0 {
		curlArgs = append(curlArgs, "-H", "Content-Type: application/json", "--data-binary", "@-")
	}
	curlArgs = append(curlArgs, url)
	if len(body) == 0 {
		return c.runner.Run(ctx, label, run.ShellJoin(curlArgs))
	}
	script := "printf '%s' " + run.ShellQuote(string(body)) + " | " + run.ShellJoin(curlArgs)
	return c.runner.Run(ctx, label, script)
}

func (c Caddy) hasRoute(ctx context.Context, routeID string) (bool, error) {
	res, err := c.request(ctx, "caddy list routes", "GET", adminURL+"/config/apps/http/servers/srv0/routes", nil)
	if err != nil {
		return false, err
	}

	var routes []map[string]any
	if err := json.Unmarshal([]byte(res.StdoutRaw), &routes); err != nil {
		return false, err
	}
	for _, route := range routes {
		if id, _ := route["@id"].(string); id == routeID {
			return true, nil
		}
	}
	return false, nil
}

func (c Caddy) deleteManagedRoutesForDomains(ctx context.Context, keepRouteID string, domains []string) error {
	res, err := c.request(ctx, "caddy list routes", "GET", adminURL+"/config/apps/http/servers/srv0/routes", nil)
	if err != nil {
		return err
	}

	var routes []struct {
		ID    string `json:"@id"`
		Match []struct {
			Host []string `json:"host"`
		} `json:"match"`
	}
	if err := json.Unmarshal([]byte(res.StdoutRaw), &routes); err != nil {
		return err
	}

	for _, route := range routes {
		if !strings.HasPrefix(route.ID, "cadock-route-") {
			continue
		}
		if route.ID != keepRouteID && !sameDomains(route.Match, domains) {
			continue
		}
		_, err = c.request(ctx, "caddy remove route", "DELETE", adminURL+"/id/"+route.ID, nil)
		if err != nil {
			return err
		}
	}
	return nil
}

func sameDomains(matches []struct {
	Host []string `json:"host"`
}, domains []string) bool {
	if len(matches) != 1 {
		return false
	}
	hosts := normalizeDomains(matches[0].Host)
	if len(hosts) != len(domains) {
		return false
	}
	for i := range hosts {
		if hosts[i] != domains[i] {
			return false
		}
	}
	return true
}

func routeID(name string) string {
	sum := sha256.Sum256([]byte(name))
	return "cadock-route-" + hex.EncodeToString(sum[:])[:12]
}

func normalizeDomains(domains []string) []string {
	seen := map[string]struct{}{}
	normalized := make([]string, 0, len(domains))
	for _, domain := range domains {
		domain = strings.ToLower(domain)
		if domain == "" {
			continue
		}
		if _, ok := seen[domain]; ok {
			continue
		}
		seen[domain] = struct{}{}
		normalized = append(normalized, domain)
	}
	sort.Strings(normalized)
	return normalized
}
