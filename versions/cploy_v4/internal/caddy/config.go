package caddy

import (
	"context"
	"fmt"
	"strings"
)

func RouteID(project, target, service string) string {
	return fmt.Sprintf("cadock-%s-%s-%s", project, target, service)
}

func BaseHTTPConfig(email string) map[string]any {
	apps := map[string]any{
		"http": map[string]any{
			"servers": map[string]any{
				"srv0": map[string]any{
					"listen": []string{":80", ":443"},
					"routes": []any{},
				},
			},
		},
	}
	if email != "" {
		apps["tls"] = map[string]any{
			"automation": map[string]any{
				"policies": []any{
					map[string]any{
						"issuers": []any{
							map[string]any{"module": "acme", "email": email},
						},
					},
				},
			},
		}
	}
	return map[string]any{"apps": apps}
}

type Route struct {
	ID       string
	Domains  []string
	Upstream string
}

func (r Route) JSON() map[string]any {
	return map[string]any{
		"@id": r.ID,
		"match": []any{
			map[string]any{"host": r.Domains},
		},
		"handle": []any{
			map[string]any{
				"handler": "reverse_proxy",
				"upstreams": []any{
					map[string]any{"dial": r.Upstream},
				},
			},
		},
		"terminal": true,
	}
}

func Upstream(host string, port int) string {
	return fmt.Sprintf("%s:%d", host, port)
}

func (c *Client) EnsureRoute(ctx context.Context, route Route) error {
	var existing any
	if err := c.Get(ctx, "id/"+route.ID, &existing); err == nil {
		return c.Patch(ctx, "id/"+route.ID, route.JSON())
	}
	if err := c.Post(ctx, "apps/http/servers/srv0/routes", route.JSON()); err == nil {
		return nil
	}
	if err := c.Load(ctx, BaseHTTPConfig("")); err != nil && !strings.Contains(err.Error(), "already") {
		return err
	}
	return c.Post(ctx, "apps/http/servers/srv0/routes", route.JSON())
}
