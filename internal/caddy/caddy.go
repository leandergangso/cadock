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
	"github.com/leandergangso/cadock/internal/ui"
)

const adminURL = "http://127.0.0.1:2019"

type mapAny = map[string]any

type Caddy struct {
	runner run.Runner
}

func New(runner run.Runner) Caddy {
	return Caddy{runner: runner}
}

func (c Caddy) bootstrapConfig(ctx context.Context) error {
	cfg, exists, err := c.getConfig(ctx)
	if err != nil {
		return err
	}

	if !exists || len(cfg) == 0 {
		return c.loadConfig(ctx, cfg)
	}

	if hasHTTPServer(cfg, "cadock") {
		return nil
	}

	ok, err := ui.Confirm("Caddy already has configuration, but Cadock does not own its server yet. Take over the Caddy config for Cadock?")
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("caddy configuration exists without the cadock server; refusing to continue without takeover")
	}

	return c.loadConfig(ctx, cfg)
}

func (c Caddy) loadConfig(ctx context.Context, cfg mapAny) error {
	if cfg == nil {
		cfg = mapAny{}
	}

	apps, _ := cfg["apps"].(mapAny)
	if apps == nil {
		apps = mapAny{}
		cfg["apps"] = apps
	}

	httpApp, _ := apps["http"].(mapAny)
	if httpApp == nil {
		httpApp = mapAny{}
		apps["http"] = httpApp
	}

	servers, _ := httpApp["servers"].(mapAny)
	if servers == nil {
		servers = mapAny{}
		httpApp["servers"] = servers
	}

	servers["cadock"] = mapAny{
		"listen": []any{":443"},
		"routes": []any{},
	}

	body, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	_, err = c.request(ctx, "caddy load config", "POST", adminURL+"/load", body)
	return err
}

func (c Caddy) getConfig(ctx context.Context) (mapAny, bool, error) {
	res, err := c.request(ctx, "caddy read config", "GET", adminURL+"/config/", nil)
	if err != nil {
		if isNotFound(err) {
			return nil, false, nil
		}
		return nil, false, err
	}

	var cfg mapAny
	if err := json.Unmarshal([]byte(res.StdoutRaw), &cfg); err != nil {
		return nil, false, err
	}
	if cfg == nil {
		return nil, false, nil
	}

	return cfg, true, nil
}

func hasHTTPServer(cfg mapAny, name string) bool {
	apps, ok := cfg["apps"].(mapAny)
	if !ok {
		return false
	}
	httpApp, ok := apps["http"].(mapAny)
	if !ok {
		return false
	}
	servers, ok := httpApp["servers"].(mapAny)
	if !ok {
		return false
	}
	_, ok = servers[name]
	return ok
}

func (c Caddy) EnsureOnDemandTLS(ctx context.Context, ask string) error {
	if ask == "" {
		return nil
	}

	currentAsk, hasAsk, err := c.GetOnDemandTLS(ctx)
	if err != nil {
		return err
	}
	if hasAsk {
		if currentAsk != ask {
			return fmt.Errorf("caddy on-demand tls ask is already %q, refusing to overwrite with %q", currentAsk, ask)
		}
		return nil
	}

	return c.OnDemandTLS(ctx, ask)
}

func (c Caddy) SetOnDemandTLS(ctx context.Context, ask string) error {
	automation := mapAny{
		"policies": []mapAny{},
	}
	if ask != "" {
		automation["on_demand"] = mapAny{
			"ask": ask,
		}
		automation["policies"] = []mapAny{
			{"on_demand": true},
		}
	}
	body, err := json.Marshal(mapAny{"automation": automation})
	if err != nil {
		return err
	}
	_, err = c.request(ctx, "caddy configure on-demand tls", "POST", adminURL+"/config/apps/tls", body)
	return err
}

func (c Caddy) EnsureRoute(ctx context.Context, name string, domains []string, upstreams []string, loadBalancing config.LoadBalancing, healthcheck config.Healthcheck) error {
	server, _, err := c.getServer(ctx)
	if err != nil {
		return err
	}

	normalizedDomains := make([]string, 0, len(domains))
	seenDomains := map[string]struct{}{}
	for _, domain := range domains {
		domain = strings.ToLower(domain)
		if domain == "" {
			continue
		}
		if _, ok := seenDomains[domain]; ok {
			continue
		}
		seenDomains[domain] = struct{}{}
		normalizedDomains = append(normalizedDomains, domain)
	}
	sort.Strings(normalizedDomains)

	if len(normalizedDomains) == 0 {
		return fmt.Errorf("domains are required")
	}
	if len(upstreams) == 0 {
		return fmt.Errorf("upstreams are required")
	}
	upstreamBodies := make([]map[string]string, 0, len(upstreams))
	for _, upstream := range upstreams {
		upstreamBodies = append(upstreamBodies, map[string]string{"dial": upstream})
	}
	handle := mapAny{
		"handler":   "reverse_proxy",
		"upstreams": upstreamBodies,
	}
	lb := mapAny{
		"selection_policy": mapAny{"policy": loadBalancing.Policy},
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
		handle["health_checks"] = mapAny{
			"active": mapAny{
				"uri":           healthcheck.Path,
				"interval":      healthcheck.Interval,
				"timeout":       healthcheck.Timeout,
				"method":        "GET",
				"expect_status": 200,
			},
		}
	}
	body, err := json.Marshal(mapAny{
		"@id": name,
		"match": []mapAny{
			{"host": normalizedDomains},
		},
		"handle": []mapAny{
			handle,
		},
	})
	if err != nil {
		return err
	}

	routes, _ := server["routes"].([]any)
	routes, err = upsertRoute(routes, body)
	if err != nil {
		return err
	}
	server["routes"] = routes

	payload, err := json.Marshal(server)
	if err != nil {
		return err
	}

	_, err = c.request(ctx, "caddy ensure route", "POST", adminURL+"/config/apps/http/servers/cadock", payload)
	return err
}

func (c Caddy) OnDemandTLS(ctx context.Context, ask string) error {
	_, err := c.request(ctx, "caddy read tls config", "GET", adminURL+"/config/apps/tls", nil)
	if err != nil {
		if !isNotFound(err) {
			return err
		}
	} else {
		return fmt.Errorf("caddy tls automation already exists")
	}

	automation := mapAny{
		"policies": []mapAny{},
	}
	if ask != "" {
		automation["on_demand"] = mapAny{
			"ask": ask,
		}
		automation["policies"] = []mapAny{
			{"on_demand": true},
		}
	}
	body, err := json.Marshal(mapAny{"automation": automation})
	if err != nil {
		return err
	}
	_, err = c.request(ctx, "caddy configure on-demand tls", "POST", adminURL+"/config/apps/tls", body)
	return err
}

func (c Caddy) GetOnDemandTLS(ctx context.Context) (string, bool, error) {
	res, err := c.request(ctx, "caddy read tls config", "GET", adminURL+"/config/apps/tls", nil)
	if err != nil {
		if isNotFound(err) {
			return "", false, nil
		}
		return "", false, err
	}

	var cfg struct {
		Automation struct {
			OnDemand struct {
				Ask string `json:"ask"`
			} `json:"on_demand"`
		} `json:"automation"`
	}
	if err := json.Unmarshal([]byte(res.StdoutRaw), &cfg); err != nil {
		return "", false, err
	}

	ask := cfg.Automation.OnDemand.Ask
	return ask, ask != "", nil
}

func (c Caddy) DeleteRoute(ctx context.Context, name string) error {
	server, exists, err := c.getServer(ctx)
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}

	routes, _ := server["routes"].([]any)
	routes = removeRoute(routes, routeID(name))
	server["routes"] = routes

	payload, err := json.Marshal(server)
	if err != nil {
		return err
	}

	_, err = c.request(ctx, "caddy delete route", "POST", adminURL+"/config/apps/http/servers/cadock", payload)
	if err != nil && !isNotFound(err) {
		return err
	}
	return nil
}

func (c Caddy) getServer(ctx context.Context) (mapAny, bool, error) {
	res, err := c.request(ctx, "caddy read server", "GET", adminURL+"/config/apps/http/servers/cadock", nil)
	if err != nil {
		if isNotFound(err) {
			return mapAny{
				"listen": []any{":443"},
				"routes": []any{},
			}, false, nil
		}
		return nil, false, err
	}

	var server mapAny
	if err := json.Unmarshal([]byte(res.StdoutRaw), &server); err != nil {
		return nil, false, err
	}
	if server == nil {
		server = mapAny{}
	}

	if _, ok := server["listen"]; !ok {
		server["listen"] = []any{":443"}
	}
	if _, ok := server["routes"]; !ok {
		server["routes"] = []any{}
	}

	return server, true, nil
}

func upsertRoute(routes []any, route []byte) ([]any, error) {
	var next mapAny
	if err := json.Unmarshal(route, &next); err != nil {
		return nil, err
	}

	id, _ := next["@id"].(string)
	if id == "" {
		return append(routes, next), nil
	}

	for i, existing := range routes {
		current, ok := existing.(mapAny)
		if !ok {
			continue
		}
		if currentID, _ := current["@id"].(string); currentID == id {
			routes[i] = next
			return routes, nil
		}
	}

	return append(routes, next), nil
}

func removeRoute(routes []any, id string) []any {
	if id == "" {
		return routes
	}

	next := make([]any, 0, len(routes))
	for _, existing := range routes {
		current, ok := existing.(mapAny)
		if !ok {
			next = append(next, existing)
			continue
		}
		if currentID, _ := current["@id"].(string); currentID == id {
			continue
		}
		next = append(next, current)
	}
	return next
}

func (c Caddy) request(ctx context.Context, label string, method string, url string, body []byte) (run.Result, error) {
	curlArgs := []string{"curl", "-sS", "-w", "\n%{http_code}", "-X", method}
	if len(body) > 0 {
		curlArgs = append(curlArgs, "-H", "Content-Type: application/json", "--data-binary", "@-")
	}
	curlArgs = append(curlArgs, url)

	var command string
	if len(body) == 0 {
		command = run.ShellJoin(curlArgs)
	} else {
		command = "printf '%s' " + run.ShellQuote(string(body)) + " | " + run.ShellJoin(curlArgs)
	}

	script := `
response="$(` + command + `)"
status="${response##*$'\n'}"
body="${response%$'\n'*}"
printf '%s' "$body"

case "$status" in
	2*)
		;;
	*)
		if [ -n "$body" ]; then
			printf '%s\n' "$body" >&2
		fi
		printf 'caddy admin api returned HTTP %s\n' "$status" >&2
		exit 22
		;;
esac
`
	return c.runner.Run(ctx, label, script)
}

func routeID(name string) string {
	routeHash := sha256.Sum256([]byte(name))
	return "cadock-route-" + hex.EncodeToString(routeHash[:])[:12]
}

func isNotFound(err error) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "404") || strings.Contains(message, "not found")
}
