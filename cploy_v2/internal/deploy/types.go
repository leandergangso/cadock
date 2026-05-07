// Package deploy contains the typed deploy.yaml model.
package deploy

import "time"

// File is the root deploy.yaml document.
type File struct {
	Schema   string            `yaml:"$schema,omitempty" json:"$schema,omitempty" jsonschema:"description=Optional JSON Schema URL used by editors for autocomplete."`
	Name     string            `yaml:"name" json:"name" jsonschema:"required,description=Project name. Used for Docker names, labels, Caddy route IDs, and remote workdirs."`
	Registry Registry          `yaml:"registry" json:"registry" jsonschema:"required,description=Container registry credentials. Password is resolved from target secrets first, then local environment."`
	Deploy   Deploy            `yaml:"deploy,omitempty" json:"deploy,omitempty" jsonschema:"description=Deployment behavior shared by all targets."`
	Targets  map[string]Target `yaml:"targets" json:"targets" jsonschema:"required,description=Named deploy targets such as production and staging."`
}

// Registry describes the image registry used for pulling containers.
type Registry struct {
	Server   string `yaml:"server" json:"server" jsonschema:"required,description=Registry hostname, for example ghcr.io or registry.example.com."`
	Username string `yaml:"username" json:"username" jsonschema:"required,description=Registry username. Usually safe to store as a literal."`
	Password string `yaml:"password" json:"password" jsonschema:"required,description=Name of a key in the encrypted secrets file or local environment, for example GHCR_TOKEN. Raw password literals are intentionally not supported."`
}

// Deploy controls rollout behavior. It is intentionally narrow.
type Deploy struct {
	Order        string        `yaml:"order,omitempty" json:"order,omitempty" jsonschema:"enum=one_by_one,enum=parallel,default=one_by_one,description=How to deploy a service across multiple servers."`
	Timeout      time.Duration `yaml:"timeout,omitempty" json:"timeout,omitempty" jsonschema:"type=string,default=120s,description=Maximum time allowed for each deploy step."`
	DrainTimeout time.Duration `yaml:"drain_timeout,omitempty" json:"drain_timeout,omitempty" jsonschema:"type=string,default=30s,description=Time to keep the old container alive after Caddy has switched traffic."`
	Retain       int           `yaml:"retain,omitempty" json:"retain,omitempty" jsonschema:"default=3,description=Number of old containers/images to retain for rollback/debugging."`
	Rollback     *bool         `yaml:"rollback,omitempty" json:"rollback,omitempty" jsonschema:"default=true,description=Whether to switch Caddy back to the previous container if verification fails."`
}

// Target is a deploy environment: production, staging, preview, etc.
type Target struct {
	Secrets     Secrets              `yaml:"secrets" json:"secrets" jsonschema:"required,description=Target-specific encrypted dotenv secrets."`
	Servers     map[string]Server    `yaml:"servers" json:"servers" jsonschema:"required,description=Servers available to this target. Map keys are the stable server names used by services and accessories."`
	Services    map[string]Service   `yaml:"services" json:"services" jsonschema:"required,description=Release-managed containers. These are deployed on every release."`
	Accessories map[string]Accessory `yaml:"accessories,omitempty" json:"accessories,omitempty" jsonschema:"description=Long-lived support containers such as databases or Redis. Managed separately from normal deploys."`
}

// Secrets describes the encrypted dotenv file and public recipients used for editing/rekeying.
type Secrets struct {
	File       string   `yaml:"file" json:"file" jsonschema:"required,description=Path to an age-encrypted dotenv file for this target."`
	Recipients []string `yaml:"recipients,omitempty" json:"recipients,omitempty" jsonschema:"description=age recipients used by secrets edit/rekey/bootstrap commands. Not needed for normal decryption."`
}

// Server describes a remote VPS.
type Server struct {
	Host          string `yaml:"host" json:"host" jsonschema:"required,description=SSH host or IP address."`
	User          string `yaml:"user,omitempty" json:"user,omitempty" jsonschema:"description=SSH user. Defaults to the current local username when omitted."`
	SSHPort       int    `yaml:"ssh_port,omitempty" json:"ssh_port,omitempty" jsonschema:"default=22,description=SSH port."`
	Workdir       string `yaml:"workdir,omitempty" json:"workdir,omitempty" jsonschema:"description=Remote project directory. Defaults to /opt/<project>."`
	CaddyAdminAPI string `yaml:"caddy_admin_api,omitempty" json:"caddy_admin_api,omitempty" jsonschema:"default=http://localhost:2019,description=Caddy Admin API URL as seen from the server. Usually localhost because commands run over SSH."`
	DockerHost    string `yaml:"docker_host,omitempty" json:"docker_host,omitempty" jsonschema:"default=unix:///var/run/docker.sock,description=Docker API endpoint on the server."`
}

// Service is a release-managed container.
type Service struct {
	Image       string      `yaml:"image" json:"image" jsonschema:"required,description=Full image reference, including tag, for example ghcr.io/acme/api:latest."`
	Servers     []string    `yaml:"servers" json:"servers" jsonschema:"required,description=Server names where this service should run. Use keys from target.servers."`
	Port        int         `yaml:"port,omitempty" json:"port,omitempty" jsonschema:"description=Internal container port used by Caddy for routable services."`
	Domains     []string    `yaml:"domains,omitempty" json:"domains,omitempty" jsonschema:"description=Domains routed to this service through Caddy. Requires port."`
	Command     string      `yaml:"command,omitempty" json:"command,omitempty" jsonschema:"description=Optional container command override."`
	EnvFile     string      `yaml:"env_file,omitempty" json:"env_file,omitempty" jsonschema:"description=Plain dotenv file with non-secret runtime environment values."`
	SecretsFile string      `yaml:"secrets_file,omitempty" json:"secrets_file,omitempty" jsonschema:"description=Optional service-specific age-encrypted dotenv file. Defaults to target.secrets.file."`
	Volumes     []string    `yaml:"volumes,omitempty" json:"volumes,omitempty" jsonschema:"description=Docker bind/volume mounts in source:target[:mode] form."`
	Healthcheck Healthcheck `yaml:"healthcheck,omitempty" json:"healthcheck,omitempty" jsonschema:"description=Readiness check used before switching Caddy traffic."`
}

// Accessory is a persistent support container.
type Accessory struct {
	Image       string      `yaml:"image" json:"image" jsonschema:"required,description=Full image reference, for example postgres:16."`
	Server      string      `yaml:"server" json:"server" jsonschema:"required,description=Server key where this accessory should run."`
	Port        int         `yaml:"port,omitempty" json:"port,omitempty" jsonschema:"description=Container port. Not automatically public."`
	Command     string      `yaml:"command,omitempty" json:"command,omitempty" jsonschema:"description=Optional container command override."`
	Protected   bool        `yaml:"protected,omitempty" json:"protected,omitempty" jsonschema:"description=Prevents accidental remove/recreate without an explicit force flag."`
	EnvFile     string      `yaml:"env_file,omitempty" json:"env_file,omitempty" jsonschema:"description=Plain dotenv file with non-secret runtime environment values."`
	SecretsFile string      `yaml:"secrets_file,omitempty" json:"secrets_file,omitempty" jsonschema:"description=Optional accessory-specific age-encrypted dotenv file. Defaults to target.secrets.file."`
	Volumes     []string    `yaml:"volumes,omitempty" json:"volumes,omitempty" jsonschema:"description=Docker bind/volume mounts in source:target[:mode] form."`
	Healthcheck Healthcheck `yaml:"healthcheck,omitempty" json:"healthcheck,omitempty" jsonschema:"description=Optional accessory healthcheck."`
}

// Healthcheck is either HTTP path-based or command-based.
type Healthcheck struct {
	Path     string        `yaml:"path,omitempty" json:"path,omitempty" jsonschema:"description=HTTP healthcheck path such as /health. Uses service.port."`
	Command  string        `yaml:"command,omitempty" json:"command,omitempty" jsonschema:"description=Command healthcheck for non-HTTP containers."`
	Interval time.Duration `yaml:"interval,omitempty" json:"interval,omitempty" jsonschema:"type=string,default=2s,description=Delay between healthcheck attempts."`
	Timeout  time.Duration `yaml:"timeout,omitempty" json:"timeout,omitempty" jsonschema:"type=string,default=5s,description=Per-check timeout."`
	Retries  int           `yaml:"retries,omitempty" json:"retries,omitempty" jsonschema:"default=30,description=Maximum number of attempts."`
}
