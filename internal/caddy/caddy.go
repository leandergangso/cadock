package caddy

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/run"
)

const (
	adminURL                  = "http://127.0.0.1:2019"
	configPath                = adminURL + "/config/"
	loadPath                  = adminURL + "/load"
	tlsAutomationPath         = adminURL + "/config/apps/tls/automation"
	tlsAutomationPoliciesPath = adminURL + "/config/apps/tls/automation/policies"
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
	exists, err := c.exists(ctx, tlsAutomationPath)
	if err != nil {
		return err
	}
	if !exists {
		body, err := json.Marshal(object{"policies": []any{}})
		if err != nil {
			return err
		}
		if _, err = c.request(ctx, "caddy configure tls automation", "POST", tlsAutomationPath, body); err != nil {
			return err
		}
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
	} else {
		exists, err = c.exists(ctx, tlsOnDemandPermissionPath)
		if err != nil {
			return err
		}
		if exists {
			_, err = c.request(ctx, "caddy delete on-demand tls permission", "DELETE", tlsOnDemandPermissionPath, nil)
			return err
		}
		return nil
	}

	res, err := c.request(ctx, "caddy read tls policies", "GET", tlsAutomationPoliciesPath, nil)
	if err != nil {
		return err
	}
	var policies []object
	if err := json.Unmarshal([]byte(res.StdoutRaw), &policies); err != nil {
		return err
	}
	hasOnDemandPolicy := false
	for _, policy := range policies {
		enabled, _ := policy["on_demand"].(bool)
		currentSubjects, _ := policy["subjects"].([]any)
		if !enabled || len(currentSubjects) != len(subjects) {
			continue
		}

		same := true
		for i, current := range currentSubjects {
			if subject, _ := current.(string); subject != subjects[i] {
				same = false
				break
			}
		}
		if same {
			hasOnDemandPolicy = true
			break
		}
	}
	if hasOnDemandPolicy {
		return nil
	}
	policy := object{"on_demand": true}
	if len(subjects) > 0 {
		policy["subjects"] = subjects
	}
	body, err := json.Marshal(policy)
	if err != nil {
		return err
	}
	_, err = c.request(ctx, "caddy add on-demand tls policy", "POST", tlsAutomationPoliciesPath, body)
	return err
}

func (c Caddy) EnsureRoute(ctx context.Context, name string, domains []string, upstreams []string, loadBalancing config.LoadBalancing, healthcheck config.Healthcheck) error {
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

	upstreamBodies := make([]map[string]string, 0, len(upstreams))
	for _, upstream := range upstreams {
		upstreamBodies = append(upstreamBodies, map[string]string{"dial": upstream})
	}
	handle := object{
		"handler":   "reverse_proxy",
		"upstreams": upstreamBodies,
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
		"@id": name,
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
		if currentID, _ := current["@id"].(string); currentID == name {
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

func (c Caddy) GetOnDemandTLS(ctx context.Context) (string, bool, error) {
	res, err := c.runner.Run(ctx, "caddy check on-demand tls permission", `
code="$(curl -sS -o /dev/null -w '%{http_code}' `+run.ShellQuote(tlsOnDemandPermissionPath)+`)"
case "$code" in
	200)
		printf 'present\n'
		;;
	400|404)
		printf 'absent\n'
		;;
	*)
		echo "caddy admin api returned HTTP $code for `+tlsOnDemandPermissionPath+`" >&2
		exit 1
		;;
esac
`)
	if err != nil {
		return "", false, err
	}
	if res.StdoutText() != "present" {
		return "", false, nil
	}

	var cfg struct {
		Endpoint string `json:"endpoint"`
	}
	res, err = c.request(ctx, "caddy read on-demand tls permission", "GET", tlsOnDemandPermissionPath, nil)
	if err != nil {
		return "", false, err
	}
	if err := json.Unmarshal([]byte(res.StdoutRaw), &cfg); err != nil {
		return "", false, err
	}

	return cfg.Endpoint, cfg.Endpoint != "", nil
}

func (c Caddy) DeleteRoute(ctx context.Context, name string) error {
	exists, err := c.exists(ctx, cadockServerPath)
	if err != nil {
		return err
	}
	if !exists {
		return nil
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
		if currentID, _ := current["@id"].(string); currentID == name {
			continue
		}
		next = append(next, current)
	}
	server["routes"] = next

	payload, err := json.Marshal(server)
	if err != nil {
		return err
	}

	_, err = c.request(ctx, "caddy delete route", "POST", cadockServerPath, payload)
	return err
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

func (c Caddy) exists(ctx context.Context, url string) (bool, error) {
	script := "curl -sS -o /dev/null -w '%{http_code}' " + run.ShellQuote(url)
	res, err := c.runner.Run(ctx, "caddy check path", script)
	if err != nil {
		return false, err
	}
	switch res.StdoutText() {
	case "200":
		return true, nil
	case "404":
		return false, nil
	default:
		return false, fmt.Errorf("caddy admin api returned HTTP %s for %s", res.StdoutText(), url)
	}
}
