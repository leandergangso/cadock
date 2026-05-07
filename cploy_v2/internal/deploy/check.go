package deploy

import "fmt"

// Check validates only invariants that would otherwise cause destructive or confusing deploy behavior.
func (f File) Check() error {
	if f.Name == "" {
		return errPath("name", "is required")
	}
	if f.Registry.Server == "" {
		return errPath("registry.server", "is required")
	}
	if f.Registry.Username == "" {
		return errPath("registry.username", "is required")
	}
	if f.Registry.Password == "" {
		return errPath("registry.password", "is required")
	}
	if len(f.Targets) == 0 {
		return errPath("targets", "must contain at least one target")
	}
	for targetName, target := range f.Targets {
		if err := target.check(targetName); err != nil {
			return err
		}
	}
	return nil
}

func (t Target) check(name string) error {
	prefix := "targets." + name
	if t.Secrets.File == "" {
		return errPath(prefix+".secrets.file", "is required")
	}
	if len(t.Servers) == 0 {
		return errPath(prefix+".servers", "must contain at least one server")
	}
	if len(t.Services) == 0 {
		return errPath(prefix+".services", "must contain at least one service")
	}
	for serverName, server := range t.Servers {
		if server.Host == "" {
			return errPath(prefix+".servers."+serverName+".host", "is required")
		}
	}
	for serviceName, service := range t.Services {
		if err := service.check(prefix+".services."+serviceName, t.Servers); err != nil {
			return err
		}
	}
	for accessoryName, accessory := range t.Accessories {
		if err := accessory.check(prefix+".accessories."+accessoryName, t.Servers); err != nil {
			return err
		}
	}
	return nil
}

func (s Service) check(path string, servers map[string]Server) error {
	if s.Image == "" {
		return errPath(path+".image", "is required")
	}
	if len(s.Servers) == 0 {
		return errPath(path+".servers", "must contain at least one server")
	}
	for _, serverName := range s.Servers {
		if _, ok := servers[serverName]; !ok {
			return errPath(path+".servers", fmt.Sprintf("references unknown server %q", serverName))
		}
	}
	if len(s.Domains) > 0 && s.Port == 0 {
		return errPath(path+".port", "is required when domains are set")
	}
	return nil
}

func (a Accessory) check(path string, servers map[string]Server) error {
	if a.Image == "" {
		return errPath(path+".image", "is required")
	}
	if a.Server == "" {
		return errPath(path+".server", "is required")
	}
	if _, ok := servers[a.Server]; !ok {
		return errPath(path+".server", fmt.Sprintf("references unknown server %q", a.Server))
	}
	return nil
}

func errPath(path string, reason string) error { return fmt.Errorf("deploy.yaml: %s %s", path, reason) }
