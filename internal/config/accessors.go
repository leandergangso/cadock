package config

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"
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

func (s *Service) ReplicaCount() int {
	if s == nil {
		return 0
	}
	return s.Replicas
}

func (s *Service) HasCaddy() bool {
	return s != nil && s.Caddy != nil
}

func (s *Service) HasHealthcheck() bool {
	return s != nil && s.Caddy != nil && s.Caddy.Healthcheck != nil
}

func (s *Service) HealthcheckEndpoint(host string, port int) string {
	if host == "" || port <= 0 || s == nil || s.Caddy == nil || s.Caddy.Healthcheck == nil {
		return ""
	}
	return fmt.Sprintf("http://%s:%d%s", host, port, s.Caddy.Healthcheck.Path)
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
	port := 0
	if s.Caddy != nil {
		port = s.Caddy.UpstreamPort
	}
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
		Port:       port,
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
