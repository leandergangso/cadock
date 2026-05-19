package config

func (f *File) ApplyDefaults() {
	for _, s := range f.Services {
		s.ApplyDefaults()
	}
}

func (s *Service) ApplyDefaults() {
	if s.Replicas == 0 {
		s.Replicas = 1
	}
	if s.Healthcheck != nil {
		if s.Healthcheck.Interval == "" {
			s.Healthcheck.Interval = "1s"
		}
		if s.Healthcheck.Timeout == "" {
			s.Healthcheck.Timeout = "5s"
		}
	}
	if s.Build != nil {
		if s.Build.Context == "" && s.Build.Dockerfile != "" {
			s.Build.Context = "."
		}
		if s.Build.Context != "" && s.Build.Dockerfile == "" {
			s.Build.Dockerfile = "Dockerfile"
		}
	}
	if s.Caddy != nil && s.Caddy.HTTPSRedirect == nil {
		value := true
		s.Caddy.HTTPSRedirect = &value
	}
}
