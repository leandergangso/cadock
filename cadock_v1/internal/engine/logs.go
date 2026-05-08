package engine

import (
	"context"
	"fmt"

	"github.com/leandergangso/cadock/internal/deploy"
	"github.com/leandergangso/cadock/internal/docker"
	"github.com/leandergangso/cadock/internal/remote"
)

// Logs streams logs for one service from selected hosts.
func (e *Engine) Logs(ctx context.Context, input LogsInput) error {
	service, ok := input.File.Services[input.Service]
	if !ok {
		return fmt.Errorf("service %q not found", input.Service)
	}

	hosts, err := SelectHosts(input.File, service.Hosts, input.Host, input.Group)
	if err != nil {
		return err
	}

	for _, host := range hosts {
		runner := remote.NewSSHRunner(host)
		client := docker.New(runner)
		name := deploy.ContainerName(input.File.Name, input.Service, "blue", 1)

		err = client.Logs(ctx, name, input.Tail, input.Follow)
		if err != nil {
			greenName := deploy.ContainerName(input.File.Name, input.Service, "green", 1)
			err = client.Logs(ctx, greenName, input.Tail, input.Follow)
		}

		if err != nil {
			return err
		}
	}

	return nil
}
