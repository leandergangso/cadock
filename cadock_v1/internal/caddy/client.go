package caddy

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/leandergangso/cadock/internal/remote"
)

// Client talks to Caddy's local Admin API through a remote runner.
type Client struct {
	runner remote.Runner
	URL    string
}

// New creates a Caddy client.
func New(runner remote.Runner) *Client {
	return &Client{
		runner: runner,
		URL:    "http://127.0.0.1:2019",
	}
}

// Status checks whether the Caddy Admin API is reachable.
func (c *Client) Status(ctx context.Context) error {
	script := "curl -fsS " + remote.ShellQuote(c.URL+"/config/") + " >/dev/null"
	_, err := c.runner.Run(ctx, script, remote.WithName("Check Caddy"))
	return err
}

// EnsureRoute creates a caddy-owned route if it does not exist.
func (c *Client) EnsureRoute(ctx context.Context, spec RouteSpec) error {
	body, err := json.Marshal(spec.route())
	if err != nil {
		return err
	}

	script := fmt.Sprintf(`
if curl -fsS %s >/dev/null 2>&1; then
  exit 0
fi
curl -fsS -X POST %s \
  -H 'Content-Type: application/json' \
  --data-binary @- >/dev/null
`, remote.ShellQuote(c.URL+"/id/"+spec.RouteID), remote.ShellQuote(c.URL+"/config/apps/http/servers/srv0/routes"))

	_, err = c.runner.Run(ctx, script, remote.WithName("Ensure Caddy route"), remote.WithStdin(body))
	return err
}

// PatchUpstreams replaces the upstreams on a reverse_proxy handler identified by @id.
func (c *Client) PatchUpstreams(ctx context.Context, proxyID string, upstreams []string) error {
	payload := make([]map[string]string, 0, len(upstreams))

	for _, upstream := range upstreams {
		payload = append(payload, map[string]string{"dial": upstream})
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	script := fmt.Sprintf("curl -fsS -X PUT %s -H 'Content-Type: application/json' --data-binary @- >/dev/null", remote.ShellQuote(c.URL+"/id/"+proxyID+"/upstreams"))
	_, err = c.runner.Run(ctx, script, remote.WithName("Switch Caddy upstream"), remote.WithStdin(body))
	return err
}

// GetUpstreams returns the current upstream dial values for a reverse_proxy handler.
func (c *Client) GetUpstreams(ctx context.Context, proxyID string) ([]string, error) {
	script := "curl -fsS " + remote.ShellQuote(c.URL+"/id/"+proxyID+"/upstreams")
	result, err := c.runner.Run(ctx, script, remote.WithName("Read Caddy upstream"))
	if err != nil {
		return nil, err
	}

	var raw []map[string]string
	err = json.Unmarshal([]byte(result.Stdout), &raw)
	if err != nil {
		return nil, err
	}

	upstreams := make([]string, 0, len(raw))
	for _, item := range raw {
		if item["dial"] != "" {
			upstreams = append(upstreams, item["dial"])
		}
	}

	return upstreams, nil
}

// RemoveRoute removes a caddy-owned route by @id.
func (c *Client) RemoveRoute(ctx context.Context, routeID string) error {
	script := "curl -fsS -X DELETE " + remote.ShellQuote(c.URL+"/id/"+routeID) + " >/dev/null"
	_, err := c.runner.Run(ctx, script, remote.WithName("Remove Caddy route"))
	return err
}

// Routes returns the raw route configuration for debugging.
func (c *Client) Routes(ctx context.Context) (string, error) {
	script := "curl -fsS " + remote.ShellQuote(c.URL+"/config/apps/http/servers/srv0/routes")
	result, err := c.runner.Run(ctx, script, remote.WithName("List Caddy routes"))
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(result.Stdout), nil
}
