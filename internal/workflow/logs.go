package workflow

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/docker"
	"github.com/leandergangso/cadock/internal/run"
)

func (w workflow) RunLogs(ctx context.Context, file config.File, serviceName string, serverFilter string, tail int, follow bool) error {
	service, ok := file.Services[serviceName]
	if !ok {
		return fmt.Errorf("service %q not found", serviceName)
	}

	for _, serverName := range service.Servers {
		if serverFilter != "" && serverName != serverFilter {
			continue
		}
		server, ok := file.Servers[serverName]
		if !ok {
			return fmt.Errorf("services.%s.servers references unknown server %q", serviceName, serverName)
		}
		step := w.reporter.Step("Logs for %q on %q", serviceName, serverName)
		step.Info("streaming logs")
		sshRunner := run.NewSSH(server.Host, server.User, server.Port, w.reporter.Output())
		sshDocker := docker.New(sshRunner)

		containers, err := sshDocker.ServiceContainers(ctx, file.Name, serviceName, serverName)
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
			return fmt.Errorf("no running container found for service %q on %q", serviceName, serverName)
		}
		if err := sshDocker.StreamLogs(ctx, container.Name, tail, follow); err != nil {
			return err
		}
	}

	return nil
}

func sortContainers(containers []docker.ContainerInfo) {
	sort.SliceStable(containers, func(i, j int) bool {
		return strings.Compare(containers[i].Name, containers[j].Name) > 0
	})
}
