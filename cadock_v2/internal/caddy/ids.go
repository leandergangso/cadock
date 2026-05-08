package caddy

import "fmt"

// RouteID returns the stable Caddy @id for a service route.
func RouteID(project string, service string) string {
	return fmt.Sprintf("cadock-%s-%s-route", project, service)
}

// ProxyID returns the stable Caddy @id for a service reverse_proxy handler.
func ProxyID(project string, service string) string {
	return fmt.Sprintf("cadock-%s-%s-proxy", project, service)
}
