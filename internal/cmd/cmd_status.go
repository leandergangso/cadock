package cmd

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/docker"
	"github.com/leandergangso/cadock/internal/run"
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/spf13/cobra"
)

func newStatusCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status [service]",
		Short: "Show deployed containers",
		Args:  maximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			var service string
			if len(args) == 1 {
				service = args[0]
			}
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			return runStatus(ctx, file, service)
		},
	}

	return cmd
}

func runStatus(ctx context.Context, file config.File, service string) error {
	serverNames := file.ServerNames()
	if service != "" {
		serviceConfig, err := file.Service(service)
		if err != nil {
			return err
		}
		serverNames = slices.Clone(serviceConfig.Servers)
		slices.Sort(serverNames)
	}

	for i, serverName := range serverNames {
		if i > 0 {
			ui.Line("")
		}
		server, err := file.Server(serverName)
		if err != nil {
			return fmt.Errorf("services.%s.servers: %w", service, err)
		}
		ui.Info("Server %q", serverName)

		sshDocker := docker.New(run.NewSSH(server.Host, server.User, server.Port, nil))
		printed := false

		for _, name := range file.ServiceNames() {
			if service != "" && service != name {
				continue
			}
			svc, err := file.Service(name)
			if err != nil {
				return err
			}
			if !slices.Contains(svc.Servers, serverName) {
				continue
			}

			containers, err := sshDocker.ContainersByPrefix(ctx, docker.ServiceContainerPrefix(file.Name, name, serverName))
			if err != nil {
				return fmt.Errorf("server %q service %q status: %w", serverName, name, err)
			}
			slices.SortFunc(containers, func(a, b docker.ContainerInfo) int {
				return strings.Compare(a.Name, b.Name)
			})

			running := 0
			for _, container := range containers {
				if container.State == "running" {
					running++
				}
			}

			desired := svc.ReplicaCount()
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

		if service == "" {
			for _, name := range file.AccessoryNames() {
				accessory, err := file.Accessory(name)
				if err != nil {
					return err
				}
				if !slices.Contains(accessory.Servers, serverName) {
					continue
				}

				containers, err := sshDocker.ContainersByPrefix(ctx, docker.AccessoryContainerPrefix(file.Name, name, serverName))
				if err != nil {
					return fmt.Errorf("server %q accessory %q status: %w", serverName, name, err)
				}
				slices.SortFunc(containers, func(a, b docker.ContainerInfo) int {
					return strings.Compare(a.Name, b.Name)
				})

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
