package deploy

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

// Validate checks the deploy file for user-facing mistakes.
func Validate(file File) error {
	var errs []error

	if file.Name == "" {
		errs = append(errs, errors.New("name is required"))
	}

	if len(file.Servers) == 0 {
		errs = append(errs, errors.New("at least one server group is required"))
	}

	for name, server := range file.Servers {
		if name == "" {
			errs = append(errs, errors.New("server group name cannot be empty"))
		}

		if len(server.Hosts) == 0 {
			errs = append(errs, fmt.Errorf("servers.%s.hosts is required", name))
		}
	}

	if len(file.Services) == 0 && len(file.Accessories) == 0 {
		errs = append(errs, errors.New("at least one service or accessory is required"))
	}

	for name, service := range file.Services {
		if service.Image == "" {
			errs = append(errs, fmt.Errorf("services.%s.image is required", name))
		}

		if len(service.Hosts) == 0 {
			errs = append(errs, fmt.Errorf("services.%s.hosts is required", name))
		}

		if len(service.Caddy.Domains) > 0 && service.Port == 0 {
			errs = append(errs, fmt.Errorf("services.%s.port is required when caddy.domains is set", name))
		}

		for _, volume := range service.Volumes {
			err := validateVolume(volume)
			if err != nil {
				errs = append(errs, fmt.Errorf("services.%s.volumes: %w", name, err))
			}
		}
	}

	for name, accessory := range file.Accessories {
		if accessory.Image == "" {
			errs = append(errs, fmt.Errorf("accessories.%s.image is required", name))
		}

		if len(accessory.Hosts) == 0 {
			errs = append(errs, fmt.Errorf("accessories.%s.hosts is required", name))
		}
	}

	return errors.Join(errs...)
}

func validateVolume(volume string) error {
	parts := strings.Split(volume, ":")
	if len(parts) < 2 {
		return fmt.Errorf("%q must use source:target syntax", volume)
	}

	source := parts[0]
	if source == "" {
		return fmt.Errorf("%q has empty source", volume)
	}

	if strings.HasPrefix(source, ".") || strings.HasPrefix(source, "..") {
		return fmt.Errorf("relative host paths are not supported: %q", volume)
	}

	if strings.Contains(source, "/") && !filepath.IsAbs(source) {
		return fmt.Errorf("host path must be absolute: %q", volume)
	}

	return nil
}
