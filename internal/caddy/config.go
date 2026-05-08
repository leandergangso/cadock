package caddy

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

func RouteID(project, target, service string) string {
	return "cadock-" + slug(project) + "-" + slug(target) + "-" + slug(service) + "-route"
}

func ProxyID(project, target, service string) string {
	return "cadock-" + slug(project) + "-" + slug(target) + "-" + slug(service) + "-proxy"
}

func ServerID() string {
	return "cadock-http-server"
}

func BaseHTTPConfig(email string) map[string]any {
	apps := map[string]any{
		"http": map[string]any{
			"servers": map[string]any{
				"srv0": map[string]any{
					"@id":    ServerID(),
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

func BaseHTTPConfigJSON(email string) []byte {
	b, _ := json.Marshal(BaseHTTPConfig(email))
	return b
}

type Route struct {
	RouteID  string
	ProxyID  string
	Domains  []string
	Upstream string
}

func NewRoute(project, target, service string, domains []string, upstream string) Route {
	return Route{RouteID: RouteID(project, target, service), ProxyID: ProxyID(project, target, service), Domains: domains, Upstream: upstream}
}

func (r Route) JSON() map[string]any {
	return map[string]any{
		"@id": r.RouteID,
		"match": []any{
			map[string]any{"host": r.Domains},
		},
		"handle": []any{
			map[string]any{
				"@id":     r.ProxyID,
				"handler": "reverse_proxy",
				"upstreams": []any{
					map[string]any{"dial": r.Upstream},
				},
			},
		},
		"terminal": true,
	}
}

func UpstreamsJSON(dial string) []byte {
	b, _ := json.Marshal([]map[string]string{{"dial": dial}})
	return b
}

func RouteJSON(route Route) []byte {
	b, _ := json.Marshal(route.JSON())
	return b
}

func Upstream(host string, port int) string {
	return fmt.Sprintf("%s:%d", host, port)
}

var nonSlug = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

func slug(s string) string {
	s = strings.TrimSpace(s)
	s = nonSlug.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		return "unnamed"
	}
	return strings.ToLower(s)
}
