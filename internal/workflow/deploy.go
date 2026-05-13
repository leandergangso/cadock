package workflow

import (
	"context"
	"fmt"

	"github.com/leandergangso/cadock/internal/caddy"
	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/docker"
	"github.com/leandergangso/cadock/internal/git"
	"github.com/leandergangso/cadock/internal/run"
	"github.com/leandergangso/cadock/internal/secret"
	"github.com/leandergangso/cadock/internal/system"
	"github.com/leandergangso/cadock/internal/ui"
)

type DeployOptions struct {
	Dirty bool
}

func (w workflow) Deploy(ctx context.Context, configPath string, serviceName string, opts DeployOptions) error {
	form := ui.NewForms(nil, nil, ui.FormOptions{
		NoInput:    false,
		NoColor:    false,
		Accessible: false,
	})
	ok, err := form.Confirm(ctx, ui.ConfirmOptions{
		Title:       "Ready to bootstrap VPS?",
		Description: "",
		Default:     false,
	})
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("stopped by user")
	}

	var localExec run.Local
	localDocker := docker.New(localExec)
	localSys := system.New(localExec)
	gitClient := git.New()

	//err := checkSystemDependencies(ctx, reporter, localSys)
	//if err != nil {
	//	return err
	//}
	//err = checkGitState(ctx, reporter, gitClient)
	//if err != nil {
	//	return err
	//}

	step := w.reporter.Step("Check system dependencies")
	err = localSys.Require(ctx, []string{"git", "ssh", "docker"}, run.WithOutput(step.Output))
	if err != nil {
		return step.Failed(err)
	}
	step.Success()

	if !opts.Dirty {
		step = w.reporter.Step("Check GIT state")
		isDirty, err := gitClient.IsDirty(ctx)
		if err != nil {
			return step.Failed(err)
		}
		if isDirty {
			return step.Failed(fmt.Errorf("git is in a dirty state, stash or commit changes"))
		}
		step.Success()
	}

	//step = reporter.Step("Check VPS state")
	// TODO: check if vps is bootstrapped, if not ask user to do so
	// bootstrapPlan := BootstrapVPS(...)
	//step.Success()

	step = w.reporter.Step("Load config file")
	configFile, err := config.Load(configPath)
	if err != nil {
		return step.Failed(err)
	}
	step.Info("config file loaded: %s", configPath)
	step.Success()

	step = w.reporter.Step("Registry login")
	password, err := secret.Get(configPath, configFile.Registry.Password)
	if err != nil {
		return step.Failed(err)
	}
	err = localDocker.Login(ctx, configFile.Registry.Server, configFile.Registry.Username, password, run.WithOutput(step.Output))
	if err != nil {
		return step.Failed(err)
	}
	step.Success()

	step = w.reporter.Step("Build & push images")
	for name, service := range configFile.Services {
		if serviceName != "" && serviceName != name {
			continue
		}
		image := config.ResolveImage(configFile.Registry, service.Image, "") // FIX: tag
		spec := docker.BuildSpec{
			Image:      image,
			Context:    service.Build.Context,
			Dockerfile: service.Build.Dockerfile,
		}
		step.Info("build: %s", name)
		err := localDocker.Build(ctx, spec, run.WithOutput(step.Output))
		if err != nil {
			return step.Failed(err)
		}
		step.Info("push: %s", name)
		err = localDocker.Push(ctx, image, run.WithOutput(step.Output))
		if err != nil {
			return step.Failed(err)
		}
	}
	step.Success()

	for serviceName, service := range configFile.Services {
		for _, host := range service.Hosts {
			step = w.reporter.Step("[%s] Deploying %s", host, serviceName)
			var remoteExec = run.SSH{
				Host: host,
				Port: service.Ports[0].Target, // FIX:
			}
			remoteDocker := docker.New(remoteExec)
			remoteCaddy := caddy.New(remoteExec)

			//diskUsage, err := sshSys.DiskUsagePercentage(ctx)
			//if err != nil {
			//	return step.Failed(err)
			//}
			//if diskUsage > 80 {
			//	step.Warn("disk usage is at %d%", diskUsage)
			//}

			//memUsage, err := sshSys.MemUsagePercentage(ctx)
			//if err != nil {
			//	return step.Failed(err)
			//}
			//if memUsage > 80 {
			//	step.Warn("mem usage is at %d%", diskUsage)
			//}

			image := config.ResolveImage(configFile.Registry, service.Image, "") // FIX: tag
			err = remoteDocker.Pull(ctx, image, run.WithOutput(step.Output))
			if err != nil {
				return step.Failed(err)
			}
			networkName := fmt.Sprintf("cadock-%s", serviceName)
			err = remoteDocker.EnsureNetwork(ctx, networkName, run.WithOutput(step.Output))
			if err != nil {
				return step.Failed(err)
			}
			// NOTE: secrets are currently being left out - add to ENV ?
			err = remoteDocker.Create(ctx, docker.ContainerSpec{
				Name:       serviceName,
				Image:      image,
				Network:    networkName,
				Port:       service.Ports[0].Target, // FIX:
				Entrypoint: service.Entrypoint,
				Command:    service.Command,
				Env:        service.Env, // FIX: resolve from envfile, env
				// EnvFile: secretTmpFilePath,
				Volumes: service.Volumes, // FIX:
				Labels: map[string]string{
					"cadock.managed":        "true",
					"cadock.project":        "project",
					"cadock.service":        "service",
					"cadock.kind":           "service|accessory",
					"cadock.release":        "<git-sha-or-tag>",
					"cadock.config-hash":    "hash",
					"cadock.role":           "web|worker",
					"cadock.created-at":     "unix-or-rfc3339",
					"cadock.container-port": "8080",
					"cadock.published-port": "49153",
				},
			}, run.WithOutput(step.Output))
			if err != nil {
				return step.Failed(err)
			}
			err = remoteDocker.Start(ctx, serviceName, run.WithOutput(step.Output))
			if err != nil {
				return step.Failed(err)
			}
			containerPorts, err := remoteDocker.ContainerHostPorts(ctx, serviceName)
			if err != nil {
				return step.Failed(err)
			}
			if len(containerPorts) < 1 {
				// NOTE: should perhaps stop and remove container
				return step.Failed(fmt.Errorf("failed to get container port"))
			}
			// TODO: get ahold of the assigned-port used new container

			// TODO:
			// find ephemeral port - docker run -d -p 127.0.0.1::<port> <image:tag>
			// setup network if not existing
			// run image with env & secrets
			// wait on container health
			// switch trafic through caddy
			// apply caddy service options (should revert on any errors)
			// wait for graceperiod to ensure no errors
			// drain old conatiner, gracefully
			// stop old container (keep alive for easy rollback)
			// remove containers more than 3 latest
			err = remoteCaddy.Status(ctx, run.WithOutput(step.Output))
			//err := deployServicePlaceholder(ctx, file, name, service, image, hostLimit, groupLimit, skipHealthcheck)
			if err != nil {
				return step.Failed(err)
			}
			step.Success()
		}
	}

	return nil
}

//func deployServicePlaceholder(ctx context.Context, file deploy.File, name string, service deploy.Service, image string, hostLimit string, groupLimit string, skipHealthcheck bool) error {
//	for _, groupName := range service.Hosts {
//		if groupLimit != "" && groupName != groupLimit {
//			continue
//		}
//
//		group := file.Servers[groupName]
//		for _, hostName := range group.Hosts {
//			if hostLimit != "" && hostName != hostLimit {
//				continue
//			}
//
//			//runner := run.SSH{Host: run.Host{Name: hostName, Host: hostName, User: group.User, Port: group.Port}}
//			runner := run.SSH{
//				Host: hostLimit,
//				Port: group.Port,
//			}
//			remoteDocker := docker.New(runner)
//
//			ctx.Output("deploy " + name + " to " + hostName)
//
//			err := remoteDocker.Pull(ctx.Context, image, run.WithCombined(ctx.Output))
//			if err != nil {
//				return err
//			}
//
//			if service.Caddy != nil {
//				ctx.Output("caddy route would be updated for " + name)
//			}
//
//			if service.Healthcheck != nil && !skipHealthcheck {
//				ctx.Output("healthcheck " + service.Healthcheck.Path)
//			}
//		}
//	}
//	return nil
//}

//func loadDeployFile(ctx context.Context, reporter *ui.Reporter, configPath string) (config.File, error) {
//	var configFile config.File
//	step := reporter.Step("Load deploy.yaml")
//	loaded, err := config.Load(configPath)
//	if err != nil {
//		return configFile, step.Failed(err)
//	}
//	configFile = loaded
//	step.Info("loaded %s", configPath)
//	err = configFile.Validate()
//	if err != nil {
//		return configFile, step.Failed(err)
//	}
//	step.Success()
//	return configFile, nil
//}
//
//func checkSystemDependencies(ctx context.Context, reporter *ui.Reporter, sys system.System) error {
//	step := reporter.Step("Check system dependencies")
//	err := sys.Require(ctx, []string{"git", "ssh", "docker"}, run.WithOutput(step.Output))
//	if err != nil {
//		return step.Failed(err)
//	}
//	step.Success()
//	return nil
//}
//
//func checkGitState(ctx context.Context, reporter *ui.Reporter, gitClient git.Git) error {
//	step := reporter.Step("Check GIT state")
//	isDirty, err := gitClient.IsDirty(ctx)
//	if err != nil {
//		return step.Failed(err)
//	}
//	if isDirty {
//		return step.Failed(fmt.Errorf("git is in a dirty state, stash or commit changes"))
//	}
//	step.Success()
//	return nil
//}
