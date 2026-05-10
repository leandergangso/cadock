package engine

import (
	"context"
	"fmt"
	"slices"

	"github.com/leandergangso/cadock/internal/deploy"
	"github.com/leandergangso/cadock/internal/plan"
	"github.com/leandergangso/cadock/internal/run"
	"github.com/leandergangso/cadock/internal/system"
)

// BootstrapDeploy prepares hosts for Cadock deployments.
func BootstrapDeploy(ctx context.Context, filePath string, hostLimit string, groupLimit string, caddyMode string, reporter plan.Reporter) error {
	var file deploy.File

	p := plan.New("Bootstrap VPS hosts")

	p.Add(plan.Step("read-deploy", "Read deploy.yaml", func(ctx plan.Context) error {
		loaded, err := deploy.Load(filePath)
		if err != nil {
			return err
		}

		file = loaded
		return nil
	}))

	p.Add(plan.Step("bootstrap-hosts", "Bootstrap hosts", func(ctx plan.Context) error {
		for groupName, group := range file.Servers {
			if groupLimit != "" && groupName != groupLimit {
				continue
			}

			for _, hostName := range group.Hosts {
				if hostLimit != "" && hostName != hostLimit {
					continue
				}

				//sshExec := run.SSH{Host: run.Host{Name: hostName, Host: hostName, User: group.User, Port: group.Port}}
				sshExec := run.SSH{Host: hostLimit}

				ctx.Output("bootstrap docker on " + hostName)
				err := system.BootstrapDocker(ctx.Context(), sshExec, run.WithOutput(ctx.Output), run.WithErrorOutput(ctx.Output))
				if err != nil {
					return err
				}

				installCaddy := shouldInstallCaddy(file, groupName, caddyMode)
				if installCaddy {
					ctx.Output("bootstrap caddy on " + hostName)
					err = system.BootstrapCaddy(ctx.Context(), sshExec, run.WithOutput(ctx.Output), run.WithErrorOutput(ctx.Output))
					if err != nil {
						return err
					}
				}
			}
		}
		return nil
	}))

	if caddyMode != "auto" && caddyMode != "true" && caddyMode != "false" {
		return fmt.Errorf("invalid --caddy value %q", caddyMode)
	}

	executor := plan.NewExecutor(reporter)
	_, err := executor.Execute(ctx, p)
	return err
}

func shouldInstallCaddy(file deploy.File, groupName string, mode string) bool {
	if mode == "true" {
		return true
	}

	if mode == "false" {
		return false
	}

	for _, service := range file.Services {
		if service.Caddy == nil {
			continue
		}

		if slices.Contains(service.Hosts, groupName) {
			return true
		}
	}

	return false
}
