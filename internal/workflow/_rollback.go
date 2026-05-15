package workflow

import (
	"context"

	"github.com/leandergangso/cadock/internal/caddy"
	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/docker"
	"github.com/leandergangso/cadock/internal/run"
	"github.com/leandergangso/cadock/internal/secret"
	"github.com/leandergangso/cadock/internal/ui"
)

func (w workflow) RunRollback(ctx context.Context, configPath string, serviceName string) error {
	var deployFile config.File

	var step *ui.Step
	step = w.reporter.Step("Load deploy.yaml")
	loaded, err := config.Load(configPath)
	if err != nil {
		return err
	}
	deployFile = loaded
	step.Info("loaded %s", configPath)
	err = deployFile.Validate()
	if err != nil {
		return err
	}

	var badServers int
	service := deployFile.Services[serviceName]
	for _, server := range service.Servers {
		remoteExec := run.NewSSH(server, "TODO", service.Ports[0].Target, step.Output) // FIX:
		remoteDocker := docker.New(remoteExec)
		remoteCaddy := caddy.New(remoteExec)

		step = w.reporter.Step("[%s] Registry login", server)
		password, err := secret.Get(configPath, deployFile.Registry.Password)
		if err != nil {
			return err
		}
		err = remoteDocker.Login(ctx, deployFile.Registry.Server, deployFile.Registry.Username, password)
		if err != nil {
			return err
		}

		step = w.reporter.Step("[%s] Start container", server)
		// TODO:

		step = w.reporter.Step("[%s] Switch caddy trafic", server)
		// FIX:
		err = remoteCaddy.Status(ctx)
		if err != nil {
			return err
		}
	}

	if badServers > 0 {
		w.reporter.Section("Rollback incomplete: %d succeeded, %d failed", len(service.Servers)-badServers, badServers)
	} else {
		w.reporter.Section("Rollback completed")
	}

	return nil
}
