package workflow

import (
	"context"
	"fmt"

	"github.com/leandergangso/cadock/internal/caddy"
	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/docker"
	"github.com/leandergangso/cadock/internal/run"
	"github.com/leandergangso/cadock/internal/ui"
)

func RunUndeploy(ctx context.Context, file config.File) error {
	reporter := ui.NewReporter()
	defer reporter.Close()

	u := &undeploy{
		reporter: reporter,
		file:     file,
	}
	err := u.run(ctx)
	if err != nil {
		return reporter.Failed(err)
	}
	return nil
}

type undeploy struct {
	reporter *ui.Reporter
	file     config.File
}

func (u *undeploy) run(ctx context.Context) error {
	projectKey := caddy.ProjectKey(u.file)

	u.reporter.Step("Prepare undeploy %q", projectKey)
	ui.Line("  project: %s", projectKey)
	ui.Line("")
	ui.Warn("This will remove Cadock-managed containers and Caddy routes for the project.")
	ui.Warn("Project volumes will be left behind.")

	confirmed, err := ui.Confirm(ctx, fmt.Sprintf("Remove project %q from all servers?", projectKey))
	if err != nil {
		return err
	}
	if !confirmed {
		return fmt.Errorf("aborted")
	}

	for serverName, server := range u.file.Servers {
		sshRunner := run.NewSSH(server.Host, server.User, server.Port, u.reporter.Output())
		sshDocker := docker.New(sshRunner)
		sshCaddy := caddy.New(sshRunner)

		u.reporter.Step("Remove project %q from %q", projectKey, serverName)

		routeIDs, err := sshCaddy.ProjectRouteIDs(ctx, u.file)
		if err != nil {
			return fmt.Errorf("server %q list project routes: %w", serverName, err)
		}
		for _, routeID := range routeIDs {
			if err := sshCaddy.DeleteRoute(ctx, routeID); err != nil {
				return fmt.Errorf("server %q remove route %q: %w", serverName, routeID, err)
			}
		}

		containers, err := sshDocker.ContainersByLabels(ctx, map[string]string{
			"cadock-managed": "true",
			"cadock-project": projectKey,
		})
		if err != nil {
			return fmt.Errorf("server %q list project containers: %w", serverName, err)
		}
		for _, containerName := range containers {
			if err := sshDocker.Remove(ctx, containerName); err != nil {
				ui.Warn("could not remove container %q on %q: %v", containerName, serverName, err)
			}
		}

		if err := sshDocker.RemoveNetwork(ctx, "cadock-"+projectKey); err != nil {
			return fmt.Errorf("server %q remove project network: %w", serverName, err)
		}
	}

	ui.Success("Project removed")
	return nil
}
