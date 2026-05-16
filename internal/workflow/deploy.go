package workflow

import (
	"context"
	"crypto"
	"fmt"
	"hash"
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
	localSys := system.New(localExec)
	localGit := git.New(localExec)
	localDocker := docker.New(localExec)

	w.reporter.Section("Pre deployment")

	step = w.reporter.Step("Check client system")
	err := localSys.Require(ctx, []string{"git", "ssh", "docker"})
	if err != nil {
		return err
	}
	step.Info("system looks good")

	step = w.reporter.Step("Check GIT state")
	isDirty, err := localGit.IsDirty(ctx)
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

	step = w.reporter.Step("Login to registry")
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
		tag, err := localGit.ShortSHA(ctx)
		if err != nil {
			return err
		}
		if isDirty {
			tag += fmt.Sprintf("-dirty-%d", time.Now().Unix())
		}
		if !strings.Contains(service.Image, configFile.Registry.Server) {
			step.Warn("image %q uses different registry than in config %q", service.Image, configFile.Registry.Server)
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

	var badServers []string
	for name, server := range configFile.Servers {
		step = w.reporter.Step("Verify server %q", name)

		// TODO: veirfy server setup/bootstrap
		// supported distro and systemd
		// verify user config
		// docker and caddy installed and available
		// bootstrap if needed ?

		sshExec := run.NewSSH(server.Host, server.User, server.Port, step.Output)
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
			return fmt.Errorf(errMsg, whoami, server, whoami)
		}

		err = sshDocker.EnsureInstalled(ctx)
		if err != nil {
			return err
		}
		err = sshCaddy.EnsureInstalled(ctx)
		if err != nil {
			return err
		}
	}
	if len(badServers) != 0 {
		return fmt.Errorf("bad configured servers: %v", strings.Join(badServers, ", "))
	}

	for name, accesory := range configFile.Accessories {
		for _, serverGroup := range accesory.Servers {
			// TODO: only deploy/setup if not already running
			// check running containers
			// login to registry
			// pull image
			// build and start container

			step = w.reporter.Step("Verifying accesory %q on server %q", name, serverGroup)
			server := configFile.Servers[serverGroup]

			sshExec := run.NewSSH(server.Host, server.User, server.Port, step.Output)
			sshDocker := docker.New(sshExec)

			step = w.reporter.Step("Login to registry")
			password, err := secret.Get(configPath, configFile.Registry.Password)
			if err != nil {
				return err
			}
			err = sshDocker.Login(ctx, configFile.Registry.Server, configFile.Registry.Username, password)
			if err != nil {
				return err
			}
			step.Info("login successfull")

			accesoryHash, err := config.HashData(accesory)
			if err != nil {
				return err
			}

			step = w.reporter.Step("Deploy accesory %q on server %q", name, serverGroup)

			image := config.ResolveImage(accesory.Image)
			err = sshDocker.Pull(ctx, image)
			if err != nil {
				return err
			}

			networkName := fmt.Sprintf("cadock-%s", name)
			err = sshDocker.EnsureNetwork(ctx, networkName)
			if err != nil {
				return err
			}

			// TODO: temp secret file with keys specified in service secrets...
			// ... := config.ResolveSecrets(ctx, file, secrets)
			err = sshDocker.Create(ctx, docker.ContainerSpec{
				Name:       name,
				Image:      image,
				Network:    networkName,
				Entrypoint: accesory.Entrypoint,
				Command:    accesory.Command,
				Env:        accesory.Env,
				EnvFiles:   []string{accesory.EnvFile, "todo_secrets.env"}, // FIX: inject through mem if possible, avoid disk?
				Volumes:    accesory.Volumes,
				Labels: map[string]string{
					"cadock.managed":     "true",
					"cadock.name":        configFile.Name,
					"cadock.accesory":    name,
					"cadock.kind":        "accessory",
					"cadock.config-hash": accesoryHash,
					"cadock.created-at":  fmt.Sprintf("%d", time.Now().Unix()),
				},
			})
			if err != nil {
				return err
			}

			err = sshDocker.Start(ctx, serviceName)
			if err != nil {
				return err
			}
		}
	}

	for name, service := range configFile.Services {
		for _, serverGroup := range service.Servers {
			step = w.reporter.Step("Deploy service %q on server %q", name, serverGroup)
			server := configFile.Servers[serverGroup]

			sshExec := run.NewSSH(server.Host, server.User, server.Port, step.Output)
			sshSys := system.New(sshExec)
			sshCaddy := caddy.New(sshExec)
			sshDocker := docker.New(sshExec)

			password, err := secret.Get(configPath, configFile.Registry.Password)
			if err != nil {
				return err
			}
			err = sshDocker.Login(ctx, configFile.Registry.Server, configFile.Registry.Username, password)
			if err != nil {
				return err
			}
			step.Info("login successfull")

			image := config.ResolveImage(service.Image)
			err = sshDocker.Pull(ctx, image)
			if err != nil {
				return err
			}

			networkName := fmt.Sprintf("cadock-%s", name)
			err = sshDocker.EnsureNetwork(ctx, networkName)
			if err != nil {
				return err
			}

			port := 0
			if service.Caddy != nil {
				port = service.Caddy.UpstreamPort
			}
			// TODO: temp secret file with keys specified in service secrets...
			// ... := config.ResolveSecrets(ctx, file, secrets)
			err = sshDocker.Create(ctx, docker.ContainerSpec{
				Name:       name,
				Image:      image,
				Network:    networkName,
				Port:       port,
				Entrypoint: service.Entrypoint,
				Command:    service.Command,
				Env:        service.Env,
				EnvFiles:   []string{service.EnvFile, "todo_secrets.env"}, // FIX: inject through mem if possible, avoid disk?
				Volumes:    service.Volumes,
				Labels: map[string]string{
					"cadock.managed": "true",
					//	"cadock.project":        "project",
					//	"cadock.service":        "service",
					// "cadock.kind":           "service|accessory",
					"cadock.release": "",
					//	"cadock.config-hash":    "hash",
					"cadock.created-at": fmt.Sprintf("%d", time.Now().Unix()),
					//	"cadock.container-port": "8080",
					//	"cadock.published-port": "49153",
				},
			})
			if err != nil {
				return err
			}

			err = sshDocker.Start(ctx, serviceName)
			if err != nil {
				return err
			}

			containerPorts, err := sshDocker.ContainerHostPorts(ctx, serviceName)
			if err != nil {
				return err
			}
			if len(containerPorts) < 1 {
				// NOTE: should perhaps stop and remove container
				return fmt.Errorf("failed to get container port")
			}

			// wait for health
			endpoint := fmt.Sprintf("http://%s:%s", name, containerPorts[0])
			_, err = sshDocker.WaitOnHealthy(ctx, endpoint)
			if err != nil {
				return err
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

			err = sshCaddy.Status(ctx)
			//err := deployServicePlaceholder(ctx, file, name, service, image, hostLimit, groupLimit, skipHealthcheck)
			if err != nil {
				return err
			}
		}
	}

	return nil

	// DEL: ?
	w.reporter.Section("Deploy services")
	for serviceName, service := range configFile.Services {
		for _, server := range service.Servers {
			step = w.reporter.Step("[%s] Deploying %s", server, serviceName)

			sshExec := run.NewSSH(server, "", 22, step.Output)
			sshDocker := docker.New(sshExec)
			sshCaddy := caddy.New(sshExec)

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
			err = sshDocker.Pull(ctx, image)
			if err != nil {
				return err
			}
			networkName := fmt.Sprintf("cadock-%s", serviceName)
			err = sshDocker.EnsureNetwork(ctx, networkName)
			if err != nil {
				return err
			}
			// NOTE: secrets are currently being left out - add to ENV ?
			err = sshDocker.Create(ctx, docker.ContainerSpec{
				Name:       serviceName,
				Image:      image,
				Network:    networkName,
				Port:       service.Caddy.UpstreamPort,
				Entrypoint: service.Entrypoint,
				Command:    service.Command,
				Env:        service.Env, // FIX: combine env and envfile from config file
				// EnvFile: secretTmpFilePath,
				Volumes: service.Volumes,
				//Labels: map[string]string{ // FIX:
				//	"cadock.managed":        "true",
				//	"cadock.project":        "project",
				//	"cadock.service":        "service",
				//	"cadock.kind":           "service|accessory",
				//	"cadock.release":        "<git-sha-or-tag>",
				//	"cadock.config-hash":    "hash",
				//	"cadock.created-at":     "unix-or-rfc3339",
				//	"cadock.container-port": "8080",
				//	"cadock.published-port": "49153",
				//},
			})
			if err != nil {
				return err
			}
			err = sshDocker.Start(ctx, serviceName)
			if err != nil {
				return err
			}
			containerPorts, err := sshDocker.ContainerHostPorts(ctx, serviceName)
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
			err = sshCaddy.Status(ctx)
			//err := deployServicePlaceholder(ctx, file, name, service, image, hostLimit, groupLimit, skipHealthcheck)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
