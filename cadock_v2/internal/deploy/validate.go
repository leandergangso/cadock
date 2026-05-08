package deploy

import (
	"errors"
	"fmt"
	"strings"
)

// Validate checks the deploy file for missing or unsupported fields.
func (file File) Validate() error {
	var errs []error

	if file.Name == "" {
		errs = append(errs, errors.New("name is required"))
	}

	if len(file.Servers) == 0 {
		errs = append(errs, errors.New("at least one server group is required"))
	}

	if len(file.Services) == 0 {
		errs = append(errs, errors.New("at least one service is required"))
	}

	for groupName, server := range file.Servers {
		if len(server.Hosts) == 0 {
			errs = append(errs, fmt.Errorf("servers.%s.hosts is required", groupName))
		}
	}

	for serviceName, service := range file.Services {
		if service.Image == "" {
			errs = append(errs, fmt.Errorf("services.%s.image is required", serviceName))
		}

		if len(service.Hosts) == 0 {
			errs = append(errs, fmt.Errorf("services.%s.hosts is required", serviceName))
		}

		for _, group := range service.Hosts {
			_, ok := file.Servers[group]
			if !ok {
				errs = append(errs, fmt.Errorf("services.%s.hosts references unknown server group %q", serviceName, group))
			}
		}

		if service.Caddy != nil {
			if len(service.Caddy.Domains) == 0 {
				errs = append(errs, fmt.Errorf("services.%s.caddy.domains is required when caddy is configured", serviceName))
			}

			if service.Port == 0 {
				errs = append(errs, fmt.Errorf("services.%s.port is required when caddy is configured", serviceName))
			}
		}

		if service.Healthcheck != nil && service.Healthcheck.Path == "" {
			errs = append(errs, fmt.Errorf("services.%s.healthcheck.path is required when healthcheck is configured", serviceName))
		}

		for _, volume := range service.Volumes {
			err := validateVolume(volume)
			if err != nil {
				errs = append(errs, fmt.Errorf("services.%s.volumes: %w", serviceName, err))
			}
		}
	}

	for accessoryName, accessory := range file.Accessories {
		if accessory.Image == "" {
			errs = append(errs, fmt.Errorf("accessories.%s.image is required", accessoryName))
		}

		if len(accessory.Hosts) == 0 {
			errs = append(errs, fmt.Errorf("accessories.%s.hosts is required", accessoryName))
		}

		for _, group := range accessory.Hosts {
			_, ok := file.Servers[group]
			if !ok {
				errs = append(errs, fmt.Errorf("accessories.%s.hosts references unknown server group %q", accessoryName, group))
			}
		}
	}

	return errors.Join(errs...)
}

func validateVolume(volume string) error {
	parts := strings.Split(volume, ":")
	if len(parts) < 2 {
		return fmt.Errorf("invalid volume %q", volume)
	}

	source := parts[0]
	if strings.HasPrefix(source, ".") {
		return fmt.Errorf("relative host paths are not supported: %q", volume)
	}

	return nil
}
