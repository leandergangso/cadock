package config

func defaultFile() File {
	return File{
		Secrets:     defaultSecrets(),
		Servers:     map[string]Server{},
		Services:    map[string]Service{},
		Accessories: map[string]Accessory{},
	}
}

func defaultSecrets() Secrets {
	return Secrets{
		File:       DefaultSecretsFile,
		Recipients: DefaultRecipientsFile,
	}
}

func defaultService() Service {
	return Service{
		Build:    defaultBuild(),
		Replicas: 1,
	}
}

func defaultBuild() Build {
	return Build{
		Context:    ".",
		Dockerfile: "Dockerfile",
	}
}

func defaultCaddyService() CaddyService {
	return CaddyService{
		LoadBalancing: defaultLoadBalancing(),
		Healthcheck:   defaultHealthcheck(),
	}
}

func defaultLoadBalancing() LoadBalancing {
	return LoadBalancing{
		Policy: "round_robin",
	}
}

func defaultHealthcheck() Healthcheck {
	return Healthcheck{
		Path:     "/up",
		Interval: "1s",
		Timeout:  "5s",
	}
}

func defaultServer() Server {
	return Server{
		Host: "",
		User: "",
		Port: 22,
	}
}

func (s *Service) UnmarshalYAML(unmarshal func(any) error) error {
	type alias Service
	value := alias(defaultService())
	if err := unmarshal(&value); err != nil {
		return err
	}
	*s = Service(value)
	return nil
}

func (c *CaddyService) UnmarshalYAML(unmarshal func(any) error) error {
	type alias CaddyService
	value := alias(defaultCaddyService())
	if err := unmarshal(&value); err != nil {
		return err
	}
	*c = CaddyService(value)
	return nil
}

func (s *Server) UnmarshalYAML(unmarshal func(any) error) error {
	type alias Server
	value := alias(defaultServer())
	if err := unmarshal(&value); err != nil {
		return err
	}
	*s = Server(value)
	return nil
}
