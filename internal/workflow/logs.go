package workflow

import (
	"context"
	"fmt"
	"os"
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
		server, ok := file.Servers[serverName]
		if !ok {
			return fmt.Errorf("services.%s.servers references unknown server %q", serviceName, serverName)
		}
		fmt.Fprintf(os.Stdout, "Logs for %q on %q\n", serviceName, serverName)
		sshRunner := run.NewSSH(server.Host, server.User, server.Port, func(line string) {
			fmt.Fprintln(os.Stdout, line)
		})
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

	if serverFilter != "" && !matched {
		return fmt.Errorf("service %q is not deployed on server %q", serviceName, serverFilter)
	}

	return nil
}

func sortContainers(containers []docker.ContainerInfo) {
	sort.SliceStable(containers, func(i, j int) bool {
		return strings.Compare(containers[i].Name, containers[j].Name) < 0
	})
}
