package engine

import (
	"context"
	"fmt"

	"github.com/leandergangso/cadock/internal/deploy"
	"github.com/leandergangso/cadock/internal/plan"
	"github.com/leandergangso/cadock/internal/run"
	"github.com/leandergangso/cadock/internal/system"
)

// Bootstrap prepares VPS hosts for Docker and Caddy.
func (engine Engine) Bootstrap(ctx context.Context, flags BootstrapFlags) error {
	file, err := deploy.Load(flags.File)
	if err != nil {
		return err
	}

	err = file.Validate()
	if err != nil {
		return err
	}

	p := plan.New("Bootstrap VPS hosts")

	for groupName, server := range file.Servers {
		if flags.Group != "" && flags.Group != groupName {
			continue
		}

		for _, hostName := range server.Hosts {
			if flags.Host != "" && flags.Host != hostName {
				continue
			}

			host := run.Host{Name: hostName, Host: hostName, User: server.User, Port: server.Port}
			runner := run.SSH{Host: host}
			stepName := fmt.Sprintf("Bootstrap %s", host.String())

			p.Add(plan.NewStep("bootstrap-docker-"+hostName, stepName+" Docker", func(ctx context.Context, exec *plan.Execution) error {
				return system.BootstrapDocker(ctx, runner)
			}))

			if shouldBootstrapCaddy(file, groupName, flags.Caddy) {
				p.Add(plan.NewStep("bootstrap-caddy-"+hostName, stepName+" Caddy", func(ctx context.Context, exec *plan.Execution) error {
					return system.BootstrapCaddy(ctx, runner)
				}))
			}
		}
	}

	return engine.execute(ctx, p)
}

func shouldBootstrapCaddy(file deploy.File, group string, mode string) bool {
	if mode == "true" {
		return true
	}

	if mode == "false" {
		return false
	}

	for _, service := range file.Services {
		if len(service.Caddy.Domains) == 0 {
			continue
		}

		for _, serviceGroup := range service.Hosts {
			if serviceGroup == group {
				return true
			}
		}
	}

	return false
}
