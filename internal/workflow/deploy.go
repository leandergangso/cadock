package workflow

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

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
	AllowDirty bool
}

func (w workflow) RunDeploy(ctx context.Context, configPath string, serviceName string, opts DeployOptions) error {
	var step *ui.Step

	localExec := run.NewLocal(step.Output)
	localDocker := docker.New(localExec)
	localSys := system.New(localExec)
	gitClient := git.New()

	w.reporter.Section("Pre deployment")

	step = w.reporter.Step("Check client system")
	err := localSys.Require(ctx, []string{"git", "ssh", "docker"})
	if err != nil {
		return err
	}
	step.Info("system looks good")

	step = w.reporter.Step("Check GIT state")
	isDirty, err := gitClient.IsDirty(ctx)
	if err != nil {
		return err
	}
	if !opts.AllowDirty && isDirty {
		return fmt.Errorf("git worktree is dirty, stash or commit changes")
	}
	step.Info("git worktree is clean")

	step = w.reporter.Step("Load config file: %s", configPath)
	configFile, err := config.Load(configPath)
	if err != nil {
		return err
	}
	step.Info("config file loaded")

	step = w.reporter.Step("Login to container registry")
	password, err := secret.Get(configPath, configFile.Registry.Password)
	if err != nil {
		return err
	}
	err = localDocker.Login(ctx, configFile.Registry.Server, configFile.Registry.Username, password)
	if err != nil {
		return err
	}
	step.Info("login successfull")

	for name, service := range configFile.Services {
		if serviceName != "" && serviceName != name {
			continue
		}
		step = w.reporter.Step("Build & push image for %q", name)
		tag, err := gitClient.ShortSHA(ctx)
		if err != nil {
			return err
		}
		if isDirty {
			tag += fmt.Sprintf("-dirty-%d", time.Now().Unix())
		}
		if !strings.Contains(service.Image, configFile.Registry.Server) {
			step.Warn("image %q uses different registry than in config %q", service.Image, configFile.Registry.Server)
			step.Info("using registry specified by config %q", configFile.Registry.Server)
		}
		image := config.ResolveImage(service.Image)
		spec := docker.BuildSpec{
			Image:      image,
			Tag:        tag,
			ContextDir: service.Build.Context,
			Dockerfile: service.Build.Dockerfile,
		}
		step.Info("build image: %s", image)
		err = localDocker.Build(ctx, spec)
		if err != nil {
			return err
		}
		step.Info("push image: %s", image)
		err = localDocker.Push(ctx, configFile.Registry.Server, image, tag)
		if err != nil {
			return err
		}
	}

	// FIX:
	for _, service := range configFile.Servers {
		//server, ok := configFile.Servers[service.Hosts]
		//if !ok {
		//	return fmt.Errorf("", name)
		//}
		for _, host := range service.Hosts {
			//step = w.reporter.Step("Deploy %q on %q", name, server.)
			sshExec := run.SSH{
				Host: host,
				User: service.User,
				Port: service.Port,
			}
			sshSys := system.New(sshExec)
			sshCaddy := caddy.New(sshExec)
			sshDocker := docker.New(sshExec)

			ok, err := sshSys.IsRoot(ctx)
			if err != nil {
				return err
			}
			if ok {
				step.Warn("using root user, we highly recommend to use another user")
			}

			whoami, err := sshSys.Whoami(ctx)
			if err != nil {
				return err
			}

			distroID, err := sshSys.DistroID(ctx)
			if err != nil {
				return err
			}
			if !slices.Contains([]string{"debian", "ubuntu"}, distroID) {
				return fmt.Errorf("%s is used, but only Debian and Ubuntu is supported", distroID)
			}

			initSys, err := sshSys.InitSystem(ctx)
			if err != nil {
				return err
			}
			if initSys != "systemd" {
				return fmt.Errorf("systemd is required, but using: %s", initSys)
			}

			ok, err = sshSys.CanSudoWithoutPassword(ctx)
			if err != nil {
				return err
			}
			if !ok {
				errMsg := `user %q missing sudo access or requires password on host %q

Fix one of these:

  1. Allow passwordless sudo:
     > sudo visudo -f /etc/sudoers.d/cadock

	 %s ALL=(root) NOPASSWD: /usr/bin/docker, /usr/bin/systemctl, /usr/bin/apt-get, /usr/bin/install, /usr/bin/mkdir, /usr/bin/chown, /usr/bin/chmod, /usr/bin/curl, /usr/bin/tee

  2. Connect as another SSH user`
				return fmt.Errorf(errMsg, whoami, host, whoami)
			}

			err = sshDocker.EnsureInstalled(ctx)
			if err != nil {
				return err
			}
			err = sshCaddy.EnsureInstalled(ctx)
			if err != nil {
				return err
			}

			// TODO:
		}
	}

	w.reporter.Section("Deploy services")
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

			image := config.ResolveImage(service.Image)
			err = remoteDocker.Pull(ctx, image)
			if err != nil {
				return err
			}
			networkName := fmt.Sprintf("cadock-%s", serviceName)
			err = remoteDocker.EnsureNetwork(ctx, networkName)
			if err != nil {
				return err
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
			})
			if err != nil {
				return err
			}
			err = remoteDocker.Start(ctx, serviceName)
			if err != nil {
				return err
			}
			containerPorts, err := remoteDocker.ContainerHostPorts(ctx, serviceName)
			if err != nil {
				return err
			}
			if len(containerPorts) < 1 {
				// NOTE: should perhaps stop and remove container
				return fmt.Errorf("failed to get container port")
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
			err = remoteCaddy.Status(ctx)
			//err := deployServicePlaceholder(ctx, file, name, service, image, hostLimit, groupLimit, skipHealthcheck)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
