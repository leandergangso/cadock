package config

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/goccy/go-yaml"
)

const (
	DefaultCadockDir      = ".cadock"
	DefaultDeployPath     = "deploy.yaml"
	DefaultSchemaPath     = ".cadock/schema.json"
	DefaultGitignorePath  = ".cadock/.gitignore"
	DefaultSecretsFile    = ".cadock/secrets.env.age"
	DefaultRecipientsFile = ".cadock/recipients.txt"
)

func Load(path string) (File, error) {
	file := defaultFile()

	content, err := os.ReadFile(path)
	if err != nil {
		return file, err
	}
	err = yaml.UnmarshalWithOptions(content, &file, yaml.DisallowUnknownField())
	if err != nil {
		return file, err
	}
	file.BaseDir = filepath.Dir(path)
	return file, file.Validate()
}

func (f File) Validate() error {
	var errs []error

	if f.Name == "" {
		errs = append(errs, fmt.Errorf("name is required"))
	}
	if f.Registry.Server == "" {
		errs = append(errs, fmt.Errorf("registry.server is required"))
	}
	if f.Registry.Username == "" {
		errs = append(errs, fmt.Errorf("registry.username is required"))
	}
	if f.Registry.Password == "" {
		errs = append(errs, fmt.Errorf("registry.password is required"))
	}
	if len(f.Servers) == 0 {
		errs = append(errs, fmt.Errorf("servers is required"))
	}
	if len(f.Services) == 0 {
		errs = append(errs, fmt.Errorf("services is required"))
	}
	if f.Caddy.OnDemandTLS.Endpoint != "" && len(f.Caddy.OnDemandTLS.Subjects) == 0 {
		errs = append(errs, fmt.Errorf("caddy.on_demand_tls.subjects is required when caddy.on_demand_tls.endpoint is configured"))
	}
	if f.Caddy.OnDemandTLS.Endpoint == "" && len(f.Caddy.OnDemandTLS.Subjects) > 0 {
		errs = append(errs, fmt.Errorf("caddy.on_demand_tls.endpoint is required when caddy.on_demand_tls.subjects is configured"))
	}
	for i, subject := range f.Caddy.OnDemandTLS.Subjects {
		if subject == "" {
			errs = append(errs, fmt.Errorf("caddy.on_demand_tls.subjects.%d is required when on-demand TLS is configured", i))
		}
	}

	for serviceName, service := range f.Services {
		if service.Image == "" {
			errs = append(errs, fmt.Errorf("services.%s.image is required", serviceName))
		}
		if len(service.Servers) == 0 {
			errs = append(errs, fmt.Errorf("services.%s.servers is required", serviceName))
		}
		seenServers := map[string]struct{}{}
		for _, serverName := range service.Servers {
			if _, ok := seenServers[serverName]; ok {
				errs = append(errs, fmt.Errorf("services.%s.servers contains duplicate server %q", serviceName, serverName))
				continue
			}
			seenServers[serverName] = struct{}{}
			if _, ok := f.Servers[serverName]; !ok {
				errs = append(errs, fmt.Errorf("services.%s.servers references unknown server %q", serviceName, serverName))
			}
		}
		if service.Caddy != nil {
			if service.Caddy.UpstreamPort <= 0 {
				errs = append(errs, fmt.Errorf("services.%s.caddy.upstream_port is required", serviceName))
			}
			if len(service.Caddy.Domains) == 0 {
				errs = append(errs, fmt.Errorf("services.%s.caddy.domains is required", serviceName))
			}
			for i, domain := range service.Caddy.Domains {
				if domain == "" {
					errs = append(errs, fmt.Errorf("services.%s.caddy.domains.%d is required when caddy is configured", serviceName, i))
				}
			}
			if service.Caddy.Healthcheck.Path != "" {
				if !strings.HasPrefix(service.Caddy.Healthcheck.Path, "/") {
					errs = append(errs, fmt.Errorf("services.%s.caddy.healthcheck.path must start with /", serviceName))
				}
				if _, err := time.ParseDuration(service.Caddy.Healthcheck.Interval); err != nil {
					errs = append(errs, fmt.Errorf("services.%s.caddy.healthcheck.interval is invalid: %w", serviceName, err))
				}
				if _, err := time.ParseDuration(service.Caddy.Healthcheck.Timeout); err != nil {
					errs = append(errs, fmt.Errorf("services.%s.caddy.healthcheck.timeout is invalid: %w", serviceName, err))
				}
			}
		}
		for i, volume := range service.Volumes {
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
		if accessory.Image == "" {
			errs = append(errs, fmt.Errorf("accessories.%s.image is required", accessoryName))
		}
		if len(accessory.Servers) == 0 {
			errs = append(errs, fmt.Errorf("accessories.%s.servers is required", accessoryName))
		}
		seenServers := map[string]struct{}{}
		for _, serverName := range accessory.Servers {
			if _, ok := seenServers[serverName]; ok {
				errs = append(errs, fmt.Errorf("accessories.%s.servers contains duplicate server %q", accessoryName, serverName))
				continue
			}
			seenServers[serverName] = struct{}{}
			if _, ok := f.Servers[serverName]; !ok {
				errs = append(errs, fmt.Errorf("accessories.%s.servers references unknown server %q", accessoryName, serverName))
			}
		}
		for i, volume := range accessory.Volumes {
			if volume.Target == "" {
				errs = append(errs, fmt.Errorf("accessories.%s.volumes.%d.target is required when volume is configured", accessoryName, i))
				continue
			}
			if !path.IsAbs(volume.Target) {
				errs = append(errs, fmt.Errorf("accessories.%s.volumes.%d.target is not an absolute path", accessoryName, i))
			}
		}
	}

	for serverName, server := range f.Servers {
		if server.Host == "" {
			errs = append(errs, fmt.Errorf("servers.%s.host is required", serverName))
		}
	}

	return errors.Join(errs...)
}

func HashData(v any) (string, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}
