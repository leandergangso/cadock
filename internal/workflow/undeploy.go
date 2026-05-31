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

	projectID, err := config.ProjectIdentity(file)
	if err != nil {
		return reporter.Failed(err)
	}

	u := &undeploy{
		reporter:  reporter,
		file:      file,
		projectID: projectID,
		managed:   docker.NewManagedProject(projectID),
	}
	err = u.run(ctx)
	if err != nil {
		return reporter.Failed(err)
	}
	return nil
}

type undeploy struct {
	reporter  *ui.Reporter
	file      config.File
	projectID string
	managed   docker.ManagedProject
}

func (u *undeploy) run(ctx context.Context) error {
	u.reporter.Step("Prepare undeploy %q", u.projectID)
	ui.Line("  project: %s", u.projectID)
	ui.Line("")
	ui.Warn("This will remove Cadock-managed containers and Caddy routes for the project.")
	ui.Warn("Project volumes will be left behind.")

	confirmed, err := ui.Confirm(ctx, fmt.Sprintf("Remove project %q from all servers?", u.projectID))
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

		u.reporter.Step("Remove project %q from %q", u.projectID, serverName)

		if err := sshCaddy.PruneProjectRoutes(ctx, u.projectID); err != nil {
			return fmt.Errorf("server %q remove project routes: %w", serverName, err)
		}

		containers, err := sshDocker.ContainersByLabels(ctx, u.managed.BaseLabels())
		if err != nil {
			return fmt.Errorf("server %q list project containers: %w", serverName, err)
		}
		for _, containerName := range containers {
			if err := sshDocker.Remove(ctx, containerName); err != nil {
				ui.Warn("could not remove container %q on %q: %v", containerName, serverName, err)
			}
		}

		if err := sshDocker.RemoveNetwork(ctx, u.managed.NetworkName()); err != nil {
			return fmt.Errorf("server %q remove project network: %w", serverName, err)
		}
	}

	return nil
}
