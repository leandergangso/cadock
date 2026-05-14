package workflow

import (
	"context"
	"fmt"
	"slices"

	"github.com/leandergangso/cadock/internal/caddy"
	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/docker"
	"github.com/leandergangso/cadock/internal/git"
	"github.com/leandergangso/cadock/internal/run"
	"github.com/leandergangso/cadock/internal/secret"
	"github.com/leandergangso/cadock/internal/system"
)

type DeployOptions struct {
	Dirty bool
}

func (w workflow) Deploy(ctx context.Context, configPath string, serviceName string, opts DeployOptions) error {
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

	w.reporter.Section("Preparing deployment")

	step := w.reporter.Step("Check system dependencies")
	err := localSys.Require(ctx, []string{"git", "ssh", "docker"}, run.WithOutput(step.Output))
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

	w.reporter.Section("Deploying services")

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

	w.reporter.Success("Successfully deployed services")

	return nil
}

func (w workflow) deployBootstrap(ctx context.Context, configPath string) error {
	var err error

	localExec := run.Local{}
	localSys := system.New(localExec)

	w.reporter.Start("Bootstrapping VPS for deployment")

	step := w.reporter.Step("Load config file")
	configFile, err := config.Load(configPath)
	if err != nil {
		return step.Failed(err)
	}
	step.Info("config file loaded: %s", configPath)
	step.Success()

	step = w.reporter.Step("Check SSH client")
	err = localSys.Require(ctx, []string{"ssh"}, run.WithOutput(step.Output))
	if err != nil {
		return step.Failed(err)
	}
	step.Success()

	for _, server := range configFile.Servers {
		for _, host := range server.Hosts {
			w.reporter.Section("Bootstrap server %q", host)

			sshExec := run.SSH{
				Host: host,
				User: server.User,
				Port: server.Port,
			}
			sshSys := system.New(sshExec)
			sshCaddy := caddy.New(sshExec)
			sshDocker := docker.New(sshExec)

			step = w.reporter.Step("Check system requirements")
			isRoot, err := sshSys.IsRoot(ctx)
			if err != nil {
				return step.Failed(err)
			}
			if isRoot {
				step.Warn("using root user, we highly recommend to use another user")
			}

			whoami, err := sshSys.Whoami(ctx)
			if err != nil {
				return step.Failed(err)
			}

			distroID, err := sshSys.DistroID(ctx)
			if err != nil {
				return step.Failed(err)
			}
			if !slices.Contains([]string{"debian", "ubuntu"}, distroID) {
				return step.Failed(fmt.Errorf("%s is used, but only Debian and Ubuntu is supported", distroID))
			}

			initSys, err := sshSys.InitSystem(ctx)
			if err != nil {
				return step.Failed(err)
			}
			if initSys != "systemd" {
				return step.Failed(fmt.Errorf("systemd is required, but using: %s", initSys))
			}

			ok, err := sshSys.CanSudoWithoutPassword(ctx)
			if err != nil {
				return step.Failed(err)
			}
			if !ok {
				errMsg := `user %q missing sudo access or requires password on host %q

Fix one of these:

  1. Allow passwordless sudo:
     > sudo visudo -f /etc/sudoers.d/cadock

	 %s ALL=(root) NOPASSWD: /usr/bin/docker, /usr/bin/systemctl, /usr/bin/apt-get, /usr/bin/install, /usr/bin/mkdir, /usr/bin/chown, /usr/bin/chmod, /usr/bin/curl, /usr/bin/tee

  2. Connect as another SSH user`
				return step.Failed(fmt.Errorf(errMsg, whoami, host, whoami))
			}
			step.Success()

			step = w.reporter.Step("Ensure Caddy on remote")
			err = sshCaddy.EnsureInstalled(ctx, run.WithOutput(step.Output))
			if err != nil {
				return step.Failed(err)
			}
			step.Success()

			step = w.reporter.Step("Ensure Docker on remote")
			err = sshDocker.EnsureInstalled(ctx, run.WithOutput(step.Output))
			if err != nil {
				return step.Failed(err)
			}
			step.Success()
		}
	}

	w.reporter.Success("Successfully bootstrapped VPS")
	return nil
}
