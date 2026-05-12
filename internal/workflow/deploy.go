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
	"github.com/leandergangso/cadock/internal/ui"
)

type DeployOptions struct {
	ConfigPath  string
	Dirty       bool
	ServiceName string
}

func Deploy(
	ctx context.Context,
	reporter *ui.Reporter,
	opts DeployOptions,
) error {
	var deployFile config.File

	var localExec run.Local
	localDocker := docker.New(localExec)
	gitClient := git.New()

	var step *ui.Step
	if !opts.Dirty {
		//step = reporter.Step("Check host state") // include git & deps like docker is instaled
		step = reporter.Step("Check GIT state")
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

	step = reporter.Step("Load deploy.yaml")
	loaded, err := config.Load(opts.ConfigPath)
	if err != nil {
		return step.Failed(err)
	}
	deployFile = loaded
	step.Info("loaded %s", opts.ConfigPath)
	err = deployFile.Validate()
	if err != nil {
		return step.Failed(err)
	}
	step.Success()

	step = reporter.Step("Registry login")
	password, err := secret.Get(opts.ConfigPath, deployFile.Registry.Password)
	if err != nil {
		return step.Failed(err)
	}
	err = localDocker.Login(ctx, deployFile.Registry.Server, deployFile.Registry.Username, password, run.WithOutput(step.Output))
	if err != nil {
		return step.Failed(err)
	}
	step.Success()

	step = reporter.Step("Build images")
	for name, service := range deployFile.Services {
		//if service.Build == nil {
		//	step.Info("skip " + name + ": no build config")
		//	continue
		//}
		step.Info("build: %s", name)
		image := config.ResolveImage(deployFile.Registry, service.Image, "") // FIX: tag
		spec := docker.BuildSpec{
			Image:      image,
			Context:    service.Build.Context,
			Dockerfile: service.Build.Dockerfile,
		}
		err := localDocker.Build(ctx, spec, run.WithOutput(step.Output))
		if err != nil {
			return step.Failed(err)
		}
	}
	step.Success()

	step = reporter.Step("Push images")
	for _, service := range deployFile.Services {
		image := config.ResolveImage(deployFile.Registry, service.Image, "") // FIX: tag
		err := localDocker.Push(ctx, image, run.WithOutput(step.Output))
		if err != nil {
			return step.Failed(err)
		}
	}
	step.Success()

	step = reporter.Step("Deploy to hosts")
	for name, service := range deployFile.Services {
		// NOTE: prefer doing one task one all hosts rather than completing one host at a time

		//for _, host := range service.Hosts {
			//w.reporter.Section("Preflight check %s on %s", name, host)
			// check sudo access and such on all hosts before doing any work
		//}
		for _, host := range service.Hosts {
			step.Info("deploy to host: %s", host)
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

			image := config.ResolveImage(deployFile.Registry, service.Image, "") // FIX: tag
			err = remoteDocker.Pull(ctx, image, run.WithOutput(step.Output))
			if err != nil {
				return step.Failed(err)
			}
			networkName := fmt.Sprintf("cadock-%s", name)
			err = remoteDocker.EnsureNetwork(ctx, networkName, run.WithOutput(step.Output))
			if err != nil {
				return step.Failed(err)
			}
			// NOTE: secrets are currently being left out - add to ENV ?
			err = remoteDocker.Create(ctx, docker.ContainerSpec{
				Name:       name,
				Image:      image,
				Network:    networkName,
				Port:       service.Ports[0].Target, // FIX:
				Entrypoint: service.Entrypoint,
				Command:    service.Command,
				Env:        service.Env, // FIX: resolve from envfile, env
				// EnvFile: secretTmpFilePath,
				Volumes: service.Volumes,
				Labels: map[string]string{
					"cadock-managed": "true",
					"cadock-port":    "...",
					"cadock-...":     "...",
				},
			}, run.WithOutput(step.Output))
			if err != nil {
				return step.Failed(err)
			}
			err = remoteDocker.Start(ctx, name, run.WithOutput(step.Output))
			if err != nil {
				return step.Failed(err)
			}
			containerPorts, err := remoteDocker.ContainerHostPorts(ctx, name)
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
		}
	}
	step.Success()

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
