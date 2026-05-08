package deploy

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// File is the top-level deploy.yaml structure.
type File struct {
	Name        string               `yaml:"name" json:"name" jsonschema:"title=Project name,description=Stable project identity used for Docker names labels networks and Caddy ids"`
	Registry    Registry             `yaml:"registry" json:"registry" jsonschema:"description=Container registry credentials and default registry server"`
	Servers     map[string]Server    `yaml:"servers" json:"servers" jsonschema:"description=SSH server groups used by services and accessories"`
	Secrets     Secrets              `yaml:"secrets" json:"secrets" jsonschema:"description=Age encrypted GitOps secrets file"`
	Caddy       Caddy                `yaml:"caddy" json:"caddy" jsonschema:"description=Global Caddy settings"`
	Deploy      Deploy               `yaml:"deploy" json:"deploy" jsonschema:"description=Deployment behavior defaults"`
	Services    map[string]Service   `yaml:"services" json:"services" jsonschema:"description=Release-managed containers"`
	Accessories map[string]Accessory `yaml:"accessories" json:"accessories" jsonschema:"description=Persistent support containers such as databases"`
}

// Registry describes registry credentials.
type Registry struct {
	Server   string `yaml:"server" json:"server" jsonschema:"description=Default registry server prepended to short service images"`
	Username string `yaml:"username" json:"username" jsonschema:"description=Registry username"`
	Password string `yaml:"password" json:"password" jsonschema:"description=Secret key or environment variable containing the registry password"`
}

// Server describes one group of SSH hosts.
type Server struct {
	Hosts []string `yaml:"hosts" json:"hosts" jsonschema:"description=SSH hosts or ~/.ssh/config aliases"`
	User  string   `yaml:"user,omitempty" json:"user,omitempty" jsonschema:"description=Optional SSH user override"`
	Port  int      `yaml:"port,omitempty" json:"port,omitempty" jsonschema:"description=Optional SSH port override"`
}

// Secrets describes the encrypted secrets file and recipient list.
type Secrets struct {
	File       string `yaml:"file" json:"file" jsonschema:"description=Age encrypted dotenv file"`
	Recipients string `yaml:"recipients,omitempty" json:"recipients,omitempty" jsonschema:"description=Age recipients file used when editing or rekeying secrets"`
}

// Caddy describes global Caddy settings.
type Caddy struct {
	Email string `yaml:"email,omitempty" json:"email,omitempty" jsonschema:"description=Optional ACME account email for Caddy"`
}

// Deploy describes default deployment behavior.
type Deploy struct {
	Order        string `yaml:"order,omitempty" json:"order,omitempty" jsonschema:"description=Host deploy order. Currently one_by_one is the intended default"`
	Timeout      string `yaml:"timeout,omitempty" json:"timeout,omitempty" jsonschema:"description=Overall per-host deploy timeout such as 120s"`
	DrainTimeout string `yaml:"drain_timeout,omitempty" json:"drain_timeout,omitempty" jsonschema:"description=Time to wait before stopping old containers after traffic switch"`
	Retain       int    `yaml:"retain,omitempty" json:"retain,omitempty" jsonschema:"description=Number of old containers to retain for rollback"`
	Rollback     bool   `yaml:"rollback,omitempty" json:"rollback,omitempty" jsonschema:"description=Enable rollback hooks on deployment failure"`
}

// Service describes a release-managed container.
type Service struct {
	Image       string            `yaml:"image" json:"image" jsonschema:"description=Container image without requiring a tag"`
	Build       Build             `yaml:"build,omitempty" json:"build,omitempty" jsonschema:"description=Optional local Docker build settings"`
	Entrypoint  []string          `yaml:"entrypoint,omitempty" json:"entrypoint,omitempty" jsonschema:"description=Optional container entrypoint override"`
	Command     []string          `yaml:"command,omitempty" json:"command,omitempty" jsonschema:"description=Optional container command override"`
	Replicas    int               `yaml:"replicas,omitempty" json:"replicas,omitempty" jsonschema:"description=Number of containers per selected host"`
	Hosts       []string          `yaml:"hosts" json:"hosts" jsonschema:"description=Server groups or explicit host aliases where this service runs"`
	Port        int               `yaml:"port,omitempty" json:"port,omitempty" jsonschema:"description=Container port used by Caddy and health checks"`
	EnvFile     string            `yaml:"env_file,omitempty" json:"env_file,omitempty" jsonschema:"description=Plain dotenv file with non-secret environment variables"`
	Env         map[string]string `yaml:"env,omitempty" json:"env,omitempty" jsonschema:"description=Inline non-secret environment variables"`
	Secrets     []string          `yaml:"secrets,omitempty" json:"secrets,omitempty" jsonschema:"description=Secret keys injected from the encrypted secrets file"`
	Volumes     []string          `yaml:"volumes,omitempty" json:"volumes,omitempty" jsonschema:"description=Docker volume mounts. Relative host paths are rejected"`
	Healthcheck Healthcheck       `yaml:"healthcheck,omitempty" json:"healthcheck,omitempty" jsonschema:"description=Optional readiness check"`
	Caddy       ServiceCaddy      `yaml:"caddy,omitempty" json:"caddy,omitempty" jsonschema:"description=Public Caddy routing for this service"`
}

// Accessory describes a persistent support container.
type Accessory struct {
	Image     string            `yaml:"image" json:"image" jsonschema:"description=Container image"`
	Hosts     []string          `yaml:"hosts" json:"hosts" jsonschema:"description=Server groups or explicit host aliases where this accessory runs"`
	Command   []string          `yaml:"command,omitempty" json:"command,omitempty" jsonschema:"description=Optional container command override"`
	EnvFile   string            `yaml:"env_file,omitempty" json:"env_file,omitempty" jsonschema:"description=Plain dotenv file with non-secret environment variables"`
	Env       map[string]string `yaml:"env,omitempty" json:"env,omitempty" jsonschema:"description=Inline non-secret environment variables"`
	Secrets   []string          `yaml:"secrets,omitempty" json:"secrets,omitempty" jsonschema:"description=Secret keys injected from the encrypted secrets file"`
	Ports     []string          `yaml:"ports,omitempty" json:"ports,omitempty" jsonschema:"description=Docker port publish expressions"`
	Volumes   []string          `yaml:"volumes,omitempty" json:"volumes,omitempty" jsonschema:"description=Docker volume mounts"`
	Protected bool              `yaml:"protected,omitempty" json:"protected,omitempty" jsonschema:"description=Protect from destructive actions unless explicitly forced"`
}

// Build describes local image build settings.
type Build struct {
	Enabled    bool   `yaml:"-" json:"-"`
	Context    string `yaml:"context,omitempty" json:"context,omitempty" jsonschema:"description=Docker build context"`
	Dockerfile string `yaml:"dockerfile,omitempty" json:"dockerfile,omitempty" jsonschema:"description=Dockerfile path"`
}

// Healthcheck describes a readiness check.
type Healthcheck struct {
	Path     string `yaml:"path,omitempty" json:"path,omitempty" jsonschema:"description=HTTP path checked inside the container"`
	Interval string `yaml:"interval,omitempty" json:"interval,omitempty" jsonschema:"description=Retry interval such as 1s"`
	Timeout  string `yaml:"timeout,omitempty" json:"timeout,omitempty" jsonschema:"description=Single check timeout such as 5s"`
}

// ServiceCaddy describes Caddy routing for a service.
type ServiceCaddy struct {
	Domains         []string     `yaml:"domains,omitempty" json:"domains,omitempty" jsonschema:"description=Domains routed to this service"`
	HTTPSRedirect   *bool        `yaml:"https_redirect,omitempty" json:"https_redirect,omitempty" jsonschema:"description=Whether HTTP should redirect to HTTPS"`
	TrustedProxies  []string     `yaml:"trusted_proxies,omitempty" json:"trusted_proxies,omitempty" jsonschema:"description=Trusted proxy presets or CIDRs"`
	ResponseTimeout string       `yaml:"response_timeout,omitempty" json:"response_timeout,omitempty" jsonschema:"description=Simple upstream response timeout"`
	OnDemandTLS     OnDemandTLS  `yaml:"on_demand_tls,omitempty" json:"on_demand_tls,omitempty" jsonschema:"description=Advanced on-demand TLS settings"`
	Headers         CaddyHeaders `yaml:"headers,omitempty" json:"headers,omitempty" jsonschema:"description=Optional response headers"`
}

// OnDemandTLS describes Caddy on-demand TLS ask endpoint.
type OnDemandTLS struct {
	Ask string `yaml:"ask,omitempty" json:"ask,omitempty" jsonschema:"description=Ask endpoint URL used by Caddy before issuing dynamic certificates"`
}

// CaddyHeaders describes simple response headers.
type CaddyHeaders struct {
	Response map[string]string `yaml:"response,omitempty" json:"response,omitempty" jsonschema:"description=Response headers set by Caddy"`
}

// UnmarshalYAML allows build: . and build: { context: ., dockerfile: Dockerfile }.
func (b *Build) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.ScalarNode {
		var context string
		err := value.Decode(&context)
		if err != nil {
			return err
		}

		b.Enabled = true
		b.Context = context
		return nil
	}

	if value.Kind == yaml.MappingNode {
		type raw Build
		var decoded raw
		err := value.Decode(&decoded)
		if err != nil {
			return err
		}

		*b = Build(decoded)
		b.Enabled = true
		return nil
	}

	return fmt.Errorf("build must be a string or object")
}
