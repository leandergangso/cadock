package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type Config struct {
	Schema   string            `yaml:"$schema,omitempty" json:"$schema,omitempty" jsonschema:"description=Optional JSON Schema URL for editor autocomplete"`
	Name     string            `yaml:"name" json:"name" jsonschema:"required,description=Project name used for labels/container names"`
	Registry Registry          `yaml:"registry" json:"registry" jsonschema:"required,description=Required container registry configuration"`
	Deploy   Deploy           `yaml:"deploy,omitempty" json:"deploy,omitempty" jsonschema:"description=Shared deployment behavior"`
	Targets  map[string]Target `yaml:"targets" json:"targets" jsonschema:"required,description=Deploy targets such as staging or production"`
}

type Registry struct {
	Server   string `yaml:"server" json:"server" jsonschema:"required,description=Registry hostname such as ghcr.io"`
	Username string `yaml:"username" json:"username" jsonschema:"required,description=Registry username or token username"`
	Password string `yaml:"password" json:"password" jsonschema:"required,description=Secret key or environment variable containing registry password/token"`
}

type Deploy struct {
	Order         string        `yaml:"order,omitempty" json:"order,omitempty" jsonschema:"enum=one_by_one,enum=parallel,default=one_by_one"`
	Timeout       time.Duration `yaml:"timeout,omitempty" json:"timeout,omitempty" jsonschema:"type=string,default=120s"`
	DrainTimeout  time.Duration `yaml:"drain_timeout,omitempty" json:"drain_timeout,omitempty" jsonschema:"type=string,default=30s"`
	Retain        int           `yaml:"retain,omitempty" json:"retain,omitempty" jsonschema:"default=3"`
	Rollback      *bool         `yaml:"rollback,omitempty" json:"rollback,omitempty" jsonschema:"default=true"`
	MinReady      time.Duration `yaml:"min_ready,omitempty" json:"min_ready,omitempty" jsonschema:"type=string,default=5s"`
	PublicVerify  *bool         `yaml:"public_verify,omitempty" json:"public_verify,omitempty" jsonschema:"default=true"`
}

type Target struct {
	Secrets     Secrets              `yaml:"secrets" json:"secrets" jsonschema:"required"`
	Servers     map[string]Server    `yaml:"servers" json:"servers" jsonschema:"required"`
	Services    map[string]Service   `yaml:"services" json:"services" jsonschema:"required"`
	Accessories map[string]Accessory `yaml:"accessories,omitempty" json:"accessories,omitempty"`
}

type Secrets struct {
	File       string   `yaml:"file" json:"file" jsonschema:"required,description=age-encrypted dotenv file"`
	Recipients []string `yaml:"recipients,omitempty" json:"recipients,omitempty" jsonschema:"description=age recipients used for encrypt/rekey commands"`
}

type Server struct {
	Host          string `yaml:"host" json:"host" jsonschema:"required"`
	User          string `yaml:"user,omitempty" json:"user,omitempty"`
	SSHPort       int    `yaml:"ssh_port,omitempty" json:"ssh_port,omitempty" jsonschema:"default=22"`
	Workdir       string `yaml:"workdir,omitempty" json:"workdir,omitempty"`
	CaddyAdminAPI string `yaml:"caddy_admin_api,omitempty" json:"caddy_admin_api,omitempty" jsonschema:"default=http://localhost:2019"`
	DockerHost    string `yaml:"docker_host,omitempty" json:"docker_host,omitempty" jsonschema:"default=unix:///var/run/docker.sock"`
}

type Service struct {
	Image       string            `yaml:"image" json:"image" jsonschema:"required"`
	Servers     []string          `yaml:"servers" json:"servers" jsonschema:"required"`
	Port        int               `yaml:"port,omitempty" json:"port,omitempty"`
	Domains     []string          `yaml:"domains,omitempty" json:"domains,omitempty"`
	Command     string            `yaml:"command,omitempty" json:"command,omitempty"`
	EnvFile     string            `yaml:"env_file,omitempty" json:"env_file,omitempty"`
	SecretsFile string            `yaml:"secrets_file,omitempty" json:"secrets_file,omitempty" jsonschema:"description=Optional service-specific age-encrypted dotenv file; defaults to target secrets file"`
	Volumes     []string          `yaml:"volumes,omitempty" json:"volumes,omitempty"`
	Healthcheck Healthcheck       `yaml:"healthcheck,omitempty" json:"healthcheck,omitempty"`
	Labels      map[string]string `yaml:"labels,omitempty" json:"labels,omitempty"`
}

type Accessory struct {
	Image       string            `yaml:"image" json:"image" jsonschema:"required"`
	Server      string            `yaml:"server" json:"server" jsonschema:"required"`
	Port        int               `yaml:"port,omitempty" json:"port,omitempty"`
	Command     string            `yaml:"command,omitempty" json:"command,omitempty"`
	Protected   bool              `yaml:"protected,omitempty" json:"protected,omitempty"`
	EnvFile     string            `yaml:"env_file,omitempty" json:"env_file,omitempty"`
	SecretsFile string            `yaml:"secrets_file,omitempty" json:"secrets_file,omitempty"`
	Volumes     []string          `yaml:"volumes,omitempty" json:"volumes,omitempty"`
	Healthcheck Healthcheck       `yaml:"healthcheck,omitempty" json:"healthcheck,omitempty"`
	Labels      map[string]string `yaml:"labels,omitempty" json:"labels,omitempty"`
}

type Healthcheck struct {
	Path     string        `yaml:"path,omitempty" json:"path,omitempty" jsonschema:"description=HTTP healthcheck path, e.g. /health"`
	Command  string        `yaml:"command,omitempty" json:"command,omitempty" jsonschema:"description=Command healthcheck for non-HTTP containers"`
	Interval time.Duration `yaml:"interval,omitempty" json:"interval,omitempty" jsonschema:"type=string,default=2s"`
	Timeout  time.Duration `yaml:"timeout,omitempty" json:"timeout,omitempty" jsonschema:"type=string,default=5s"`
	Retries  int           `yaml:"retries,omitempty" json:"retries,omitempty" jsonschema:"default=30"`
}

func (c Config) ResolveTarget(name string) (*Target, error) {
	t, ok := c.Targets[name]
	if !ok {
		return nil, fmt.Errorf("target %q not found", name)
	}
	return &t, nil
}

func ApplyDefaults(c *Config) {
	if c.Deploy.Order == "" { c.Deploy.Order = "one_by_one" }
	if c.Deploy.Timeout == 0 { c.Deploy.Timeout = 120 * time.Second }
	if c.Deploy.DrainTimeout == 0 { c.Deploy.DrainTimeout = 30 * time.Second }
	if c.Deploy.Retain == 0 { c.Deploy.Retain = 3 }
	if c.Deploy.MinReady == 0 { c.Deploy.MinReady = 5 * time.Second }
	if c.Deploy.Rollback == nil { v := true; c.Deploy.Rollback = &v }
	if c.Deploy.PublicVerify == nil { v := true; c.Deploy.PublicVerify = &v }
	for targetName, target := range c.Targets {
		for name, server := range target.Servers {
			if server.User == "" { server.User = os.Getenv("USER") }
			if server.SSHPort == 0 { server.SSHPort = 22 }
			if server.Workdir == "" { server.Workdir = filepath.Join("/opt", c.Name) }
			if server.CaddyAdminAPI == "" { server.CaddyAdminAPI = "http://localhost:2019" }
			if server.DockerHost == "" { server.DockerHost = "unix:///var/run/docker.sock" }
			target.Servers[name] = server
		}
		for name, svc := range target.Services {
			if svc.SecretsFile == "" { svc.SecretsFile = target.Secrets.File }
			if svc.Healthcheck.Interval == 0 { svc.Healthcheck.Interval = 2 * time.Second }
			if svc.Healthcheck.Timeout == 0 { svc.Healthcheck.Timeout = 5 * time.Second }
			if svc.Healthcheck.Retries == 0 { svc.Healthcheck.Retries = 30 }
			target.Services[name] = svc
		}
		for name, acc := range target.Accessories {
			if acc.SecretsFile == "" { acc.SecretsFile = target.Secrets.File }
			if acc.Healthcheck.Interval == 0 { acc.Healthcheck.Interval = 5 * time.Second }
			if acc.Healthcheck.Timeout == 0 { acc.Healthcheck.Timeout = 5 * time.Second }
			if acc.Healthcheck.Retries == 0 { acc.Healthcheck.Retries = 20 }
			target.Accessories[name] = acc
		}
		c.Targets[targetName] = target
	}
}
