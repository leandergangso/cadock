package config

func (f File) Validate() error {
	// TODO:
	return nil
	//	func (f File) Validate() error {
	//		var errs []error
	//
	//		if f.Name == "" {
	//			errs = append(errs, errors.New("name is required"))
	//		}
	//		if len(f.Servers) == 0 {
	//			errs = append(errs, errors.New("servers is required"))
	//		}
	//		if len(f.Services) == 0 {
	//			errs = append(errs, errors.New("services is required"))
	//		}
	//
	//		for serverName, server := range f.Servers {
	//			if len(server.Host) == 0 {
	//				errs = append(errs, fmt.Errorf("servers.%s.hosts is required", serverName))
	//			}
	//		}
	//		for serviceName, service := range f.Services {
	//			if service.Image == "" {
	//				errs = append(errs, fmt.Errorf("services.%s.image is required", serviceName))
	//			}
	//			if len(service.Servers) == 0 {
	//				errs = append(errs, fmt.Errorf("services.%s.hosts is required", serviceName))
	//			}
	//			for _, group := range service.Servers {
	//				_, ok := f.Servers[group]
	//				if !ok {
	//					errs = append(errs, fmt.Errorf("services.%s.hosts references unknown server group %q", serviceName, group))
	//				}
	//			}
	//			if service.Caddy != nil {
	//				if len(service.Caddy.Domains) == 0 {
	//					errs = append(errs, fmt.Errorf("services.%s.caddy.domains is required when caddy is configured", serviceName))
	//				}
	//				if len(service.Caddy.UpstreamPort) == 0 {
	//					errs = append(errs, fmt.Errorf("services.%s.ports is required when caddy is configured", serviceName))
	//				}
	//				var portPublic = false
	//				for _, port := range service.Ports {
	//					if port.Public && portPublic {
	//						errs = append(errs, fmt.Errorf("services.%s.ports only one port can be public", serviceName))
	//						break
	//					}
	//					if port.Public {
	//						portPublic = true
	//					}
	//				}
	//			}
	//			if service.Healthcheck != nil && service.Healthcheck.Path == "" {
	//				errs = append(errs, fmt.Errorf("services.%s.healthcheck.path is required when healthcheck is configured", serviceName))
	//			}
	//			for i, volume := range service.Volumes {
	//				if volume.Target == "" {
	//					errs = append(errs, fmt.Errorf("accessories.%s.volumes.%d.target is required when volume is configured", serviceName, i))
	//					continue
	//				}
	//				if !path.IsAbs(volume.Target) {
	//					errs = append(errs, fmt.Errorf("services.%s.volumes.%d.target is not an absolute path", serviceName, i))
	//				}
	//			}
	//		}
	//
	//		for accessoryName, accessory := range f.Accessories {
	//			if accessory.Image == "" {
	//				errs = append(errs, fmt.Errorf("accessories.%s.image is required", accessoryName))
	//			}
	//			if len(accessory.Hosts) == 0 {
	//				errs = append(errs, fmt.Errorf("accessories.%s.hosts is required", accessoryName))
	//			}
	//			for _, group := range accessory.Hosts {
	//				_, ok := f.Servers[group]
	//				if !ok {
	//					errs = append(errs, fmt.Errorf("accessories.%s.hosts references unknown server group %q", accessoryName, group))
	//				}
	//			}
	//			for i, volume := range accessory.Volumes {
	//				if volume.Target == "" {
	//					errs = append(errs, fmt.Errorf("accessories.%s.volumes.%d.target is required when volume is configured", accessoryName, i))
	//					continue
	//				}
	//				if !path.IsAbs(volume.Target) {
	//					errs = append(errs, fmt.Errorf("accessories.%s.volumes.%d.target is not an absolute path", accessoryName, i))
	//				}
	//			}
	//		}
	//
	//		return errors.Join(errs...)
}
