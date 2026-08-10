package config

type File struct {
	Registry    Registry             `json:"registry" jsonschema:"required,title=Registry,description=Container registry used for build push and remote pulls."`
	Caddy       Caddy                `json:"caddy" jsonschema:"title=Caddy,description=Global Caddy settings shared by all public services."`
	Secrets     Secrets              `json:"secrets" jsonschema:"title=Secrets,description=Age encrypted secrets configuration."`
	Servers     map[string]Server    `json:"servers" jsonschema:"required,title=Servers,description=SSH server groups. Values may be plain IP or ~/.ssh/config aliases.,minProperties=1"`
	Services    map[string]Service   `json:"services" jsonschema:"required,title=Services,description=Release-managed containers deployed on every deploy.,minProperties=1"`
	Accessories map[string]Accessory `json:"accessories" jsonschema:"title=Accessories,description=Persistent support containers managed by deploy when their config changes."`
	baseDir     string
}

type Registry struct {
	Server   string `json:"server" jsonschema:"required,title=Registry server,description=Registry hostname used to prefix images without an explicit registry.,example=ghcr.io,minLength=1"`
	Username string `json:"username" jsonschema:"required,title=Registry username,description=Username used for docker login.,minLength=1"`
	Password string `json:"password" jsonschema:"required,title=Registry password key,description=Secret key resolved from the age secrets file or local environment.,example=REGISTRY_TOKEN,minLength=1"`
}

type Secrets struct {
	File       string `json:"file" jsonschema:"title=Secrets file,description=Age-encrypted dotenv file used for registry and service secrets.,example=.cadock/production.env.age,minLength=1,default=.cadock/secrets.env.age"`
	Recipients string `json:"recipients" jsonschema:"title=Recipients file,description=Age recipients file.,example=.cadock/production.recipients,default=.cadock/recipients.txt"`
}

type Server struct {
	Host string `json:"host" jsonschema:"required,title=Host,description=SSH host or ~/.ssh/config alias.,minLength=1"`
	User string `json:"user" jsonschema:"title=SSH user,description=Optional SSH user. Usually better configured in ~/.ssh/config."`
	Port int    `json:"port" jsonschema:"title=SSH port,description=Optional SSH port. Defaults to OpenSSH config or 22.,default=22"`
}

type Service struct {
	Image      string            `json:"image" jsonschema:"required,title=Image,description=Image name. If no registry is present, Cadock prefixes registry.server to image value. Deploy builds from the current git SHA by default and can reuse an existing registry tag with --tag.,example=namespace/myimg,minLength=1"`
	Build      Build             `json:"build" jsonschema:"title=Build,description=Optional local Docker build settings. Deploy builds and pushes before remote rollout."`
	Entrypoint []string          `json:"entrypoint" jsonschema:"title=Entrypoint,description=Optional Docker entrypoint override.,maxItems=1"`
	Command    []string          `json:"command" jsonschema:"title=Command,description=Optional Docker command override."`
	Replicas   int               `json:"replicas" jsonschema:"title=Replicas,description=Desired number of service containers per server.,default=1,minimum=1"`
	Servers    []string          `json:"servers" jsonschema:"required,title=Servers,description=Server groups this service should run on.,minItems=1"`
	EnvFile    string            `json:"env_file" jsonschema:"title=Env file,description=Plain dotenv file with non-secret runtime env values.,example=.env"`
	EnvMap     map[string]string `json:"env" jsonschema:"title=Inline env,description=Small non-secret runtime env overrides."`
	Secrets    []string          `json:"secrets" jsonschema:"title=Secrets,description=Secret keys to inject from the root secrets file."`
	Volumes    []Volume          `json:"volumes" jsonschema:"title=Volumes,description=Docker volume mounts. Relative host paths are intentionally not supported."`
	Caddy      *CaddyService     `json:"caddy" jsonschema:"title=Caddy,description=Public Caddy routing for this service. Omit for private/background services."`
}

type Build struct {
	Context    string `json:"context" jsonschema:"title=Build context,description=Build context directory.,default=.,example=."`
	Dockerfile string `json:"dockerfile" jsonschema:"title=Dockerfile,description=Dockerfile path relative to build context.,default=Dockerfile,example=Dockerfile"`
}

type Caddy struct {
	OnDemandTLS OnDemandTLS `json:"on_demand_tls" jsonschema:"title=On-demand TLS,description=Global Caddy on-demand TLS settings for custom domains."`
}

type CaddyService struct {
	UpstreamPort  int                `json:"upstream_port" jsonschema:"required,title=Upstream port,description=Container port used by Caddy and deploy-time healthchecks.,minimum=1"`
	Domains       []string           `json:"domains" jsonschema:"required,title=Domains,description=Domains Caddy should route to this service.,minItems=1"`
	LoadBalancing LoadBalancing      `json:"load_balancing" jsonschema:"title=Load balancing,description=Optional reverse_proxy load balancing behavior when multiple upstreams are configured."`
	Healthcheck   Healthcheck        `json:"healthcheck" jsonschema:"title=Healthcheck,description=Optional HTTP check used for deploy readiness and Caddy active health checks."`
	BasicAuth     []BasicAuthAccount `json:"basic_auth,omitempty" jsonschema:"title=Basic Auth Accounts,description=Optional list of credentials required to access this service."`
	FlushInterval string             `json:"flush_interval,omitempty" jsonschema:"title=Flush Interval,description=Optional Caddy reverse_proxy flush_interval (e.g. -1 for no buffering or a duration like 100ms).,default="`
	//SSLRedirect    bool             `json:"ssl_redirect" jsonschema:"title=SSL Redirect,description=Optional flag to control automatic HTTP to HTTPS redirection.,default=true"`
	//ForwardHeaders bool             `json:"forward_headers" jsonschema:"title=Forward Headers,description=Optional flag to inject X-Forwarded-* proxy headers.,default=true"`
}

type LoadBalancing struct {
	Policy      string `json:"policy" jsonschema:"title=Selection policy,description=Caddy reverse_proxy selection policy.,enum=random,enum=first,enum=round_robin,enum=least_conn,enum=ip_hash,enum=client_ip_hash"`
	Retries     int    `json:"retries" jsonschema:"title=Retries,description=Number of upstream reselection attempts per request.,minimum=0"`
	TryDuration string `json:"try_duration" jsonschema:"title=Try duration,description=How long to keep retrying upstream selection.,example=5s"`
	TryInterval string `json:"try_interval" jsonschema:"title=Try interval,description=Delay between upstream selection attempts.,example=250ms"`
}

type OnDemandTLS struct {
	Endpoint string   `json:"endpoint" jsonschema:"required,title=Permission endpoint,description=HTTP endpoint Caddy calls to approve on-demand TLS certificate issuance.,minLength=1"`
	Subjects []string `json:"subjects" jsonschema:"title=Subjects,description=Optional TLS subjects allowed to use on-demand issuance."`
}

type Healthcheck struct {
	Path     string `json:"path" jsonschema:"title=HTTP path,description=HTTP path checked before traffic is switched.,example=/up,minLength=1"`
	Interval string `json:"interval" jsonschema:"title=Interval,description=Delay between healthcheck attempts.,default=30s,example=1s"`
	Timeout  string `json:"timeout" jsonschema:"title=Timeout,description=Timeout for each healthcheck request.,default=5s,example=5s"`
}

type BasicAuthAccount struct {
	Username string `json:"username" jsonschema:"title=Username,description=The username for basic authentication.,example=admin,minLength=1"`
	Password string `json:"password" jsonschema:"title=Password,description=The pre-hashed bcrypt password for authentication.,example=$2a$14$...,minLength=1"`
}

type Accessory struct {
	Image      string            `json:"image" jsonschema:"required,title=Image,description=Accessory image.,example=postgres:18,minLength=1"`
	Servers    []string          `json:"servers" jsonschema:"required,title=Servers,description=Server groups this accessory should run on.,minItems=1"`
	Entrypoint []string          `json:"entrypoint" jsonschema:"title=Entrypoint,description=Optional Docker entrypoint override.,maxItems=1"`
	Command    []string          `json:"command" jsonschema:"title=Command,description=Optional Docker command override."`
	Ports      []string          `json:"ports" jsonschema:"title=Ports,description=Docker-style host port mappings. Bind databases to private or loopback interfaces.,example=127.0.0.1:5432:5432"`
	EnvFile    string            `json:"env_file" jsonschema:"title=Env file,description=Plain dotenv file with non-secret runtime env values.,example=.env"`
	Env        map[string]string `json:"env" jsonschema:"title=Inline env,description=Small non-secret runtime env overrides."`
	Secrets    []string          `json:"secrets" jsonschema:"title=Secrets,description=Secret keys to inject from the root secrets file."`
	Volumes    []Volume          `json:"volumes" jsonschema:"title=Volumes,description=Docker volume mounts. Relative host paths are intentionally not supported."`
}

type Volume struct {
	Target string `json:"target" jsonschema:"required,title=Target,description=Target path in container to mount.,minLength=1"`
}
