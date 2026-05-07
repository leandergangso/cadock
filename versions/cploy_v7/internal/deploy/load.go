package deploy

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

func Load(path string) (*File, error) {
	if path == "" {
		path = "deploy.yaml"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f File
	dec := yaml.NewDecoder(strings.NewReader(string(data)))
	dec.KnownFields(true)
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if err := f.Normalize(); err != nil {
		return nil, err
	}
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

func (f *File) Normalize() error {
	if f.Deploy.Order == "" {
		f.Deploy.Order = "one_by_one"
	}
	if f.Deploy.Timeout.Duration == 0 {
		f.Deploy.Timeout.Duration = 120 * time.Second
	}
	if f.Deploy.DrainTimeout.Duration == 0 {
		f.Deploy.DrainTimeout.Duration = 30 * time.Second
	}
	if f.Deploy.Retain == 0 {
		f.Deploy.Retain = 3
	}
	if f.Deploy.Rollback == nil {
		v := true
		f.Deploy.Rollback = &v
	}
	cu, _ := user.Current()
	defaultUser := ""
	if cu != nil {
		defaultUser = cu.Username
	}
	for tn, t := range f.Targets {
		for sn, s := range t.Servers {
			if s.User == "" {
				s.User = defaultUser
			}
			if s.SSHPort == 0 {
				s.SSHPort = 22
			}
			if s.CaddyAdmin == "" {
				s.CaddyAdmin = "http://localhost:2019"
			}
			if s.Workdir == "" {
				s.Workdir = filepath.Join("/opt", f.Name)
			}
			t.Servers[sn] = s
		}
		for name, svc := range t.Services {
			if svc.Healthcheck.Interval.Duration == 0 {
				svc.Healthcheck.Interval.Duration = 2 * time.Second
			}
			if svc.Healthcheck.Timeout.Duration == 0 {
				svc.Healthcheck.Timeout.Duration = 5 * time.Second
			}
			if svc.Healthcheck.Retries == 0 {
				svc.Healthcheck.Retries = 30
			}
			t.Services[name] = svc
		}
		f.Targets[tn] = t
	}
	return nil
}

func (f *File) Check() error {
	var errs []string
	if f.Name == "" {
		errs = append(errs, "name is required")
	}
	if f.Registry.Server == "" {
		errs = append(errs, "registry.server is required")
	}
	if f.Registry.Username == "" {
		errs = append(errs, "registry.username is required")
	}
	if f.Registry.Password == "" {
		errs = append(errs, "registry.password is required")
	}
	if len(f.Targets) == 0 {
		errs = append(errs, "targets is required")
	}
	for tn, t := range f.Targets {
		if t.Secrets.File == "" {
			errs = append(errs, path(tn, "secrets.file")+" is required")
		}
		if len(t.Servers) == 0 {
			errs = append(errs, path(tn, "servers")+" is required")
		}
		if len(t.Services) == 0 {
			errs = append(errs, path(tn, "services")+" is required")
		}
		for name, svc := range t.Services {
			p := path(tn, "services", name)
			if svc.Image == "" {
				errs = append(errs, p+".image is required")
			}
			if len(svc.Servers) == 0 {
				errs = append(errs, p+".servers is required")
			}
			for _, s := range svc.Servers {
				if _, ok := t.Servers[s]; !ok {
					errs = append(errs, p+" references unknown server "+s)
				}
			}
			if len(svc.Domains) > 0 {
				if svc.Port == 0 {
					errs = append(errs, p+".port is required when domains are set")
				}
				if len(svc.Ports) != 2 {
					errs = append(errs, p+".ports must contain exactly two host ports when domains are set")
				}
			}
		}
		for name, acc := range t.Accessories {
			p := path(tn, "accessories", name)
			if acc.Image == "" {
				errs = append(errs, p+".image is required")
			}
			if acc.Server == "" {
				errs = append(errs, p+".server is required")
			}
			if _, ok := t.Servers[acc.Server]; !ok {
				errs = append(errs, p+" references unknown server "+acc.Server)
			}
		}
	}
	if len(errs) > 0 {
		sort.Strings(errs)
		return fmt.Errorf("invalid deploy config:\n- %s", strings.Join(errs, "\n- "))
	}
	return nil
}

func path(parts ...string) string { return strings.Join(parts, ".") }

func (f *File) TargetNames() []string {
	out := make([]string, 0, len(f.Targets))
	for k := range f.Targets {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (t *Target) ServiceNames() []string {
	out := make([]string, 0, len(t.Services))
	for k := range t.Services {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (t *Target) ServerNames() []string {
	out := make([]string, 0, len(t.Servers))
	for k := range t.Servers {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
