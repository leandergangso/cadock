package config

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

type Service struct {
	Image      string            `json:"image" jsonschema:"title=Image,description=Image name. If no registry is present Cadock prefixes registry.server. Deploy uses the git SHA and rollback uses the requested tag.,example=leandergangso/my-api,minLength=1"`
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
	UpstreamPort  int          `json:"upstream_port" jsonschema:"title=Upstream port,description=Container port used by Caddy and healthchecks.,minimum=1"`
	Domains       []string     `json:"domains" jsonschema:"title=Domains,description=Domains Caddy should route to this service.,minItems=1"`
	HTTPSRedirect *bool        `json:"https_redirect,omitempty" jsonschema:"title=HTTPS redirect,description=Redirect HTTP to HTTPS. Defaults to true.,default=true"`
	OnDemandTLS   *OnDemandTLS `json:"on_demand_tls,omitempty" jsonschema:"title=On-demand TLS,description=Advanced Caddy on-demand TLS settings for custom domains."`
	Healthcheck   *Healthcheck `json:"healthcheck,omitempty" jsonschema:"title=Healthcheck,description=Optional readiness check used before switching traffic."`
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
