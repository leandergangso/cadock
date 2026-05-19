package workflow

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/leandergangso/cadock/internal/caddy"
	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/docker"
	"github.com/leandergangso/cadock/internal/run"
)

type ServiceStatus struct {
	Service    string   `json:"service"`
	Server     string   `json:"server"`
	Container  string   `json:"container"`
	Image      string   `json:"image"`
	State      string   `json:"state"`
	Generation string   `json:"generation,omitempty"`
	Upstream   string   `json:"upstream,omitempty"`
	HostPorts  []string `json:"host_ports,omitempty"`
}

type AccessoryStatus struct {
	Accessory string   `json:"accessory"`
	Server    string   `json:"server"`
	Container string   `json:"container"`
	Image     string   `json:"image"`
	State     string   `json:"state"`
	HostPorts []string `json:"host_ports,omitempty"`
}

func (w workflow) Status(ctx context.Context, configPath string, serviceName string, serverFilter string) ([]ServiceStatus, error) {
	file, err := config.Load(configPath)
	if err != nil {
		return nil, err
	}

	var out []ServiceStatus
	for name, service := range file.Services {
		if serviceName != "" && name != serviceName {
			continue
		}
		for _, serverName := range service.Servers {
			if serverFilter != "" && serverName != serverFilter {
				continue
			}
			server := file.Servers[serverName]
			sshExec := run.NewSSH(server.Host, server.User, server.Port, nil)
			sshDocker := docker.New(sshExec)
			sshCaddy := caddy.New(sshExec)

			containers, err := sshDocker.ServiceContainers(ctx, file.Name, name, serverName)
			if err != nil {
				return nil, err
			}
			sortContainers(containers)

			upstream := ""
			if service.Caddy != nil {
				current, err := sshCaddy.CurrentUpstream(ctx, caddy.ProxyID(file.Name, name))
				if err == nil {
					upstream = current
				}
			}
			for _, container := range containers {
				out = append(out, ServiceStatus{
					Service:    name,
					Server:     serverName,
					Container:  container.Name,
					Image:      container.Image,
					State:      container.State,
					Generation: container.Labels["cadock.generation"],
					Upstream:   upstream,
					HostPorts:  container.HostPorts,
				})
			}
		}
	}

	if serviceName != "" && len(out) == 0 {
		if _, ok := file.Services[serviceName]; !ok {
			return nil, fmt.Errorf("service %q not found", serviceName)
		}
	}

	return out, nil
}

func (w workflow) RunLogs(ctx context.Context, configPath string, serviceName string, serverFilter string, tail int, follow bool) error {
	file, err := config.Load(configPath)
	if err != nil {
		return err
	}
	if serviceName == "" {
		return fmt.Errorf("service is required")
	}
	service, ok := file.Services[serviceName]
	if !ok {
		return fmt.Errorf("service %q not found", serviceName)
	}

	for _, serverName := range service.Servers {
		if serverFilter != "" && serverName != serverFilter {
			continue
		}
		server := file.Servers[serverName]
		step := w.reporter.Step("Logs for %q on %q", serviceName, serverName)
		sshExec := run.NewSSH(server.Host, server.User, server.Port, step.Output)
		sshDocker := docker.New(sshExec)
		container, err := latestRunningContainer(ctx, sshDocker, file.Name, serviceName, serverName)
		if err != nil {
			return err
		}
		if err := sshDocker.StreamLogs(ctx, container.Name, tail, follow); err != nil {
			return err
		}
	}
	return nil
}

type containerOperation func(context.Context, docker.Docker, string) error

func (w workflow) RunStart(ctx context.Context, configPath string, serviceName string, serverFilter string, all bool) error {
	return w.runServiceControl(ctx, configPath, serviceName, serverFilter, "Start", all, func(ctx context.Context, d docker.Docker, name string) error {
		return d.Start(ctx, name)
	})
}

func (w workflow) RunStop(ctx context.Context, configPath string, serviceName string, serverFilter string, all bool) error {
	return w.runServiceControl(ctx, configPath, serviceName, serverFilter, "Stop", all, func(ctx context.Context, d docker.Docker, name string) error {
		return d.Stop(ctx, name)
	})
}

func (w workflow) RunRestart(ctx context.Context, configPath string, serviceName string, serverFilter string, all bool) error {
	return w.runServiceControl(ctx, configPath, serviceName, serverFilter, "Restart", all, func(ctx context.Context, d docker.Docker, name string) error {
		if err := d.Stop(ctx, name); err != nil {
			return err
		}
		return d.Start(ctx, name)
	})
}

func (w workflow) RunRemove(ctx context.Context, configPath string, serviceName string, serverFilter string, all bool, volumes bool) error {
	return w.runServiceControl(ctx, configPath, serviceName, serverFilter, "Remove", all, func(ctx context.Context, d docker.Docker, name string) error {
		if volumes {
			return d.RemoveWithVolumes(ctx, name)
		}
		return d.Remove(ctx, name)
	})
}

func (w workflow) runServiceControl(ctx context.Context, configPath string, serviceName string, serverFilter string, label string, all bool, op containerOperation) error {
	file, err := config.Load(configPath)
	if err != nil {
		return err
	}
	if serviceName == "" && !all {
		return fmt.Errorf("service is required unless --all is set")
	}

	for name, service := range file.Services {
		if !all && name != serviceName {
			continue
		}
		for _, serverName := range service.Servers {
			if serverFilter != "" && serverName != serverFilter {
				continue
			}
			server := file.Servers[serverName]
			step := w.reporter.Step("%s service %q on %q", label, name, serverName)
			sshExec := run.NewSSH(server.Host, server.User, server.Port, step.Output)
			sshDocker := docker.New(sshExec)
			containers, err := sshDocker.ServiceContainers(ctx, file.Name, name, serverName)
			if err != nil {
				return err
			}
			sortContainers(containers)
			for _, container := range containers {
				if err := op(ctx, sshDocker, container.Name); err != nil {
					return err
				}
				if !all {
					break
				}
			}
		}
	}

	if serviceName != "" && !all {
		if _, ok := file.Services[serviceName]; !ok {
			return fmt.Errorf("service %q not found", serviceName)
		}
	}
	return nil
}

func (w workflow) RunRollback(ctx context.Context, configPath string, serviceName string, serverFilter string) error {
	file, err := config.Load(configPath)
	if err != nil {
		return err
	}
	if serviceName == "" {
		return fmt.Errorf("service is required")
	}
	service, ok := file.Services[serviceName]
	if !ok {
		return fmt.Errorf("service %q not found", serviceName)
	}
	if service.Caddy == nil {
		return fmt.Errorf("service %q has no caddy route to rollback", serviceName)
	}

	for _, serverName := range service.Servers {
		if serverFilter != "" && serverName != serverFilter {
			continue
		}
		server := file.Servers[serverName]
		step := w.reporter.Step("Rollback service %q on %q", serviceName, serverName)
		sshExec := run.NewSSH(server.Host, server.User, server.Port, step.Output)
		sshDocker := docker.New(sshExec)
		sshCaddy := caddy.New(sshExec)

		containers, err := sshDocker.ServiceContainers(ctx, file.Name, serviceName, serverName)
		if err != nil {
			return err
		}
		candidate, err := rollbackCandidate(containers)
		if err != nil {
			return err
		}
		if err := sshDocker.Start(ctx, candidate.Name); err != nil {
			return err
		}
		hostPorts, err := sshDocker.ContainerHostPorts(ctx, candidate.Name)
		if err != nil {
			return err
		}
		if len(hostPorts) == 0 {
			return fmt.Errorf("rollback container %q did not publish a host port", candidate.Name)
		}
		if service.Healthcheck != nil {
			interval, timeout, err := healthcheckTiming(service.Healthcheck)
			if err != nil {
				return err
			}
			endpoint := "http://127.0.0.1:" + hostPorts[0] + service.Healthcheck.Path
			if _, err := sshDocker.WaitOnHTTP(ctx, endpoint, interval, timeout, 60); err != nil {
				return err
			}
		}
		upstream := "127.0.0.1:" + hostPorts[0]
		if err := sshCaddy.PatchUpstream(ctx, caddy.ProxyID(file.Name, serviceName), upstream); err != nil {
			return err
		}
		if err := sshDocker.StopOldServiceContainers(ctx, file.Name, serviceName, serverName, candidate.Name); err != nil {
			return err
		}
		step.Info("rolled back caddy upstream to %s", upstream)
	}
	return nil
}

func (w workflow) AccessoryStatus(ctx context.Context, configPath string, accessoryName string, serverFilter string) ([]AccessoryStatus, error) {
	file, err := config.Load(configPath)
	if err != nil {
		return nil, err
	}

	var out []AccessoryStatus
	for name, accessory := range file.Accessories {
		if accessoryName != "" && name != accessoryName {
			continue
		}
		for _, serverName := range accessory.Servers {
			if serverFilter != "" && serverName != serverFilter {
				continue
			}
			server := file.Servers[serverName]
			sshExec := run.NewSSH(server.Host, server.User, server.Port, nil)
			sshDocker := docker.New(sshExec)
			containers, err := sshDocker.AccessoryContainers(ctx, file.Name, name, serverName)
			if err != nil {
				return nil, err
			}
			sortContainers(containers)
			for _, container := range containers {
				out = append(out, AccessoryStatus{
					Accessory: name,
					Server:    serverName,
					Container: container.Name,
					Image:     container.Image,
					State:     container.State,
					HostPorts: container.HostPorts,
				})
			}
		}
	}

	if accessoryName != "" && len(out) == 0 {
		if _, ok := file.Accessories[accessoryName]; !ok {
			return nil, fmt.Errorf("accessory %q not found", accessoryName)
		}
	}
	return out, nil
}

func (w workflow) RunAccessoryLogs(ctx context.Context, configPath string, accessoryName string, serverFilter string, tail int, follow bool) error {
	file, err := config.Load(configPath)
	if err != nil {
		return err
	}
	accessory, ok := file.Accessories[accessoryName]
	if !ok {
		return fmt.Errorf("accessory %q not found", accessoryName)
	}

	for _, serverName := range accessory.Servers {
		if serverFilter != "" && serverName != serverFilter {
			continue
		}
		server := file.Servers[serverName]
		step := w.reporter.Step("Logs for accessory %q on %q", accessoryName, serverName)
		sshExec := run.NewSSH(server.Host, server.User, server.Port, step.Output)
		sshDocker := docker.New(sshExec)
		container, err := latestAccessoryContainer(ctx, sshDocker, file.Name, accessoryName, serverName)
		if err != nil {
			return err
		}
		if err := sshDocker.StreamLogs(ctx, container.Name, tail, follow); err != nil {
			return err
		}
	}
	return nil
}

func (w workflow) RunAccessoryStart(ctx context.Context, configPath string, accessoryName string, serverFilter string) error {
	return w.runAccessoryControl(ctx, configPath, accessoryName, serverFilter, "Start", func(ctx context.Context, d docker.Docker, name string) error {
		return d.Start(ctx, name)
	})
}

func (w workflow) RunAccessoryStop(ctx context.Context, configPath string, accessoryName string, serverFilter string) error {
	return w.runAccessoryControl(ctx, configPath, accessoryName, serverFilter, "Stop", func(ctx context.Context, d docker.Docker, name string) error {
		return d.Stop(ctx, name)
	})
}

func (w workflow) RunAccessoryRestart(ctx context.Context, configPath string, accessoryName string, serverFilter string) error {
	return w.runAccessoryControl(ctx, configPath, accessoryName, serverFilter, "Restart", func(ctx context.Context, d docker.Docker, name string) error {
		if err := d.Stop(ctx, name); err != nil {
			return err
		}
		return d.Start(ctx, name)
	})
}

func (w workflow) RunAccessoryRemove(ctx context.Context, configPath string, accessoryName string, serverFilter string, volumes bool) error {
	return w.runAccessoryControl(ctx, configPath, accessoryName, serverFilter, "Remove", func(ctx context.Context, d docker.Docker, name string) error {
		if volumes {
			return d.RemoveWithVolumes(ctx, name)
		}
		return d.Remove(ctx, name)
	})
}

func (w workflow) runAccessoryControl(ctx context.Context, configPath string, accessoryName string, serverFilter string, label string, op containerOperation) error {
	file, err := config.Load(configPath)
	if err != nil {
		return err
	}
	accessory, ok := file.Accessories[accessoryName]
	if !ok {
		return fmt.Errorf("accessory %q not found", accessoryName)
	}

	for _, serverName := range accessory.Servers {
		if serverFilter != "" && serverName != serverFilter {
			continue
		}
		server := file.Servers[serverName]
		step := w.reporter.Step("%s accessory %q on %q", label, accessoryName, serverName)
		sshExec := run.NewSSH(server.Host, server.User, server.Port, step.Output)
		sshDocker := docker.New(sshExec)
		containers, err := sshDocker.AccessoryContainers(ctx, file.Name, accessoryName, serverName)
		if err != nil {
			return err
		}
		sortContainers(containers)
		for _, container := range containers {
			if err := op(ctx, sshDocker, container.Name); err != nil {
				return err
			}
		}
	}
	return nil
}

func latestRunningContainer(ctx context.Context, d docker.Docker, project string, service string, server string) (docker.ContainerInfo, error) {
	containers, err := d.ServiceContainers(ctx, project, service, server)
	if err != nil {
		return docker.ContainerInfo{}, err
	}
	sortContainers(containers)
	for _, container := range containers {
		if container.State == "running" {
			return container, nil
		}
	}
	return docker.ContainerInfo{}, fmt.Errorf("no running container found for service %q on %q", service, server)
}

func latestAccessoryContainer(ctx context.Context, d docker.Docker, project string, accessory string, server string) (docker.ContainerInfo, error) {
	containers, err := d.AccessoryContainers(ctx, project, accessory, server)
	if err != nil {
		return docker.ContainerInfo{}, err
	}
	sortContainers(containers)
	for _, container := range containers {
		if container.State == "running" {
			return container, nil
		}
	}
	return docker.ContainerInfo{}, fmt.Errorf("no running container found for accessory %q on %q", accessory, server)
}

func rollbackCandidate(containers []docker.ContainerInfo) (docker.ContainerInfo, error) {
	sortContainers(containers)
	for _, container := range containers {
		if container.State != "running" {
			return container, nil
		}
	}
	return docker.ContainerInfo{}, fmt.Errorf("no stopped previous container found")
}

func sortContainers(containers []docker.ContainerInfo) {
	sort.SliceStable(containers, func(i, j int) bool {
		left := containers[i].Created
		right := containers[j].Created
		if left == right {
			return strings.Compare(containers[i].Name, containers[j].Name) < 0
		}
		return left > right
	})
}
