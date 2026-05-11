package config

// ApplyDefaults fills boring defaults without hiding important behavior.
func (file *File) ApplyDefaults() {
	if file.Deploy == nil {
		file.Deploy = &Deploy{}
	}

	if file.Deploy.Order == "" {
		file.Deploy.Order = "one_by_one"
	}

	if file.Deploy.Timeout == "" {
		file.Deploy.Timeout = "120s"
	}

	if file.Deploy.DrainTimeout == "" {
		file.Deploy.DrainTimeout = "30s"
	}

	if file.Deploy.Retain == 0 {
		file.Deploy.Retain = 3
	}

	if file.Deploy.Rollback == nil {
		value := true
		file.Deploy.Rollback = &value
	}

	for name, service := range file.Services {
		if service.Replicas == 0 {
			service.Replicas = 1
		}

		if service.Healthcheck != nil {
			if service.Healthcheck.Interval == "" {
				service.Healthcheck.Interval = "1s"
			}

			if service.Healthcheck.Timeout == "" {
				service.Healthcheck.Timeout = "5s"
			}
		}

		if service.Build != nil {
			if service.Build.Context == "" && service.Build.Dockerfile != "" {
				service.Build.Context = "."
			}

			if service.Build.Context != "" && service.Build.Dockerfile == "" {
				service.Build.Dockerfile = "Dockerfile"
			}
		}

		if service.Caddy != nil && service.Caddy.HTTPSRedirect == nil {
			value := true
			service.Caddy.HTTPSRedirect = &value
		}

		file.Services[name] = service
	}

	for name, accessory := range file.Accessories {
		if accessory.Protected == nil {
			value := true
			accessory.Protected = &value
		}

		file.Accessories[name] = accessory
	}
}
