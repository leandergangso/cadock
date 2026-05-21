package config

func (f *File) ApplyDefaults() {
	if f.Servers == nil {
		f.Servers = map[string]*Server{}
	}
	if f.Secrets == nil {
		f.Secrets = &Secrets{}
	}
	if f.Services == nil {
		f.Services = map[string]*Service{}
	}
	if f.Accessories == nil {
		f.Accessories = map[string]*Accessory{}
	}

	for _, s := range f.Services {
		if s == nil {
			continue
		}
		s.ApplyDefaults()
	}
	for _, a := range f.Accessories {
		if a == nil {
			continue
		}
		a.ApplyDefaults()
	}
}

func (s *Service) ApplyDefaults() {
	if s.Env == nil {
		s.Env = map[string]string{}
	}
	if s.Build == nil {
		s.Build = &Build{}
	}
	if s.Servers == nil {
		s.Servers = []string{}
	}
	if s.Entrypoint == nil {
		s.Entrypoint = []string{}
	}
	if s.Command == nil {
		s.Command = []string{}
	}
	if s.Secrets == nil {
		s.Secrets = []string{}
	}
	if s.Volumes == nil {
		s.Volumes = []*Volume{}
	}
	if s.Replicas == 0 {
		s.Replicas = 1
	}
	if s.Build.Context == "" {
		s.Build.Context = "."
	}
	if s.Build.Dockerfile == "" {
		s.Build.Dockerfile = "Dockerfile"
	}
	if s.Caddy != nil {
		if s.Caddy.Domains == nil {
			s.Caddy.Domains = []string{}
		}
		if s.Caddy.HTTPSRedirect == nil {
			value := true
			s.Caddy.HTTPSRedirect = &value
		}
		if s.Caddy.Healthcheck != nil {
			if s.Caddy.Healthcheck.Interval == "" {
				s.Caddy.Healthcheck.Interval = "1s"
			}
			if s.Caddy.Healthcheck.Timeout == "" {
				s.Caddy.Healthcheck.Timeout = "5s"
			}
		}
	}
}

func (a *Accessory) ApplyDefaults() {
	if a.Env == nil {
		a.Env = map[string]string{}
	}
	if a.Servers == nil {
		a.Servers = []string{}
	}
	if a.Entrypoint == nil {
		a.Entrypoint = []string{}
	}
	if a.Command == nil {
		a.Command = []string{}
	}
	if a.Ports == nil {
		a.Ports = []string{}
	}
	if a.Secrets == nil {
		a.Secrets = []string{}
	}
	if a.Volumes == nil {
		a.Volumes = []*Volume{}
	}
}
