package deploy

import (
	"fmt"
	"strings"

	"github.com/leandergangso/cadock/internal/remote"
)

// ResolveImage returns the fully qualified image name for a service or accessory.
func ResolveImage(registry Registry, image string, tag string) string {
	resolved := image

	if registry.Server != "" && !hasRegistryHost(image) {
		resolved = strings.TrimRight(registry.Server, "/") + "/" + image
	}

	name, existingTag := splitImageTag(resolved)
	if tag != "" {
		return name + ":" + tag
	}

	if existingTag != "" {
		return resolved
	}

	return resolved + ":latest"
}

// ResolveHosts expands service host selectors into SSH hosts.
func ResolveHosts(file File, selectors []string) ([]remote.Host, error) {
	var hosts []remote.Host

	for _, selector := range selectors {
		server, ok := file.Servers[selector]
		if ok {
			for _, address := range server.Hosts {
				hosts = append(hosts, remote.Host{
					Name:    address,
					Address: address,
					User:    server.User,
					Port:    server.Port,
				})
			}

			continue
		}

		hosts = append(hosts, remote.Host{
			Name:    selector,
			Address: selector,
		})
	}

	if len(hosts) == 0 {
		return nil, fmt.Errorf("no hosts resolved from %v", selectors)
	}

	return hosts, nil
}

// NetworkName returns the managed Docker network name.
func NetworkName(project string) string {
	return "cadock-" + sanitizeName(project)
}

// ContainerName returns a deterministic service container name.
func ContainerName(project string, service string, slot string, replica int) string {
	return fmt.Sprintf("cadock-%s-%s-%s-%d", sanitizeName(project), sanitizeName(service), slot, replica)
}

// AccessoryName returns a deterministic accessory container name.
func AccessoryName(project string, accessory string) string {
	return fmt.Sprintf("cadock-%s-%s", sanitizeName(project), sanitizeName(accessory))
}

// RouteID returns the Caddy @id for a service route.
func RouteID(project string, service string) string {
	return fmt.Sprintf("cadock-%s-%s-route", sanitizeName(project), sanitizeName(service))
}

// ProxyID returns the Caddy @id for a service reverse proxy handler.
func ProxyID(project string, service string) string {
	return fmt.Sprintf("cadock-%s-%s-proxy", sanitizeName(project), sanitizeName(service))
}

func splitImageTag(image string) (string, string) {
	lastSlash := strings.LastIndex(image, "/")
	lastColon := strings.LastIndex(image, ":")

	if lastColon > lastSlash {
		return image[:lastColon], image[lastColon+1:]
	}

	return image, ""
}

func sanitizeName(value string) string {
	var b strings.Builder

	for _, r := range strings.ToLower(value) {
		valid := r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-'
		if valid {
			b.WriteRune(r)
			continue
		}

		b.WriteRune('-')
	}

	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "app"
	}

	return out
}

func hasRegistryHost(image string) bool {
	first, _, found := strings.Cut(image, "/")
	if !found {
		return false
	}

	return strings.Contains(first, ".") || strings.Contains(first, ":") || first == "localhost"
}
