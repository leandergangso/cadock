package workflow

import (
	"context"
	"fmt"

	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/docker"
	"github.com/leandergangso/cadock/internal/run"
)

type AccessoryStatus struct {
	Accessory string   `json:"accessory"`
	Server    string   `json:"server"`
	Container string   `json:"container"`
	Image     string   `json:"image"`
	State     string   `json:"state"`
	HostPorts []string `json:"host_ports,omitempty"`
}

func (w workflow) AccessoryStatus(ctx context.Context, file config.File, accessoryName string, serverFilter string) ([]AccessoryStatus, error) {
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

func (w workflow) RunAccessoryLogs(ctx context.Context, file config.File, accessoryName string, serverFilter string, tail int, follow bool) error {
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
		containers, err := sshDocker.AccessoryContainers(ctx, file.Name, accessoryName, serverName)
		if err != nil {
			return err
		}
		sortContainers(containers)
		var container docker.ContainerInfo
		for _, candidate := range containers {
			if candidate.State == "running" {
				container = candidate
				break
			}
		}
		if container.Name == "" {
			return fmt.Errorf("no running container found for accessory %q on %q", accessoryName, serverName)
		}
		if err := sshDocker.StreamLogs(ctx, container.Name, tail, follow); err != nil {
			return err
		}
	}
	return nil
}

func (w workflow) RunAccessoryStart(ctx context.Context, file config.File, accessoryName string, serverFilter string) error {
	return w.runAccessoryControl(ctx, file, accessoryName, serverFilter, "Start", func(ctx context.Context, d docker.Docker, name string) error {
		return d.Start(ctx, name)
	})
}

func (w workflow) RunAccessoryStop(ctx context.Context, file config.File, accessoryName string, serverFilter string) error {
	return w.runAccessoryControl(ctx, file, accessoryName, serverFilter, "Stop", func(ctx context.Context, d docker.Docker, name string) error {
		return d.Stop(ctx, name)
	})
}

func (w workflow) RunAccessoryRestart(ctx context.Context, file config.File, accessoryName string, serverFilter string) error {
	return w.runAccessoryControl(ctx, file, accessoryName, serverFilter, "Restart", func(ctx context.Context, d docker.Docker, name string) error {
		if err := d.Stop(ctx, name); err != nil {
			return err
		}
		return d.Start(ctx, name)
	})
}

func (w workflow) RunAccessoryRemove(ctx context.Context, file config.File, accessoryName string, serverFilter string, volumes bool) error {
	return w.runAccessoryControl(ctx, file, accessoryName, serverFilter, "Remove", func(ctx context.Context, d docker.Docker, name string) error {
		if volumes {
			return d.RemoveWithVolumes(ctx, name)
		}
		return d.Remove(ctx, name)
	})
}

func (w workflow) runAccessoryControl(ctx context.Context, file config.File, accessoryName string, serverFilter string, label string, op func(context.Context, docker.Docker, string) error) error {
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
