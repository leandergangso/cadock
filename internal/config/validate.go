package config

import (
	"errors"
	"fmt"
	"path"
	"strings"
)

func (f File) Validate() error {
	var errs []error

	if f.Name == "" {
		errs = append(errs, errors.New("name is required"))
	}
	if f.Registry.Server == "" {
		errs = append(errs, errors.New("registry.server is required"))
	}
	if f.Registry.Username == "" {
		errs = append(errs, errors.New("registry.username is required"))
	}
	if f.Registry.Password == "" {
		errs = append(errs, errors.New("registry.password is required"))
	}
	if len(f.Servers) == 0 {
		errs = append(errs, errors.New("servers is required"))
	}
	if len(f.Services) == 0 {
		errs = append(errs, errors.New("services is required"))
	}

	for serverName, server := range f.Servers {
		if server == nil {
			errs = append(errs, fmt.Errorf("servers.%s is required", serverName))
			continue
		}
		if server.Host == "" {
			errs = append(errs, fmt.Errorf("servers.%s.host is required", serverName))
		}
	}

	for serviceName, service := range f.Services {
		if service == nil {
			errs = append(errs, fmt.Errorf("services.%s is required", serviceName))
			continue
		}
		if service.Image == "" {
			errs = append(errs, fmt.Errorf("services.%s.image is required", serviceName))
		}
		if len(service.Entrypoint) > 1 {
			errs = append(errs, fmt.Errorf("services.%s.entrypoint must contain at most one value", serviceName))
		}
		if len(service.Servers) == 0 {
			errs = append(errs, fmt.Errorf("services.%s.servers is required", serviceName))
		}
		for _, serverName := range service.Servers {
			if _, ok := f.Servers[serverName]; !ok {
				errs = append(errs, fmt.Errorf("services.%s.servers references unknown server %q", serviceName, serverName))
			}
		}
		if service.Caddy != nil {
			if len(service.Caddy.Domains) == 0 {
				errs = append(errs, fmt.Errorf("services.%s.caddy.domains is required when caddy is configured", serviceName))
			}
			for i, domain := range service.Caddy.Domains {
				if strings.TrimSpace(domain) == "" {
					errs = append(errs, fmt.Errorf("services.%s.caddy.domains.%d is required when caddy is configured", serviceName, i))
				}
			}
			if service.Caddy.UpstreamPort <= 0 {
				errs = append(errs, fmt.Errorf("services.%s.caddy.upstream_port is required when caddy is configured", serviceName))
			}
			if service.Caddy.Healthcheck != nil {
				path := strings.TrimSpace(service.Caddy.Healthcheck.Path)
				if path == "" {
					errs = append(errs, fmt.Errorf("services.%s.caddy.healthcheck.path is required when healthcheck is configured", serviceName))
				} else if !strings.HasPrefix(path, "/") {
					errs = append(errs, fmt.Errorf("services.%s.caddy.healthcheck.path must start with /", serviceName))
				}
			}
		}
		for i, volume := range service.Volumes {
			if volume == nil {
				errs = append(errs, fmt.Errorf("services.%s.volumes.%d is required", serviceName, i))
				continue
			}
			if volume.Target == "" {
				errs = append(errs, fmt.Errorf("services.%s.volumes.%d.target is required when volume is configured", serviceName, i))
				continue
			}
			if !path.IsAbs(volume.Target) {
				errs = append(errs, fmt.Errorf("services.%s.volumes.%d.target is not an absolute path", serviceName, i))
			}
		}
	}

	for accessoryName, accessory := range f.Accessories {
		if accessory == nil {
			errs = append(errs, fmt.Errorf("accessories.%s is required", accessoryName))
			continue
		}
		if accessory.Image == "" {
			errs = append(errs, fmt.Errorf("accessories.%s.image is required", accessoryName))
		}
		if len(accessory.Entrypoint) > 1 {
			errs = append(errs, fmt.Errorf("accessories.%s.entrypoint must contain at most one value", accessoryName))
		}
		if len(accessory.Servers) == 0 {
			errs = append(errs, fmt.Errorf("accessories.%s.servers is required", accessoryName))
		}
		for _, serverName := range accessory.Servers {
			if _, ok := f.Servers[serverName]; !ok {
				errs = append(errs, fmt.Errorf("accessories.%s.servers references unknown server %q", accessoryName, serverName))
			}
		}
		for i, volume := range accessory.Volumes {
			if volume == nil {
				errs = append(errs, fmt.Errorf("accessories.%s.volumes.%d is required", accessoryName, i))
				continue
			}
			if volume.Target == "" {
				errs = append(errs, fmt.Errorf("accessories.%s.volumes.%d.target is required when volume is configured", accessoryName, i))
				continue
			}
			if !path.IsAbs(volume.Target) {
				errs = append(errs, fmt.Errorf("accessories.%s.volumes.%d.target is not an absolute path", accessoryName, i))
			}
		}
	}

	return errors.Join(errs...)
}
