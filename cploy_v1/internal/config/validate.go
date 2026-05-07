package config

import "fmt"

func Validate(c *Config) error {
	if c.Name == "" { return fmt.Errorf("name is required") }
	if c.Registry.Server == "" { return fmt.Errorf("registry.server is required") }
	if c.Registry.Username == "" { return fmt.Errorf("registry.username is required") }
	if c.Registry.Password == "" { return fmt.Errorf("registry.password is required") }
	if len(c.Targets) == 0 { return fmt.Errorf("targets is required") }
	for targetName, t := range c.Targets {
		if t.Secrets.File == "" { return fmt.Errorf("targets.%s.secrets.file is required", targetName) }
		if len(t.Servers) == 0 { return fmt.Errorf("targets.%s.servers is required", targetName) }
		if len(t.Services) == 0 { return fmt.Errorf("targets.%s.services is required", targetName) }
		for serverName, s := range t.Servers {
			if s.Host == "" { return fmt.Errorf("targets.%s.servers.%s.host is required", targetName, serverName) }
		}
		for serviceName, svc := range t.Services {
			if svc.Image == "" { return fmt.Errorf("targets.%s.services.%s.image is required", targetName, serviceName) }
			if len(svc.Servers) == 0 { return fmt.Errorf("targets.%s.services.%s.servers is required", targetName, serviceName) }
			for _, server := range svc.Servers {
				if _, ok := t.Servers[server]; !ok { return fmt.Errorf("targets.%s.services.%s references unknown server %q", targetName, serviceName, server) }
			}
			if len(svc.Domains) > 0 && svc.Port == 0 { return fmt.Errorf("targets.%s.services.%s.port is required when domains are set", targetName, serviceName) }
		}
		for accName, acc := range t.Accessories {
			if acc.Image == "" { return fmt.Errorf("targets.%s.accessories.%s.image is required", targetName, accName) }
			if acc.Server == "" { return fmt.Errorf("targets.%s.accessories.%s.server is required", targetName, accName) }
			if _, ok := t.Servers[acc.Server]; !ok { return fmt.Errorf("targets.%s.accessories.%s references unknown server %q", targetName, accName, acc.Server) }
		}
	}
	return nil
}
