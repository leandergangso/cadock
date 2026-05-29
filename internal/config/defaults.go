package config

const (
	DefaultDeployPath          = "deploy.yaml"
	DefaultCadockDir           = ".cadock"
	DefaultGitignorePath       = ".cadock/.gitignore"
	DefaultSchemaPath          = ".cadock/schema.json"
	DefaultSecretsFile         = ".cadock/secrets.env.age"
	DefaultRecipientsFile      = ".cadock/recipients.txt"
	DefaultProjectIdentityFile = ".cadock/id"
)

func defaultFile() File {
	return File{
		Registry:    Registry{},
		Caddy:       Caddy{},
		Secrets:     defaultSecrets(),
		Servers:     map[string]Server{},
		Services:    map[string]Service{},
		Accessories: map[string]Accessory{},
		BaseDir:     "",
	}
}

func defaultSecrets() Secrets {
	return Secrets{
		File:       DefaultSecretsFile,
		Recipients: DefaultRecipientsFile,
	}
}

func defaultServer() Server {
	return Server{
		Host: "",
		User: "",
		Port: 22,
	}
}

func defaultService() Service {
	return Service{
		Image:      "",
		Build:      defaultBuild(),
		Entrypoint: []string{},
		Command:    []string{},
		Replicas:   1,
		Servers:    []string{},
		EnvFile:    "",
		EnvMap:     map[string]string{},
		Secrets:    []string{},
		Volumes:    []Volume{},
		Caddy:      nil,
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
		Policy:      "round_robin",
		Retries:     1,
		TryDuration: "1s",
		TryInterval: "5s",
	}
}

func defaultHealthcheck() Healthcheck {
	return Healthcheck{
		Path:     "/up",
		Interval: "1s",
		Timeout:  "5s",
	}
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
