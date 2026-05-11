package config

func (f *File) ApplyDefaults() {
	if f.Deploy == nil {
		f.Deploy = &Deploy{}
	}
	f.Deploy.ApplyDefaults()

	for _, s := range f.Services {
		s.ApplyDefaults()
	}
}

func (d *Deploy) ApplyDefaults() {
	//if d.Order == "" {
	//	d.Order = "one_by_one"
	//}
	if d.Timeout == "" {
		d.Timeout = "120s"
	}
	if d.DrainTimeout == "" {
		d.DrainTimeout = "30s"
	}
	if d.Retain == 0 {
		d.Retain = 3
	}
	if d.Rollback == nil {
		value := true
		d.Rollback = &value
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
	if s.Build.Context == "" && s.Build.Dockerfile != "" {
		s.Build.Context = "."
	}
	if s.Build.Context != "" && s.Build.Dockerfile == "" {
		s.Build.Dockerfile = "Dockerfile"
	}
	if s.Caddy != nil && s.Caddy.HTTPSRedirect == nil {
		value := true
		s.Caddy.HTTPSRedirect = &value
	}
}
