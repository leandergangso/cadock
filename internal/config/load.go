package config

import (
	"bytes"
	"crypto/rand"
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
	"github.com/invopop/jsonschema"
	"github.com/joho/godotenv"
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
	file.baseDir = filepath.Dir(path)
	return file, file.Validate()
}

func EnsureProjectIdentity() (string, bool, error) {
	path := DefaultProjectIdentityFile
	content, err := os.ReadFile(path)
	if err == nil {
		identity := strings.TrimSpace(string(content))
		if identity == "" {
			return "", false, fmt.Errorf("project identity file %s is empty", path)
		}
		return identity, false, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", false, err
	}

	buf := make([]byte, 6)
	if _, err := rand.Read(buf); err != nil {
		return "", false, err
	}
	identity := hex.EncodeToString(buf)

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", false, err
	}
	if err := os.WriteFile(path, []byte(identity+"\n"), 0o444); err != nil {
		return "", false, err
	}

	return identity, true, nil
}

func GetProjectIdentity() (string, error) {
	path := DefaultProjectIdentityFile
	content, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("project identity file %s not found; run `cadock init`", path)
		}
		return "", err
	}
	identity := strings.TrimSpace(string(content))
	if identity == "" {
		return "", fmt.Errorf("project identity file %s is empty", path)
	}
	return identity, nil
}

func WriteJSONSchema(path string) error {
	reflector := jsonschema.Reflector{
		Anonymous:                  true,
		RequiredFromJSONSchemaTags: true,
	}
	schema := reflector.Reflect(&File{})
	content, err := json.MarshalIndent(schema, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if dir != "." {
		err = os.MkdirAll(dir, 0o755)
		if err != nil {
			return err
		}
	}
	return os.WriteFile(path, append(content, '\n'), 0o644)
}

func (f File) ReadEnvFile(path string) (map[string]string, error) {
	if path == "" {
		return map[string]string{}, nil
	}
	if !filepath.IsAbs(path) && f.baseDir != "" {
		path = filepath.Join(f.baseDir, path)
	}
	content, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	return godotenv.Parse(bytes.NewReader(content))
}

func (f File) Validate() error {
	var errs []error

	// --- if deploying existing image registry is not needed ---
	//if f.Registry.Server == "" {
	//	errs = append(errs, fmt.Errorf("registry.server is required"))
	//}
	//if f.Registry.Username == "" {
	//	errs = append(errs, fmt.Errorf("registry.username is required"))
	//}
	//if f.Registry.Password == "" {
	//	errs = append(errs, fmt.Errorf("registry.password is required"))
	//}
	if len(f.Servers) == 0 {
		errs = append(errs, fmt.Errorf("servers is required"))
	}
	if len(f.Services) == 0 {
		errs = append(errs, fmt.Errorf("services is required"))
	}
	if f.Caddy.OnDemandTLS.Endpoint == "" && len(f.Caddy.OnDemandTLS.Subjects) > 0 {
		errs = append(errs, fmt.Errorf("caddy.on_demand_tls.endpoint is required when caddy.on_demand_tls.subjects is configured"))
	}
	for i, subject := range f.Caddy.OnDemandTLS.Subjects {
		if subject == "" {
			errs = append(errs, fmt.Errorf("caddy.on_demand_tls.subjects.%d is required when on-demand TLS is configured", i))
		}
	}

	seenDomains := map[string]string{}
	for serviceName, service := range f.Services {
		if err := validateResourceName("services", serviceName); err != nil {
			errs = append(errs, err)
		}
		if service.Image == "" {
			errs = append(errs, fmt.Errorf("services.%s.image is required", serviceName))
		}
		if service.Replicas < 1 {
			errs = append(errs, fmt.Errorf("services.%s.replicas must be >= 1", serviceName))
		}
		if len(service.Entrypoint) > 1 {
			errs = append(errs, fmt.Errorf("services.%s.entrypoint can contain at most one item", serviceName))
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
				domain = strings.TrimSpace(strings.ToLower(domain))
				if domain == "" {
					errs = append(errs, fmt.Errorf("services.%s.caddy.domains.%d is required when caddy is configured", serviceName, i))
					continue
				}
				if owner, ok := seenDomains[domain]; ok {
					errs = append(errs, fmt.Errorf("services.%s.caddy.domains.%d duplicates %q used by services.%s.caddy.domains", serviceName, i, domain, owner))
					continue
				}
				seenDomains[domain] = serviceName
			}
			if service.Caddy.LoadBalancing.Policy != "" {
				switch service.Caddy.LoadBalancing.Policy {
				case "random", "first", "round_robin", "least_conn", "ip_hash", "client_ip_hash":
				default:
					errs = append(errs, fmt.Errorf("services.%s.caddy.load_balancing.policy is invalid", serviceName))
				}
			}
			if service.Caddy.LoadBalancing.Retries < 0 {
				errs = append(errs, fmt.Errorf("services.%s.caddy.load_balancing.retries must be >= 0", serviceName))
			}
			if service.Caddy.LoadBalancing.TryDuration != "" {
				if _, err := time.ParseDuration(service.Caddy.LoadBalancing.TryDuration); err != nil {
					errs = append(errs, fmt.Errorf("services.%s.caddy.load_balancing.try_duration is invalid: %w", serviceName, err))
				}
			}
			if service.Caddy.LoadBalancing.TryInterval != "" {
				if _, err := time.ParseDuration(service.Caddy.LoadBalancing.TryInterval); err != nil {
					errs = append(errs, fmt.Errorf("services.%s.caddy.load_balancing.try_interval is invalid: %w", serviceName, err))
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
		if err := validateResourceName("accessories", accessoryName); err != nil {
			errs = append(errs, err)
		}
		if accessory.Image == "" {
			errs = append(errs, fmt.Errorf("accessories.%s.image is required", accessoryName))
		}
		if len(accessory.Entrypoint) > 1 {
			errs = append(errs, fmt.Errorf("accessories.%s.entrypoint can contain at most one item", accessoryName))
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

	for serviceName := range f.Services {
		if _, ok := f.Accessories[serviceName]; ok {
			errs = append(errs, fmt.Errorf("service and accessory names must be unique across kinds: %q is used by both", serviceName))
		}
	}

	for serverName, server := range f.Servers {
		if server.Host == "" {
			errs = append(errs, fmt.Errorf("servers.%s.host is required", serverName))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("deploy.yaml validation:\n%w", errors.Join(errs...))
	}
	return nil
}

func validateResourceName(kind string, name string) error {
	if name == "" {
		return fmt.Errorf("%s name is required", kind)
	}
	first := name[0]
	if !isAlphaNum(first) {
		return fmt.Errorf("%s %q must start with a letter or digit", kind, name)
	}
	for i := 1; i < len(name); i++ {
		ch := name[i]
		if isAlphaNum(ch) || ch == '.' || ch == '-' || ch == '_' {
			continue
		}
		return fmt.Errorf("%s %q must contain only letters, digits, '.', '-', or '_'", kind, name)
	}
	return nil
}

func isAlphaNum(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9')
}
