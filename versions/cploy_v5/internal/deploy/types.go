package deploy

// File is the root deploy.yaml document.
type File struct {
	Schema   string            `yaml:"$schema,omitempty" json:"$schema,omitempty" jsonschema:"description=Optional JSON Schema URL used by editors for autocomplete."`
	Name     string            `yaml:"name" json:"name" jsonschema:"required,pattern=^[a-zA-Z0-9][a-zA-Z0-9_-]*$,description=Project name. Used for Docker labels, container names and Caddy route IDs."`
	Registry Registry          `yaml:"registry" json:"registry" jsonschema:"required,description=Container registry used by all target services and accessories."`
	Deploy   Deploy            `yaml:"deploy,omitempty" json:"deploy,omitempty" jsonschema:"description=Global deploy behavior. Intentionally narrow; no arbitrary lifecycle hooks."`
	Targets  map[string]Target `yaml:"targets" json:"targets" jsonschema:"required,description=Deploy targets such as production and staging."`
}

type Registry struct {
	Server   string `yaml:"server" json:"server" jsonschema:"required,description=Registry hostname. Example: ghcr.io."`
	Username string `yaml:"username" json:"username" jsonschema:"required,description=Registry username. Stored as a literal."`
	Password string `yaml:"password" json:"password" jsonschema:"required,description=Reference to an encrypted secret key or local environment variable. Raw password literals are not supported."`
}

type Deploy struct {
	Order        string   `yaml:"order,omitempty" json:"order,omitempty" jsonschema:"enum=one_by_one,enum=parallel,default=one_by_one,description=How to deploy a service across multiple servers."`
	Timeout      Duration `yaml:"timeout,omitempty" json:"timeout,omitempty" jsonschema:"type=string,default=120s,description=Maximum time for a deploy step."`
	DrainTimeout Duration `yaml:"drain_timeout,omitempty" json:"drain_timeout,omitempty" jsonschema:"type=string,default=30s,description=How long old containers stay alive after traffic switches."`
	Retain       int      `yaml:"retain,omitempty" json:"retain,omitempty" jsonschema:"default=3,minimum=0,description=Old containers/images to retain."`
	Rollback     *bool    `yaml:"rollback,omitempty" json:"rollback,omitempty" jsonschema:"default=true,description=Switch Caddy back if verification fails."`
}

type Target struct {
	Secrets     SecretFile           `yaml:"secrets" json:"secrets" jsonschema:"required,description=age-encrypted dotenv file for this target."`
	Servers     map[string]Server    `yaml:"servers" json:"servers" jsonschema:"required,description=Keyed VPS definitions. Services reference these keys."`
	Services    map[string]Service   `yaml:"services" json:"services" jsonschema:"required,description=Release-managed containers deployed on every release."`
	Accessories map[string]Accessory `yaml:"accessories,omitempty" json:"accessories,omitempty" jsonschema:"description=Persistent support containers changed rarely."`
}

type SecretFile struct {
	File       string   `yaml:"file" json:"file" jsonschema:"required,description=Path to age-encrypted dotenv file."`
	Recipients []string `yaml:"recipients,omitempty" json:"recipients,omitempty" jsonschema:"description=age recipients used when encrypting or rekeying this target's secrets."`
}

type Server struct {
	Host         string `yaml:"host" json:"host" jsonschema:"required,description=SSH host, IP address, DNS name, or ~/.ssh/config alias. Example: services."`
	User         string `yaml:"user,omitempty" json:"user,omitempty" jsonschema:"description=SSH username. Defaults to current local user."`
	SSHPort      int    `yaml:"ssh_port,omitempty" json:"ssh_port,omitempty" jsonschema:"default=22,description=SSH port."`
	DockerHost   string `yaml:"docker_host,omitempty" json:"docker_host,omitempty" jsonschema:"description=Docker API host. Defaults to unix:///var/run/docker.sock for local servers or ssh://user@host for remote servers."`
	CaddyAdmin   string `yaml:"caddy_admin,omitempty" json:"caddy_admin,omitempty" jsonschema:"default=http://localhost:2019,description=Caddy Admin API URL reachable from cadock."`
	Workdir      string `yaml:"workdir,omitempty" json:"workdir,omitempty" jsonschema:"description=Remote project workdir. Defaults to /opt/<project>."`
	IdentityFile string `yaml:"identity_file,omitempty" json:"identity_file,omitempty" jsonschema:"description=Optional SSH identity file. Usually unnecessary because native ssh config and ssh-agent are used."`
}

func (s Server) CaddyURL() string {
	if s.CaddyAdmin != "" {
		return s.CaddyAdmin
	}
	return "http://localhost:2019"
}

type Service struct {
	Image       string      `yaml:"image" json:"image" jsonschema:"required,description=Full image reference including tag. Example: ghcr.io/me/app:latest."`
	Servers     []string    `yaml:"servers" json:"servers" jsonschema:"required,description=Server keys to deploy this service to. Use [web-1, web-2]."`
	Port        int         `yaml:"port,omitempty" json:"port,omitempty" jsonschema:"description=Container port exposed by the app."`
	Ports       []int       `yaml:"ports,omitempty" json:"ports,omitempty" jsonschema:"minItems=2,maxItems=2,description=Two host ports used for blue/green traffic switching for services with domains."`
	Domains     []string    `yaml:"domains,omitempty" json:"domains,omitempty" jsonschema:"description=Domains routed by Caddy to this service. Requires port and ports."`
	Command     string      `yaml:"command,omitempty" json:"command,omitempty" jsonschema:"description=Optional command override. Prefer baking behavior into the image."`
	EnvFile     string      `yaml:"env_file,omitempty" json:"env_file,omitempty" jsonschema:"description=Non-secret dotenv file merged into the container environment."`
	Volumes     []string    `yaml:"volumes,omitempty" json:"volumes,omitempty" jsonschema:"description=Docker bind volumes in source:target or source:target:ro form."`
	Healthcheck Healthcheck `yaml:"healthcheck,omitempty" json:"healthcheck,omitempty" jsonschema:"description=Readiness gate before traffic switches."`
}

type Accessory struct {
	Image       string      `yaml:"image" json:"image" jsonschema:"required,description=Full image reference including tag."`
	Server      string      `yaml:"server" json:"server" jsonschema:"required,description=Single server key where this accessory runs."`
	Protected   bool        `yaml:"protected,omitempty" json:"protected,omitempty" jsonschema:"description=If true, destructive commands refuse to remove this accessory without force."`
	Port        int         `yaml:"port,omitempty" json:"port,omitempty" jsonschema:"description=Container port to expose internally."`
	Command     string      `yaml:"command,omitempty" json:"command,omitempty" jsonschema:"description=Optional command override."`
	EnvFile     string      `yaml:"env_file,omitempty" json:"env_file,omitempty" jsonschema:"description=Non-secret dotenv file for this accessory."`
	Volumes     []string    `yaml:"volumes,omitempty" json:"volumes,omitempty" jsonschema:"description=Docker bind volumes."`
	Healthcheck Healthcheck `yaml:"healthcheck,omitempty" json:"healthcheck,omitempty" jsonschema:"description=Optional readiness check."`
}

type Healthcheck struct {
	Path     string   `yaml:"path,omitempty" json:"path,omitempty" jsonschema:"description=HTTP path checked against the active host port. Example: /health."`
	Command  string   `yaml:"command,omitempty" json:"command,omitempty" jsonschema:"description=Command used as Docker healthcheck inside the container."`
	Interval Duration `yaml:"interval,omitempty" json:"interval,omitempty" jsonschema:"type=string,default=2s,description=Polling interval."`
	Timeout  Duration `yaml:"timeout,omitempty" json:"timeout,omitempty" jsonschema:"type=string,default=5s,description=Single healthcheck timeout."`
	Retries  int      `yaml:"retries,omitempty" json:"retries,omitempty" jsonschema:"default=30,minimum=1,description=Number of attempts before failure."`
}
