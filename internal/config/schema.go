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

const DefaultCadockDir = ".cadock"
const DefaultDeployPath = "deploy.yaml"
const DefaultSchemaPath = ".cadock/schema.json"
const DefaultGitignorePath = ".cadock/.gitignore"
const DefaultSecretsFile = ".cadock/secrets.env.age"
const DefaultRecipientsFile = ".cadock/recipients.txt"

type File struct {
	Name        string                `json:"name" jsonschema:"title=Project name,description=Stable project identity used for Docker names and Caddy IDs.,minLength=1"`
	Registry    Registry              `json:"registry" jsonschema:"title=Registry,description=Container registry used for build push and remote pulls."`
	Servers     map[string]*Server    `json:"servers" jsonschema:"title=Servers,description=SSH server groups. Values may be plain IP or ~/.ssh/config aliases.,minProperties=1"`
	Secrets     *Secrets              `json:"secrets,omitempty" jsonschema:"title=Secrets,description=Age encrypted secrets configuration."`
	Services    map[string]*Service   `json:"services" jsonschema:"title=Services,description=Release-managed containers deployed on every deploy.,minProperties=1"`
	Accessories map[string]*Accessory `json:"accessories,omitempty" jsonschema:"title=Accessories,description=Persistent support containers managed by deploy when their config changes."`
}

type Registry struct {
	Server   string `json:"server" jsonschema:"title=Registry server,description=Registry hostname used to prefix images without an explicit registry.,example=ghcr.io,minLength=1"`
	Username string `json:"username" jsonschema:"title=Registry username,description=Username used for docker login.,minLength=1"`
	Password string `json:"password" jsonschema:"title=Registry password key,description=Secret key resolved from the age secrets file or local environment.,example=REGISTRY_TOKEN,minLength=1"`
}

type Server struct {
	Host string `json:"host" jsonschema:"title=Host,description=SSH host or ~/.ssh/config aliase.,minLength=1"`
	User string `json:"user,omitempty" jsonschema:"title=SSH user,description=Optional SSH user. Usually better configured in ~/.ssh/config."`
	Port int    `json:"port,omitempty" jsonschema:"title=SSH port,description=Optional SSH port. Defaults to OpenSSH config or 22.,default=22"`
}

type Secrets struct {
	File       string `json:"file" jsonschema:"title=Secrets file,description=Age-encrypted dotenv file used for registry and service secrets.,example=.cadock/production.env.age,minLength=1"`
	Recipients string `json:"recipients,omitempty" jsonschema:"title=Recipients file,description=Age recipients file. If omitted Cadock can infer it from the secrets file path.,example=.cadock/production.recipients"`
}

type SecretPaths struct {
	SecretsFile    string
	RecipientsFile string
}

type Service struct {
	Image      string            `json:"image" jsonschema:"title=Image,description=Image name. If no registry is present Cadock prefixes registry.server. Deploy builds from the current git SHA by default and can reuse an existing registry tag with --tag.,example=leandergangso/my-api,minLength=1"`
	Build      *Build            `json:"build,omitempty" jsonschema:"title=Build,description=Optional local Docker build settings. Deploy builds and pushes before remote rollout."`
	Entrypoint []string          `json:"entrypoint,omitempty" jsonschema:"title=Entrypoint,description=Optional Docker entrypoint override."`
	Command    []string          `json:"command,omitempty" jsonschema:"title=Command,description=Optional Docker command override."`
	Replicas   int               `json:"replicas,omitempty" jsonschema:"title=Replicas,description=Desired number of service containers per server.,default=1,minimum=1"`
	Servers    []string          `json:"servers" jsonschema:"title=Servers,description=Server groups this service should run on.,minItems=1"`
	EnvFile    string            `json:"env_file,omitempty" jsonschema:"title=Env file,description=Plain dotenv file with non-secret runtime env values."`
	Env        map[string]string `json:"env,omitempty" jsonschema:"title=Inline env,description=Small non-secret runtime env overrides."`
	Secrets    []string          `json:"secrets,omitempty" jsonschema:"title=Secrets,description=Secret keys to inject from the root secrets file."`
	Volumes    []*Volume         `json:"volumes,omitempty" jsonschema:"title=Volumes,description=Docker volume mounts. Relative host paths are intentionally not supported."`
	Caddy      *CaddyService     `json:"caddy,omitempty" jsonschema:"title=Caddy,description=Public Caddy routing for this service. Omit for private/background services."`
}

type Build struct {
	Context    string `json:"context,omitempty" jsonschema:"title=Build context,description=Build context directory.,default=.,example=."`
	Dockerfile string `json:"dockerfile,omitempty" jsonschema:"title=Dockerfile,description=Dockerfile path relative to build context.,default=Dockerfile,example=Dockerfile"`
}

type CaddyService struct {
	UpstreamPort  int            `json:"upstream_port" jsonschema:"title=Upstream port,description=Container port used by Caddy and deploy-time healthchecks.,minimum=1"`
	Domains       []string       `json:"domains" jsonschema:"title=Domains,description=Domains Caddy should route to this service.,minItems=1"`
	LoadBalancing *LoadBalancing `json:"load_balancing,omitempty" jsonschema:"title=Load balancing,description=Optional reverse_proxy load balancing behavior when multiple upstreams are configured."`
	OnDemandTLS   *OnDemandTLS   `json:"on_demand_tls,omitempty" jsonschema:"title=On-demand TLS,description=Advanced Caddy on-demand TLS settings for custom domains."`
	Healthcheck   *Healthcheck   `json:"healthcheck,omitempty" jsonschema:"title=Healthcheck,description=Optional HTTP check used for deploy readiness and Caddy active health checks."`
}

type LoadBalancing struct {
	Policy      string `json:"policy,omitempty" jsonschema:"title=Selection policy,description=Caddy reverse_proxy selection policy. Use a policy suitable for multiple replicas, such as random, first, round_robin, least_conn, ip_hash, or client_ip_hash."`
	Retries     int    `json:"retries,omitempty" jsonschema:"title=Retries,description=Number of upstream reselection attempts per request.,minimum=0"`
	TryDuration string `json:"try_duration,omitempty" jsonschema:"title=Try duration,description=How long to keep retrying upstream selection.,example=5s"`
	TryInterval string `json:"try_interval,omitempty" jsonschema:"title=Try interval,description=Delay between upstream selection attempts.,example=250ms"`
}

type OnDemandTLS struct {
	Ask string `json:"ask" jsonschema:"title=Ask endpoint,description=Endpoint Caddy calls to approve on-demand TLS certificate issuance.,minLength=1"`
}

type Healthcheck struct {
	Path     string `json:"path" jsonschema:"title=HTTP path,description=HTTP path checked before traffic is switched.,example=/up,minLength=1"`
	Interval string `json:"interval,omitempty" jsonschema:"title=Interval,description=Delay between healthcheck attempts.,default=1s,example=1s"`
	Timeout  string `json:"timeout,omitempty" jsonschema:"title=Timeout,description=Timeout for each healthcheck request.,default=5s,example=5s"`
}

type Accessory struct {
	Image      string            `json:"image" jsonschema:"title=Image,description=Accessory image.,example=postgres:18,minLength=1"`
	Servers    []string          `json:"servers" jsonschema:"title=Servers,description=Server groups this accessory should run on.,minItems=1"`
	Entrypoint []string          `json:"entrypoint,omitempty" jsonschema:"title=Entrypoint,description=Optional Docker entrypoint override."`
	Command    []string          `json:"command,omitempty" jsonschema:"title=Command,description=Optional Docker command override."`
	Ports      []string          `json:"ports,omitempty" jsonschema:"title=Ports,description=Docker-style host port mappings. Bind databases to private or loopback interfaces."`
	EnvFile    string            `json:"env_file,omitempty" jsonschema:"title=Env file,description=Plain dotenv file with non-secret runtime env values."`
	Env        map[string]string `json:"env,omitempty" jsonschema:"title=Inline env,description=Small non-secret runtime env overrides."`
	Secrets    []string          `json:"secrets,omitempty" jsonschema:"title=Secrets,description=Secret keys to inject from the root secrets file."`
	Volumes    []*Volume         `json:"volumes,omitempty" jsonschema:"title=Volumes,description=Docker volume mounts. Relative host paths are intentionally not supported."`
}

type Volume struct {
	Target string `json:"target" jsonschema:"title=Target,description=Target path in container to mount.,minLength=1"`
	Name   string `json:"name,omitempty" jsonschema:"title=Name,description=Name to use for volume. If omitted, a deterministic name is generated.,minLength=1"`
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
	err = file.Validate()
	if err != nil {
		return file, err
	}

	return file, nil
}

func (f File) Validate() error {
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
			if service.Caddy.OnDemandTLS != nil && strings.TrimSpace(service.Caddy.OnDemandTLS.Ask) == "" {
				errs = append(errs, fmt.Errorf("services.%s.caddy.on_demand_tls.ask is required when on_demand_tls is configured", serviceName))
			}
			if service.Caddy.Healthcheck != nil {
				path := strings.TrimSpace(service.Caddy.Healthcheck.Path)
				if path == "" {
					errs = append(errs, fmt.Errorf("services.%s.caddy.healthcheck.path is required when healthcheck is configured", serviceName))
				} else if !strings.HasPrefix(path, "/") {
					errs = append(errs, fmt.Errorf("services.%s.caddy.healthcheck.path must start with /", serviceName))
				}
				if _, err := time.ParseDuration(service.Caddy.Healthcheck.Interval); err != nil {
					errs = append(errs, fmt.Errorf("services.%s.caddy.healthcheck.interval is invalid: %w", serviceName, err))
				}
				if _, err := time.ParseDuration(service.Caddy.Healthcheck.Timeout); err != nil {
					errs = append(errs, fmt.Errorf("services.%s.caddy.healthcheck.timeout is invalid: %w", serviceName, err))
				}
			}
			for _, serverName := range service.Servers {
				if service.Caddy.OnDemandTLS != nil {
					ask := strings.TrimSpace(service.Caddy.OnDemandTLS.Ask)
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

func HashData(v any) (string, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

func ResolveSecretPaths(configFile string) (SecretPaths, error) {
	paths := SecretPaths{
		SecretsFile:    DefaultSecretsFile,
		RecipientsFile: DefaultRecipientsFile,
	}

	if configFile == "" {
		return paths, nil
	}

	content, err := os.ReadFile(configFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return paths, nil
		}
		return SecretPaths{}, err
	}

	var file struct {
		Secrets *struct {
			File       string `json:"file"`
			Recipients string `json:"recipients"`
		} `json:"secrets"`
	}

	if err := yaml.Unmarshal(content, &file); err != nil {
		return SecretPaths{}, err
	}

	if file.Secrets == nil {
		return paths, nil
	}
	if file.Secrets.File != "" {
		paths.SecretsFile = file.Secrets.File
	}
	if file.Secrets.Recipients != "" {
		paths.RecipientsFile = file.Secrets.Recipients
	}

	return paths, nil
}

func VolumeName(project string, ownerKind string, ownerName string, target string) string {
	normalizedTarget := path.Clean(strings.TrimSpace(target))
	if normalizedTarget == "." || normalizedTarget == "/" {
		normalizedTarget = strings.TrimSpace(target)
	}

	base := strings.Join([]string{
		"cadock",
		project,
		ownerKind,
		ownerName,
		strings.TrimPrefix(normalizedTarget, "/"),
	}, "-")
	base = normalizeVolumeName(base)

	sum := sha256.Sum256([]byte(project + "\x00" + ownerKind + "\x00" + ownerName + "\x00" + normalizedTarget))
	return base + "-" + hex.EncodeToString(sum[:])[:12]
}

func normalizeVolumeName(value string) string {
	value = strings.ToLower(value)

	var builder strings.Builder
	builder.Grow(len(value))

	lastDash := false
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
			builder.WriteRune(r)
			lastDash = false
		case r >= '0' && r <= '9':
			builder.WriteRune(r)
			lastDash = false
		case r == '_' || r == '.':
			builder.WriteRune(r)
			lastDash = false
		default:
			if !lastDash {
				builder.WriteByte('-')
				lastDash = true
			}
		}
	}

	name := strings.Trim(builder.String(), "-.")
	if name == "" {
		return "cadock-volume"
	}
	return name
}
