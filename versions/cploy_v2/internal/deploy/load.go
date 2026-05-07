package deploy

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

// Load reads deploy.yaml, decodes YAML, applies small deterministic defaults,
// and performs cross-reference checks.
func Load(path string) (*File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read deploy file: %w", err)
	}
	return Decode(data)
}

func Decode(data []byte) (*File, error) {
	var f File
	if err := yaml.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("parse deploy yaml: %w", err)
	}
	f.Normalize()
	if err := f.Check(); err != nil {
		return nil, err
	}
	return &f, nil
}

func (f *File) Target(name string) (*Target, error) {
	t, ok := f.Targets[name]
	if !ok {
		return nil, fmt.Errorf("unknown target %q", name)
	}
	return &t, nil
}

// Normalize is intentionally boring: only fill defaults that are universal and non-surprising.
func (f *File) Normalize() {
	if f.Deploy.Order == "" {
		f.Deploy.Order = "one_by_one"
	}
	if f.Deploy.Timeout == 0 {
		f.Deploy.Timeout = 120 * time.Second
	}
	if f.Deploy.DrainTimeout == 0 {
		f.Deploy.DrainTimeout = 30 * time.Second
	}
	if f.Deploy.Retain == 0 {
		f.Deploy.Retain = 3
	}
	if f.Deploy.Rollback == nil {
		v := true
		f.Deploy.Rollback = &v
	}

	currentUser := os.Getenv("USER")
	for targetName, target := range f.Targets {
		for serverName, server := range target.Servers {
			if server.User == "" {
				server.User = currentUser
			}
			if server.SSHPort == 0 {
				server.SSHPort = 22
			}
			if server.Workdir == "" {
				server.Workdir = filepath.Join("/opt", f.Name)
			}
			if server.CaddyAdminAPI == "" {
				server.CaddyAdminAPI = "http://localhost:2019"
			}
			if server.DockerHost == "" {
				server.DockerHost = "unix:///var/run/docker.sock"
			}
			target.Servers[serverName] = server
		}

		for serviceName, service := range target.Services {
			if service.SecretsFile == "" {
				service.SecretsFile = target.Secrets.File
			}
			service.Healthcheck.normalizeService()
			target.Services[serviceName] = service
		}

		for accessoryName, accessory := range target.Accessories {
			if accessory.SecretsFile == "" {
				accessory.SecretsFile = target.Secrets.File
			}
			accessory.Healthcheck.normalizeAccessory()
			target.Accessories[accessoryName] = accessory
		}

		f.Targets[targetName] = target
	}
}

func (h *Healthcheck) normalizeService() {
	if h.Interval == 0 {
		h.Interval = 2 * time.Second
	}
	if h.Timeout == 0 {
		h.Timeout = 5 * time.Second
	}
	if h.Retries == 0 {
		h.Retries = 30
	}
}

func (h *Healthcheck) normalizeAccessory() {
	if h.Interval == 0 {
		h.Interval = 5 * time.Second
	}
	if h.Timeout == 0 {
		h.Timeout = 5 * time.Second
	}
	if h.Retries == 0 {
		h.Retries = 20
	}
}
