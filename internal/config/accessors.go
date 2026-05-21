package config

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/leandergangso/cadock/internal/secret"
)

func (f File) ServerNames() []string {
	return slices.Sorted(maps.Keys(f.Servers))
}

func (f File) ServiceNames() []string {
	return slices.Sorted(maps.Keys(f.Services))
}

func (f File) AccessoryNames() []string {
	return slices.Sorted(maps.Keys(f.Accessories))
}

func (f File) Server(name string) (*Server, error) {
	server, ok := f.Servers[name]
	if !ok || server == nil {
		return nil, fmt.Errorf("server %q not found", name)
	}
	return server, nil
}

func (f File) Service(name string) (*Service, error) {
	service, ok := f.Services[name]
	if !ok || service == nil {
		return nil, fmt.Errorf("service %q not found", name)
	}
	return service, nil
}

func (f File) Accessory(name string) (*Accessory, error) {
	accessory, ok := f.Accessories[name]
	if !ok || accessory == nil {
		return nil, fmt.Errorf("accessory %q not found", name)
	}
	return accessory, nil
}

func (s *Service) HasCaddy() bool {
	return s != nil && s.Caddy != nil
}

func (s *Service) HasHealthcheck() bool {
	return s != nil && s.Caddy != nil && s.Caddy.Healthcheck != nil
}

func (s *Service) ReplicaCount() int {
	if s == nil || s.Replicas < 1 {
		return 1
	}
	return s.Replicas
}

func (s *Service) BuildContext() string {
	if s == nil || s.Build == nil || strings.TrimSpace(s.Build.Context) == "" {
		return "."
	}
	return s.Build.Context
}

func (s *Service) BuildDockerfile() string {
	if s == nil || s.Build == nil || strings.TrimSpace(s.Build.Dockerfile) == "" {
		return "Dockerfile"
	}
	return s.Build.Dockerfile
}

func (s *Service) UpstreamPort() int {
	if s == nil || s.Caddy == nil {
		return 0
	}
	return s.Caddy.UpstreamPort
}

func (s *Service) HTTPRedirect() bool {
	if s == nil || s.Caddy == nil || s.Caddy.HTTPSRedirect == nil {
		return true
	}
	return *s.Caddy.HTTPSRedirect
}

func (s *Service) OnDemandTLSAsk() string {
	if s == nil || s.Caddy == nil || s.Caddy.OnDemandTLS == nil {
		return ""
	}
	return strings.TrimSpace(s.Caddy.OnDemandTLS.Ask)
}

func (s *Service) CaddyDomains() []string {
	if s == nil || s.Caddy == nil {
		return nil
	}
	return s.Caddy.Domains
}

func (s *Service) HealthcheckPath() string {
	if s == nil || s.Caddy == nil || s.Caddy.Healthcheck == nil {
		return ""
	}
	return s.Caddy.Healthcheck.Path
}

func (s *Service) HealthcheckEndpoint(hostPort string) string {
	if hostPort == "" {
		return ""
	}
	return "http://127.0.0.1:" + hostPort + s.HealthcheckPath()
}

func (s *Service) HealthcheckTiming() (time.Duration, time.Duration, error) {
	if s == nil || s.Caddy == nil || s.Caddy.Healthcheck == nil {
		return 0, 0, nil
	}

	interval, err := time.ParseDuration(s.Caddy.Healthcheck.Interval)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid healthcheck interval %q: %w", s.Caddy.Healthcheck.Interval, err)
	}
	timeout, err := time.ParseDuration(s.Caddy.Healthcheck.Timeout)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid healthcheck timeout %q: %w", s.Caddy.Healthcheck.Timeout, err)
	}
	return interval, timeout, nil
}

func (s *Service) RuntimeEnv(configPath string) (map[string]string, error) {
	if s == nil {
		return nil, errors.New("service is required")
	}
	return runtimeEnv(configPath, s.EnvFile, s.Env, s.Secrets)
}

func (s *Service) Fingerprint(configPath string, project string, name string, image string) (string, error) {
	if s == nil {
		return "", errors.New("service is required")
	}
	env, err := s.RuntimeEnv(configPath)
	if err != nil {
		return "", err
	}
	volumes := s.ResolvedVolumes(project, name)
	return HashData(struct {
		Image      string            `json:"image"`
		Entrypoint []string          `json:"entrypoint,omitempty"`
		Command    []string          `json:"command,omitempty"`
		Port       int               `json:"port,omitempty"`
		Env        map[string]string `json:"env,omitempty"`
		Volumes    []*Volume         `json:"volumes,omitempty"`
	}{
		Image:      image,
		Entrypoint: s.Entrypoint,
		Command:    s.Command,
		Port:       s.UpstreamPort(),
		Env:        env,
		Volumes:    volumes,
	})
}

func (s *Service) ResolvedVolumes(project string, ownerName string) []*Volume {
	if s == nil {
		return nil
	}
	return resolveVolumes(project, "service", ownerName, s.Volumes)
}

func (a *Accessory) RuntimeEnv(configPath string) (map[string]string, error) {
	if a == nil {
		return nil, errors.New("accessory is required")
	}
	return runtimeEnv(configPath, a.EnvFile, a.Env, a.Secrets)
}

func (a *Accessory) Fingerprint(configPath string, project string, name string) (string, error) {
	if a == nil {
		return "", errors.New("accessory is required")
	}
	env, err := a.RuntimeEnv(configPath)
	if err != nil {
		return "", err
	}
	volumes := a.ResolvedVolumes(project, name)
	return HashData(struct {
		Image      string            `json:"image"`
		Entrypoint []string          `json:"entrypoint,omitempty"`
		Command    []string          `json:"command,omitempty"`
		Ports      []string          `json:"ports,omitempty"`
		Env        map[string]string `json:"env,omitempty"`
		Volumes    []*Volume         `json:"volumes,omitempty"`
	}{
		Image:      a.Image,
		Entrypoint: a.Entrypoint,
		Command:    a.Command,
		Ports:      a.Ports,
		Env:        env,
		Volumes:    volumes,
	})
}

func (a *Accessory) ResolvedVolumes(project string, ownerName string) []*Volume {
	if a == nil {
		return nil
	}
	return resolveVolumes(project, "accessory", ownerName, a.Volumes)
}

func runtimeEnv(configPath string, envFileRef string, inline map[string]string, secrets []string) (map[string]string, error) {
	env := map[string]string{}

	if envFileRef != "" {
		envFile := envFileRef
		if !filepath.IsAbs(envFile) {
			envFile = filepath.Join(filepath.Dir(configPath), envFile)
		}
		if _, err := os.Stat(envFile); err != nil {
			return nil, err
		}
		values, err := godotenv.Read(envFile)
		if err != nil {
			return nil, err
		}
		for key, value := range values {
			env[key] = value
		}
	}

	for key, value := range inline {
		env[key] = value
	}

	for _, key := range secrets {
		value, err := secret.Get(configPath, key)
		if err != nil {
			return nil, err
		}
		env[key] = value
	}

	return env, nil
}

func resolveVolumes(project string, ownerKind string, ownerName string, volumes []*Volume) []*Volume {
	out := make([]*Volume, 0, len(volumes))
	for _, volume := range volumes {
		if volume == nil {
			out = append(out, nil)
			continue
		}
		resolved := *volume
		if resolved.Name == "" {
			resolved.Name = VolumeName(project, ownerKind, ownerName, resolved.Target)
		}
		out = append(out, &resolved)
	}
	return out
}
