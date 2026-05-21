package workflow

import (
	"context"
	"fmt"
	"slices"

	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/docker"
	"github.com/leandergangso/cadock/internal/run"
	"github.com/leandergangso/cadock/internal/ui"
)

func (w workflow) RunStatus(ctx context.Context, file config.File, serviceName string) error {
	serverNames := sortedKeys(file.Servers)
	if serviceName != "" {
		service, ok := file.Services[serviceName]
		if !ok {
			return fmt.Errorf("service %q not found", serviceName)
		}
		serverNames = append([]string(nil), service.Servers...)
		slices.Sort(serverNames)
	}

	for i, serverName := range serverNames {
		if i > 0 {
			ui.Line("")
		}
		server := file.Servers[serverName]
		ui.Info("Server %q", serverName)

		sshDocker := docker.New(run.NewSSH(server.Host, server.User, server.Port, nil))
		printed := false

		for _, name := range sortedKeys(file.Services) {
			if serviceName != "" && serviceName != name {
				continue
			}
			service := file.Services[name]
			if !slices.Contains(service.Servers, serverName) {
				continue
			}

			containers, err := sshDocker.ServiceContainers(ctx, file.Name, name, serverName)
			if err != nil {
				return fmt.Errorf("server %q service %q status: %w", serverName, name, err)
			}
			sortContainers(containers)

			running := 0
			for _, container := range containers {
				if container.State == "running" {
					running++
				}
			}

			desired := max(service.Replicas, 1)
			state := "missing"
			switch {
			case len(containers) == 0:
			case running == desired && len(containers) == desired:
				state = "running"
			case running >= desired:
				state = "extra"
			case running > 0:
				state = "partial"
			default:
				state = "stopped"
			}

			ui.Line("  service %-18s %s %d/%d replicas, %d container(s)", name, state, running, desired, len(containers))
			for _, container := range containers {
				containerState := container.State
				if containerState == "" {
					containerState = "unknown"
				}
				ui.Line("    %-8s %s  %s", containerState, container.Name, container.Image)
			}
			printed = true
		}

		if serviceName == "" {
			for _, name := range sortedKeys(file.Accessories) {
				accessory := file.Accessories[name]
				if !slices.Contains(accessory.Servers, serverName) {
					continue
				}

				containers, err := sshDocker.AccessoryContainers(ctx, file.Name, name, serverName)
				if err != nil {
					return fmt.Errorf("server %q accessory %q status: %w", serverName, name, err)
				}
				sortContainers(containers)

				running := 0
				for _, container := range containers {
					if container.State == "running" {
						running++
					}
				}

				state := "missing"
				switch {
				case len(containers) == 0:
				case running == 1 && len(containers) == 1:
					state = "running"
				case running >= 1:
					state = "extra"
				default:
					state = "stopped"
				}

				ui.Line("  accessory %-16s %s %d/1 containers, %d total", name, state, running, len(containers))
				for _, container := range containers {
					containerState := container.State
					if containerState == "" {
						containerState = "unknown"
					}
					ui.Line("    %-8s %s  %s", containerState, container.Name, container.Image)
				}
				printed = true
			}
		}

		if !printed {
			ui.Line("  no configured cadock containers")
		}
	}

	return nil
}
