package config

// File is the root deploy.yaml schema.
//
// It describes one complete deployment environment. Cadock intentionally avoids
// merging multiple deploy files or target inheritance in v1.
type File struct {
	Name        string                `json:"name" jsonschema:"title=Project name,description=Stable project identity used for Docker names Caddy IDs and labels."`
	Registry    Registry              `json:"registry" jsonschema:"title=Registry,description=Container registry used for build push and remote pulls."`
	Servers     map[string]*Server    `json:"servers" jsonschema:"title=Servers,description=SSH server groups. Host values may be plain hosts or ~/.ssh/config aliases."`
	Secrets     *Secrets              `json:"secrets,omitempty" jsonschema:"title=Secrets,description=Age encrypted secrets configuration."`
	Caddy       *CaddyGlobal          `json:"caddy,omitempty" jsonschema:"title=Caddy,description=Global Caddy settings."`
	Deploy      *Deploy               `json:"deploy,omitempty" jsonschema:"title=Deploy settings,description=Optional deployment behavior defaults."`
	Services    map[string]*Service   `json:"services" jsonschema:"title=Services,description=Release-managed containers deployed on every deploy."`
	Accessories map[string]*Accessory `json:"accessories,omitempty" jsonschema:"title=Accessories,description=Persistent support containers managed separately from normal deploys."`
}

// Registry configures image registry auth.
type Registry struct {
	Server   string `json:"server" jsonschema:"title=Registry server,description=Registry hostname used to prefix images without an explicit registry.,example=ghcr.io"`
	Username string `json:"username" jsonschema:"title=Registry username,description=Username used for docker login."`
	Password string `json:"password" jsonschema:"title=Registry password key,description=Secret key resolved from the age secrets file or local environment.,example=REGISTRY_PASSWORD"`
}

// Server describes a group of SSH hosts.
type Server struct {
	Hosts []string `json:"hosts" jsonschema:"title=Hosts,description=SSH hosts or ~/.ssh/config aliases."`
	User  string   `json:"user,omitempty" jsonschema:"title=SSH user,description=Optional SSH user. Usually better configured in ~/.ssh/config."`
	Port  int      `json:"port,omitempty" jsonschema:"title=SSH port,description=Optional SSH port. Defaults to OpenSSH config or 22.,default=22"`
}

// Secrets configures the encrypted secrets file and optional age recipients file.
type Secrets struct {
	File       string `json:"file" jsonschema:"title=Secrets file,description=Age-encrypted dotenv file used for registry and service secrets.,example=.cadock/production.env.age"`
	Recipients string `json:"recipients,omitempty" jsonschema:"title=Recipients file,description=Age recipients file. If omitted Cadock can infer it from the secrets file path.,example=.cadock/production.recipients"`
}

// CaddyGlobal configures global Caddy settings.
type CaddyGlobal struct {
	Email string `json:"email,omitempty" jsonschema:"title=ACME email,description=Optional email for ACME account registration and certificate notices."`
	//Admin string `json:"admin,omitempty" jsonschema:"title=ACME email,description=Optional email for ACME account registration and certificate notices.,default=http://127.0.0.1:2019"`
}

// Deploy contains optional deploy defaults.
type Deploy struct {
	//Order        string `json:"order,omitempty" jsonschema:"title=Deploy order,description=How Cadock deploys across multiple hosts.,enum=one_by_one,enum=parallel,default=one_by_one"`
	Timeout      string `json:"timeout,omitempty" jsonschema:"title=Deploy timeout,description=Maximum time allowed for a deploy operation.,default=120s,example=120s"`
	DrainTimeout string `json:"drain_timeout,omitempty" jsonschema:"title=Drain timeout,description=How long to wait after switching traffic before stopping the old container.,default=30s,example=30s"`
	Retain       int    `json:"retain,omitempty" jsonschema:"title=Retained containers,description=Number of old containers to keep for rollback.,default=3"`
	Rollback     *bool  `json:"rollback,omitempty" jsonschema:"title=Rollback on failure,description=Undo successful steps if a deploy fails.,default=true"`
}

// Service is a release-managed container.
type Service struct {
	Image       string            `json:"image" jsonschema:"title=Image,description=Image name. If no registry is present Cadock prefixes registry.server. If no tag is present Cadock uses --tag or the git SHA.,example=leandergangso/my-api"`
	Build       Build             `json:"build" jsonschema:"title=Build,description=Optional local Docker build settings. Deploy builds and pushes before remote rollout."`
	Entrypoint  []string          `json:"entrypoint,omitempty" jsonschema:"title=Entrypoint,description=Optional Docker entrypoint override."`
	Command     []string          `json:"command,omitempty" jsonschema:"title=Command,description=Optional Docker command override."`
	Replicas    int               `json:"replicas,omitempty" jsonschema:"title=Replicas,description=Desired number of service containers spread across selected hosts.,default=1"`
	Hosts       []string          `json:"hosts" jsonschema:"title=Hosts,description=Server groups this service should run on."`
	Ports       []*Port           `json:"ports,omitempty" jsonschema:"title=Ports,description=Container ports used by Caddy and healthchecks."`
	EnvFile     string            `json:"env_file,omitempty" jsonschema:"title=Env file,description=Plain dotenv file with non-secret runtime env values."`
	Env         map[string]string `json:"env,omitempty" jsonschema:"title=Inline env,description=Small non-secret runtime env overrides."`
	Secrets     []string          `json:"secrets,omitempty" jsonschema:"title=Secrets,description=Secret keys to inject from the root secrets file."`
	Volumes     []*Volume         `json:"volumes,omitempty" jsonschema:"title=Volumes,description=Docker volume mounts. Relative host paths are intentionally not supported."`
	Caddy       *CaddyService     `json:"caddy,omitempty" jsonschema:"title=Caddy,description=Public Caddy routing for this service. Omit for private/background services."`
	Healthcheck *Healthcheck      `json:"healthcheck,omitempty" jsonschema:"title=Healthcheck,description=Optional readiness check used before switching traffic."`
}

type Port struct {
	//Name string  `json:"target,omitempty" jsonschema:"title=Target,description=Target port in container."`
	Target int  `json:"target,omitempty" jsonschema:"title=Target,description=Target port in container."`
	Public bool `json:"public,omitempty" jsonschema:"title=Public,description=Whether to expose through Caddy or not."`
}

// Build configures local Docker build.
type Build struct {
	Context    string `json:"context,omitempty" jsonschema:"title=Build context,description=Build context directory.,default=.,example=."`
	Dockerfile string `json:"dockerfile,omitempty" jsonschema:"title=Dockerfile,description=Dockerfile path relative to build context.,default=Dockerfile,example=Dockerfile"`
}

// CaddyService configures public routing for a service.
type CaddyService struct {
	//Admin string `json:"admin,omitempty" jsonschema:"title=ACME email,description=Optional email for ACME account registration and certificate notices.,default=http://127.0.0.1:2019"`
	Domains         []string     `json:"domains" jsonschema:"title=Domains,description=Domains Caddy should route to this service."`
	HTTPSRedirect   *bool        `json:"https_redirect,omitempty" jsonschema:"title=HTTPS redirect,description=Redirect HTTP to HTTPS. Defaults to true.,default=true"`
	TrustedProxies  []string     `json:"trusted_proxies,omitempty" jsonschema:"title=Trusted proxies,description=Trusted proxy presets or CIDR ranges. Useful behind Cloudflare."`
	ResponseTimeout string       `json:"response_timeout,omitempty" jsonschema:"title=Response timeout,description=Optional upstream response timeout.,example=10s"`
	OnDemandTLS     *OnDemandTLS `json:"on_demand_tls,omitempty" jsonschema:"title=On-demand TLS,description=Advanced Caddy on-demand TLS settings for SaaS/custom domains."`
}

// OnDemandTLS configures Caddy on-demand TLS.
type OnDemandTLS struct {
	Ask string `json:"ask" jsonschema:"title=Ask endpoint,description=Endpoint Caddy calls to approve on-demand TLS certificate issuance."`
}

// Healthcheck configures readiness checks.
type Healthcheck struct {
	Path     string `json:"path" jsonschema:"title=HTTP path,description=HTTP path checked before traffic is switched.,example=/up"`
	Interval string `json:"interval,omitempty" jsonschema:"title=Interval,description=Delay between healthcheck attempts.,default=1s,example=1s"`
	Timeout  string `json:"timeout,omitempty" jsonschema:"title=Timeout,description=Timeout for each healthcheck request.,default=5s,example=5s"`
}

// Accessory is a persistent support container.
type Accessory struct {
	Image   string            `json:"image" jsonschema:"title=Image,description=Accessory image.,example=postgres:18"`
	Hosts   []string          `json:"hosts" jsonschema:"title=Hosts,description=Server groups this accessory should run on."`
	Command []string          `json:"command,omitempty" jsonschema:"title=Command,description=Optional Docker command override."`
	Ports   []string          `json:"ports,omitempty" jsonschema:"title=Ports,description=Docker-style host port mappings. Bind databases to private or loopback interfaces."`
	EnvFile string            `json:"env_file,omitempty" jsonschema:"title=Env file,description=Plain dotenv file with non-secret runtime env values."`
	Env     map[string]string `json:"env,omitempty" jsonschema:"title=Inline env,description=Small non-secret runtime env overrides."`
	Secrets []string          `json:"secrets,omitempty" jsonschema:"title=Secrets,description=Secret keys to inject from the root secrets file."`
	Volumes []*Volume         `json:"volumes,omitempty" jsonschema:"title=Volumes,description=Docker volume mounts. Relative host paths are intentionally not supported."`
}

type Volume struct {
	Target string `json:"target,omitempty" jsonschema:"title=Target,description=Target path in container to mount."`
	Name   string `json:"name,omitempty" jsonschema:"title=Name,description=Name to use for volume, if comitted a generated name will be used."`
	//Backup bool/string   `json:"backup,omitempty" jsonschema:"title=Backup,description=Whether to backup volume to given backup provider."`
}
