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

func (w workflow) Rollback(ctx context.Context, configPath string, serviceName string) error {
	var deployFile config.File

	var step *ui.Step
	step = w.reporter.Step("Load deploy.yaml")
	loaded, err := config.Load(configPath)
	if err != nil {
		return step.Failed(err)
	}
	deployFile = loaded
	step.Info("loaded %s", configPath)
	err = deployFile.Validate()
	if err != nil {
		return step.Failed(err)
	}
	step.Success()

	var badHosts int
	service := deployFile.Services[serviceName]
	for _, host := range service.Hosts {
		var remoteExec = run.SSH{
			Host: host,
			Port: service.Ports[0].Target,
		}
		remoteDocker := docker.New(remoteExec)
		remoteCaddy := caddy.New(remoteExec)

		step = w.reporter.Step("[%s] Registry login", host)
		password, err := secret.Get(configPath, deployFile.Registry.Password)
		if err != nil {
			return step.Failed(err)
		}
		err = remoteDocker.Login(ctx, deployFile.Registry.Server, deployFile.Registry.Username, password, run.WithOutput(step.Output))
		if err != nil {
			return step.Failed(err)
		}
		step.Success()

		step = w.reporter.Step("[%s] Start container", host)
		// TODO:
		step.Success()

		step = w.reporter.Step("[%s] Switch caddy trafic", host)
		// FIX:
		err = remoteCaddy.Status(ctx, run.WithOutput(step.Output))
		if err != nil {
			return step.Failed(err)
		}
		step.Success()
	}

	if badHosts > 0 {
		w.reporter.Section("Rollback incomplete: %d succeeded, %d failed", len(service.Hosts)-badHosts, badHosts)
	} else {
		w.reporter.Section("Rollback completed")
	}

	return nil
}
