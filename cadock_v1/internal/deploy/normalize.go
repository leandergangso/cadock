package deploy

// Normalize applies simple defaults to a deploy file.
func Normalize(file *File) {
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

	for name, service := range file.Services {
		if service.Replicas == 0 {
			service.Replicas = 1
		}

		if service.Healthcheck.Interval == "" {
			service.Healthcheck.Interval = "1s"
		}

		if service.Healthcheck.Timeout == "" {
			service.Healthcheck.Timeout = "5s"
		}

		file.Services[name] = service
	}
}
