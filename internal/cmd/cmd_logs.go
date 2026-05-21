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

func newLogsCmd(global *globalFlags) *cobra.Command {
	var flags struct {
		server string
		tail   int
		follow bool
	}

	cmd := &cobra.Command{
		Use:   "logs <service>",
		Short: "Show service logs",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			file, err := config.Load(global.ConfigPath)
			if err != nil {
				return err
			}
			return runLogs(cmd.Context(), file, args[0], flags.server, flags.tail, flags.follow)
		},
	}

	cmd.Flags().StringVar(&flags.server, "server", "", "limit logs to one server")
	cmd.Flags().IntVar(&flags.tail, "tail", 200, "number of log lines")
	cmd.Flags().BoolVarP(&flags.follow, "follow", "f", false, "follow logs")

	return cmd
}

func runLogs(ctx context.Context, file config.File, serviceName string, serverFilter string, tail int, follow bool) error {
	service, err := file.Service(serviceName)
	if err != nil {
		return err
	}
	if serverFilter == "" {
		switch len(service.Servers) {
		case 0:
			return fmt.Errorf("service %q is not deployed on any servers", serviceName)
		case 1:
		default:
			return fmt.Errorf("service %q runs on multiple servers; use --server", serviceName)
		}
	}

	matched := false
	for _, serverName := range service.Servers {
		if serverFilter != "" && serverName != serverFilter {
			continue
		}
		matched = true
		server, err := file.Server(serverName)
		if err != nil {
			return fmt.Errorf("services.%s.servers: %w", serviceName, err)
		}
		ui.Line("Logs for %q on %q", serviceName, serverName)
		sshDocker := docker.New(run.NewSSH(server.Host, server.User, server.Port, func(line string) {
			ui.Line("%s", line)
		}))

		containers, err := sshDocker.ContainersByPrefix(ctx, docker.ServiceContainerPrefix(file.Name, serviceName, serverName))
		if err != nil {
			return err
		}
		slices.SortFunc(containers, func(a, b docker.ContainerInfo) int {
			return strings.Compare(a.Name, b.Name)
		})

		var container docker.ContainerInfo
		for _, candidate := range containers {
			if candidate.State == "running" {
				container = candidate
				break
			}
		}
		if container.Name == "" {
			return fmt.Errorf("no running container found for service %q on %q", serviceName, serverName)
		}
		if err := sshDocker.StreamLogs(ctx, container.Name, tail, follow); err != nil {
			return err
		}
	}

	if serverFilter != "" && !matched {
		return fmt.Errorf("service %q is not deployed on server %q", serviceName, serverFilter)
	}
	return nil
}
