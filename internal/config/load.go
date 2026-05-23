package config

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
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

var allowedLoadBalancingPolicies = map[string]struct{}{
	"random":         {},
	"first":          {},
	"round_robin":    {},
	"least_conn":     {},
	"ip_hash":        {},
	"client_ip_hash": {},
}

func Load(path string) (File, error) {
	var file File

	content, err := os.ReadFile(path)
	if err != nil {
		return file, err
	}
	err = yaml.UnmarshalWithOptions(content, &file, yaml.DisallowUnknownField())
	if err != nil {
		return file, err
	}
	file.Normalize()
	err = file.Validate()
	if err != nil {
		return file, err
	}

	return file, nil
}

func (f File) Validate() error {
	f.Normalize()

	var errs []error

	if strings.TrimSpace(f.Name) == "" {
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

	onDemandAskByServer := map[string]string{}
	onDemandAskSeen := map[string]string{}

	for serverName, server := range f.Servers {
		if server.Host == "" {
			errs = append(errs, fmt.Errorf("servers.%s.host is required", serverName))
		}
	}

	for serviceName, service := range f.Services {
		if service.Image == "" {
			errs = append(errs, fmt.Errorf("services.%s.image is required", serviceName))
		}
		if service.Replicas < 1 {
			errs = append(errs, fmt.Errorf("services.%s.replicas must be at least 1", serviceName))
		}
		if len(service.Entrypoint) > 1 {
			errs = append(errs, fmt.Errorf("services.%s.entrypoint must contain at most one value", serviceName))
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
			if path := strings.TrimSpace(service.Caddy.Healthcheck.Path); path != "" {
				if !strings.HasPrefix(path, "/") {
					errs = append(errs, fmt.Errorf("services.%s.caddy.healthcheck.path must start with /", serviceName))
				}
				if _, err := time.ParseDuration(service.Caddy.Healthcheck.Interval); err != nil {
					errs = append(errs, fmt.Errorf("services.%s.caddy.healthcheck.interval is invalid: %w", serviceName, err))
				}
				if _, err := time.ParseDuration(service.Caddy.Healthcheck.Timeout); err != nil {
					errs = append(errs, fmt.Errorf("services.%s.caddy.healthcheck.timeout is invalid: %w", serviceName, err))
				}
			}
			policy := strings.TrimSpace(service.Caddy.LoadBalancing.Policy)
			if _, ok := allowedLoadBalancingPolicies[policy]; !ok {
				errs = append(errs, fmt.Errorf("services.%s.caddy.load_balancing.policy must be one of random, first, round_robin, least_conn, ip_hash, client_ip_hash", serviceName))
			}
			if ask := strings.TrimSpace(service.Caddy.OnDemandTLS.Ask); ask != "" {
				for _, serverName := range service.Servers {
					if current, ok := onDemandAskByServer[serverName]; ok && current != ask {
						errs = append(errs, fmt.Errorf("services.%s.caddy.on_demand_tls.ask conflicts with services.%s on server %q", serviceName, onDemandAskSeen[serverName], serverName))
					} else {
						onDemandAskByServer[serverName] = ask
						onDemandAskSeen[serverName] = serviceName
					}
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
		if len(accessory.Entrypoint) > 1 {
			errs = append(errs, fmt.Errorf("accessories.%s.entrypoint must contain at most one value", accessoryName))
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

	return errors.Join(errs...)
}

func (f *File) Normalize() {
	f.Secrets.Normalize()
	for name, service := range f.Services {
		service.Normalize()
		f.Services[name] = service
	}
}

func (s *Service) Normalize() {
	if s.Replicas == 0 {
		s.Replicas = 1
	}
	s.Build.Normalize()
	if s.Caddy != nil {
		s.Caddy.Normalize()
	}
}

func (b *Build) Normalize() {
	if strings.TrimSpace(b.Context) == "" {
		b.Context = "."
	}
	if strings.TrimSpace(b.Dockerfile) == "" {
		b.Dockerfile = "Dockerfile"
	}
}

func (c *CaddyService) Normalize() {
	if c == nil {
		return
	}
	c.LoadBalancing.Normalize()
	c.Healthcheck.Normalize()
}

func (s *Secrets) Normalize() {
	if strings.TrimSpace(s.File) == "" {
		s.File = DefaultSecretsFile
	}
	if strings.TrimSpace(s.Recipients) == "" {
		s.Recipients = DefaultRecipientsFile
	}
}

func (h *Healthcheck) Normalize() {
	if strings.TrimSpace(h.Interval) == "" {
		h.Interval = "1s"
	}
	if strings.TrimSpace(h.Timeout) == "" {
		h.Timeout = "5s"
	}
}

func (l *LoadBalancing) Normalize() {
	l.Policy = strings.TrimSpace(l.Policy)
	if l.Policy == "" {
		l.Policy = "round_robin"
	}
}

func HashData(v any) (string, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}
