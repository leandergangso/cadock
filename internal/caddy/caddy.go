package caddy

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/run"
)

const (
	adminURL                  = "http://127.0.0.1:2019"
	configPath                = adminURL + "/config/"
	loadPath                  = adminURL + "/load"
	tlsAutomationPath         = adminURL + "/config/apps/tls/automation"
	tlsOnDemandPath           = adminURL + "/config/apps/tls/automation/on_demand"
	tlsOnDemandPermissionPath = adminURL + "/config/apps/tls/automation/on_demand/permission"
	cadockServerPath          = adminURL + "/config/apps/http/servers/cadock"
)

type object = map[string]any

type Caddy struct {
	runner run.Runner
}

func New(runner run.Runner) Caddy {
	return Caddy{runner: runner}
}

func (c Caddy) SetOnDemandTLS(ctx context.Context, endpoint string, subjects []string) error {
	status, err := c.status(ctx, tlsAutomationPath)
	if err != nil {
		return err
	}

	automation := object{}
	if status == "200" {
		res, err := c.request(ctx, "caddy read tls automation", "GET", tlsAutomationPath, nil)
		if err != nil {
			return err
		}
		if err := json.Unmarshal([]byte(res.StdoutRaw), &automation); err != nil {
			return err
		}
	}

	policies, _ := automation["policies"].([]any)
	nextPolicies := make([]any, 0, len(policies)+1)
	for _, rawPolicy := range policies {
		policy, ok := rawPolicy.(object)
		if !ok {
			nextPolicies = append(nextPolicies, rawPolicy)
			continue
		}
		if enabled, _ := policy["on_demand"].(bool); enabled {
			continue
		}
		nextPolicies = append(nextPolicies, policy)
	}

	if endpoint != "" {
		body, err := json.Marshal(object{
			"permission": object{
				"module":   "http",
				"endpoint": endpoint,
			},
		})
		if err != nil {
			return err
		}
		if _, err = c.request(ctx, "caddy configure on-demand tls", "POST", tlsOnDemandPath, body); err != nil {
			return err
		}
		policy := object{"on_demand": true}
		if len(subjects) > 0 {
			policy["subjects"] = subjects
		}
		nextPolicies = append(nextPolicies, policy)
	} else {
		status, err = c.status(ctx, tlsOnDemandPermissionPath)
		if err != nil {
			return err
		}
		if status == "200" {
			if _, err = c.request(ctx, "caddy delete on-demand tls permission", "DELETE", tlsOnDemandPermissionPath, nil); err != nil {
				return err
			}
		}
	}

	automation["policies"] = nextPolicies
	body, err := json.Marshal(automation)
	if err != nil {
		return err
	}
	_, err = c.request(ctx, "caddy update tls automation", "POST", tlsAutomationPath, body)
	return err
}

func (c Caddy) EnsureRoute(ctx context.Context, projectID string, name string, domains []string, upstreams []string, loadBalancing config.LoadBalancing, healthcheck config.Healthcheck) error {
	normalizedDomains := make([]string, 0, len(domains))
	for _, domain := range domains {
		domain = strings.ToLower(domain)
		if domain == "" {
			continue
		}
		normalizedDomains = append(normalizedDomains, domain)
	}

	if len(normalizedDomains) == 0 {
		return fmt.Errorf("domains are required")
	}
	if len(upstreams) == 0 {
		return fmt.Errorf("upstreams are required")
	}

	server := object{
		"listen": []any{":443"},
		"routes": []any{},
	}
	res, err := c.request(ctx, "caddy read server", "GET", cadockServerPath, nil)
	if err != nil {
		return err
	}
	if err := json.Unmarshal([]byte(res.StdoutRaw), &server); err != nil {
		return err
	}
	if server == nil {
		server = object{}
	}
	if _, ok := server["listen"]; !ok {
		server["listen"] = []any{":443"}
	}
	routeID := makeRouteID(projectID, name)

	upstreamBodies := make([]map[string]string, 0, len(upstreams))
	for _, upstream := range upstreams {
		upstreamBodies = append(upstreamBodies, map[string]string{"dial": upstream})
	}
	handle := object{
		"handler":   "reverse_proxy",
		"upstreams": upstreamBodies,
	}
	if loadBalancing.Policy != "" || loadBalancing.Retries > 0 || loadBalancing.TryDuration != "" || loadBalancing.TryInterval != "" {
		if loadBalancing.Policy == "" {
			loadBalancing.Policy = "random"
		}
		lb := object{
			"selection_policy": object{"policy": loadBalancing.Policy},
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
	}
	if healthcheck.Path != "" {
		handle["health_checks"] = object{
			"active": object{
				"uri":           healthcheck.Path,
				"interval":      healthcheck.Interval,
				"timeout":       healthcheck.Timeout,
				"method":        "GET",
				"expect_status": 200,
			},
		}
	}
	route := object{
		"@id": routeID,
		"match": []object{
			{"host": normalizedDomains},
		},
		"handle": []object{
			handle,
		},
	}

	routes, _ := server["routes"].([]any)
	replaced := false
	for i, existing := range routes {
		current, ok := existing.(object)
		if !ok {
			continue
		}
		if currentID, _ := current["@id"].(string); currentID == routeID {
			routes[i] = route
			replaced = true
			break
		}
	}
	if !replaced {
		routes = append(routes, route)
	}
	server["routes"] = routes

	payload, err := json.Marshal(server)
	if err != nil {
		return err
	}

	_, err = c.request(ctx, "caddy ensure route", "POST", cadockServerPath, payload)
	return err
}

func (c Caddy) GetOnDemandTLS(ctx context.Context) (string, error) {
	status, err := c.status(ctx, tlsOnDemandPermissionPath)
	if err != nil {
		return "", err
	}
	if status != "200" {
		return "", nil
	}

	var cfg struct {
		Endpoint string `json:"endpoint"`
	}
	res, err := c.request(ctx, "caddy read on-demand tls permission", "GET", tlsOnDemandPermissionPath, nil)
	if err != nil {
		return "", err
	}
	if err := json.Unmarshal([]byte(res.StdoutRaw), &cfg); err != nil {
		return "", err
	}

	return cfg.Endpoint, nil
}

func (c Caddy) DeleteRouteID(ctx context.Context, routeID string) error {
	status, err := c.status(ctx, cadockServerPath)
	if err != nil {
		return err
	}
	if status != "200" {
		return fmt.Errorf("caddy admin API is not ready")
	}

	res, err := c.request(ctx, "caddy read server", "GET", cadockServerPath, nil)
	if err != nil {
		return err
	}
	var server object
	if err := json.Unmarshal([]byte(res.StdoutRaw), &server); err != nil {
		return err
	}
	if server == nil {
		return nil
	}

	routes, _ := server["routes"].([]any)
	next := make([]any, 0, len(routes))
	for _, existing := range routes {
		current, ok := existing.(object)
		if !ok {
			next = append(next, existing)
			continue
		}
		id, _ := current["@id"].(string)
		if id == routeID {
			continue
		}
		next = append(next, current)
	}
	server["routes"] = next

	payload, err := json.Marshal(server)
	if err != nil {
		return err
	}

	_, err = c.request(ctx, "caddy update routes", "POST", cadockServerPath, payload)
	return err
}

func (c Caddy) SyncProjectRoutes(ctx context.Context, projectID string, serverName string, file config.File) error {
	keep := make(map[string]struct{})
	for name, service := range file.Services {
		if service.Caddy == nil || !slices.Contains(service.Servers, serverName) {
			continue
		}
		keep[makeRouteID(projectID, name)] = struct{}{}
	}
	return c.updateProjectRoutes(ctx, projectID, keep)
}

func (c Caddy) PruneProjectRoutes(ctx context.Context, projectID string) error {
	return c.updateProjectRoutes(ctx, projectID, nil)
}

func (c Caddy) updateProjectRoutes(ctx context.Context, projectID string, keep map[string]struct{}) error {
	status, err := c.status(ctx, cadockServerPath)
	if err != nil {
		return err
	}
	if status != "200" {
		return fmt.Errorf("caddy admin API is not ready")
	}

	res, err := c.request(ctx, "caddy read server", "GET", cadockServerPath, nil)
	if err != nil {
		return err
	}
	var server object
	if err := json.Unmarshal([]byte(res.StdoutRaw), &server); err != nil {
		return err
	}
	if server == nil {
		return nil
	}

	prefix := "cadock-" + strings.TrimSpace(projectID) + "-"
	routes, _ := server["routes"].([]any)
	next := make([]any, 0, len(routes))
	for _, existing := range routes {
		current, ok := existing.(object)
		if !ok {
			next = append(next, existing)
			continue
		}
		id, _ := current["@id"].(string)
		if id == "" || !strings.HasPrefix(id, prefix) {
			next = append(next, current)
			continue
		}
		if keep == nil {
			continue
		}
		if _, keepRoute := keep[id]; keepRoute {
			next = append(next, current)
		}
	}
	server["routes"] = next

	payload, err := json.Marshal(server)
	if err != nil {
		return err
	}

	_, err = c.request(ctx, "caddy update routes", "POST", cadockServerPath, payload)
	return err
}

func makeRouteID(projectID string, name string) string {
	if projectID == "" {
		return name
	}
	return "cadock-" + projectID + "-" + name
}

func (c Caddy) request(ctx context.Context, label string, method string, url string, body []byte) (run.Result, error) {
	curlArgs := []string{"curl", "-fsS", "-X", method}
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

func (c Caddy) status(ctx context.Context, url string) (string, error) {
	script := "curl -sS -o /dev/null -w '%{http_code}' " + run.ShellQuote(url)
	res, err := c.runner.Run(ctx, "caddy check path", script)
	if err != nil {
		return "", err
	}
	return res.StdoutText(), nil
}
