package config

func (f *File) ApplyDefaults() {
	for _, s := range f.Services {
		if s == nil {
			continue
		}
		s.ApplyDefaults()
	}
}

func (s *Service) ApplyDefaults() {
	if s.Replicas == 0 {
		s.Replicas = 1
	}
	if s.Build != nil {
		if s.Build.Context == "" && s.Build.Dockerfile != "" {
			s.Build.Context = "."
		}
		if s.Build.Context != "" && s.Build.Dockerfile == "" {
			s.Build.Dockerfile = "Dockerfile"
		}
	}
	if s.Caddy != nil {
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
