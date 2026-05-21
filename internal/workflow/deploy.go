package workflow

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/leandergangso/cadock/internal/caddy"
	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/docker"
	"github.com/leandergangso/cadock/internal/run"
	"github.com/leandergangso/cadock/internal/secret"
	"github.com/leandergangso/cadock/internal/ui"
)

func RunDeploy(ctx context.Context, file config.File, configPath string, serviceName string, allowDirty bool) error {
	reporter := ui.NewReporter()
	defer reporter.Close()

	err := runDeploy(ctx, reporter, file, configPath, serviceName, allowDirty)
	if err != nil {
		return reporter.Failed(err)
	}
	return nil
}

func runDeploy(ctx context.Context, reporter *ui.Reporter, file config.File, configPath string, serviceName string, allowDirty bool) error {
	if serviceName != "" {
		if _, err := file.Service(serviceName); err != nil {
			return err
		}
	}

	localRunner := run.NewLocal(reporter.Output())

	reporter.Step("Check client system")
	var missing []string
	for _, command := range []string{"git", "ssh", "docker"} {
		script := fmt.Sprintf("command -v %s >/dev/null", run.ShellQuote(command))
		if _, err := localRunner.Run(ctx, "check client system", script); err != nil {
			missing = append(missing, command)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required commands: %s", strings.Join(missing, ", "))
	}
	reporter.Step("Check local docker daemon")
	if _, err := localRunner.RunSilent(ctx, "check local docker daemon", "docker info"); err != nil {
		return err
	}

	localDocker := docker.New(localRunner)

	step := reporter.Step("Check GIT state")
	result, err := localRunner.Run(ctx, "git is dirty", "git status --porcelain")
	if err != nil {
		return err
	}
	isDirty := strings.TrimSpace(result.Stdout) != ""
	if isDirty && !allowDirty {
		return fmt.Errorf("git worktree is dirty, stash or commit changes")
	}
	if isDirty {
		step.Warn("git worktree is dirty")
	}

	result, err = localRunner.Run(ctx, "git short SHA", "git rev-parse --short HEAD")
	if err != nil {
		return err
	}
	tag := strings.TrimSpace(result.Stdout)
	if isDirty {
		tag += fmt.Sprintf("-dirty-%d", time.Now().Unix())
	}

	reporter.Step("Login to registry")
	password, err := secret.Get(configPath, file.Registry.Password)
	if err != nil {
		return err
	}
	if err := localDocker.Login(ctx, file.Registry.Server, file.Registry.Username, password); err != nil {
		return err
	}

	builtImages := map[string]string{}
	for _, name := range file.ServiceNames() {
		service, err := file.Service(name)
		if err != nil {
			return err
		}
		if serviceName != "" && serviceName != name {
			continue
		}

		image := config.ResolveImage(service.Image)
		fullImage := docker.FullImage(file.Registry.Server, image, tag)
		builtImages[name] = fullImage

		reporter.Step("Build & push image for %q", name)

		build := docker.BuildSpec{
			Image:      fullImage,
			ContextDir: service.Build.Context,
			Dockerfile: service.Build.Dockerfile,
		}
		if err := localDocker.Build(ctx, build); err != nil {
			return err
		}
		if err := localDocker.Push(ctx, file.Registry.Server, image, tag, !isDirty); err != nil {
			return err
		}
	}

	return runRelease(ctx, reporter, file, configPath, serviceName, builtImages)
}

func runRelease(ctx context.Context, reporter *ui.Reporter, file config.File, configPath string, serviceName string, builtImages map[string]string) error {
	serverNames := file.ServerNames()
	if serviceName != "" {
		service, err := file.Service(serviceName)
		if err != nil {
			return err
		}
		serverNames = slices.Clone(service.Servers)
		slices.Sort(serverNames)
	}

	for _, name := range serverNames {
		server, err := file.Server(name)
		if err != nil {
			return err
		}
		reporter.Step("Verify server %q", name)
		sshExec := run.NewSSH(server.Host, server.User, server.Port, reporter.Output())
		sshDocker := docker.New(sshExec)
		sshCaddy := caddy.New(sshExec)
		if err := sshDocker.EnsureInstalled(ctx); err != nil {
			return fmt.Errorf("server %q docker is not deploy-ready: %w", name, err)
		}

		serverHasCaddy := false
		httpsRedirect := true
		onDemandAsk := ""
		serviceNames := file.ServiceNames()
		if serviceName != "" {
			serviceNames = []string{serviceName}
		}
		for _, serviceName := range serviceNames {
			service, err := file.Service(serviceName)
			if err != nil {
				return err
			}
			if !service.HasCaddy() || !slices.Contains(service.Servers, name) {
				continue
			}
			serverHasCaddy = true
			httpsRedirect = *service.Caddy.HTTPSRedirect
			if service.Caddy.OnDemandTLS != nil {
				onDemandAsk = strings.TrimSpace(service.Caddy.OnDemandTLS.Ask)
			}
		}
		if serverHasCaddy {
			if err := sshCaddy.EnsureInstalled(ctx); err != nil {
				return fmt.Errorf("server %q caddy admin api is not deploy-ready: %w", name, err)
			}
			hasRoutes, err := sshCaddy.HasRoutes(ctx)
			if err != nil {
				return err
			}
			if !hasRoutes {
				if err := sshCaddy.ConfigureHTTPSRedirect(ctx, httpsRedirect); err != nil {
					return fmt.Errorf("server %q caddy https redirect is not deploy-ready: %w", name, err)
				}
				if err := sshCaddy.ConfigureOnDemandTLS(ctx, onDemandAsk); err != nil {
					return fmt.Errorf("server %q caddy tls automation is not deploy-ready: %w", name, err)
				}
			}
		}
	}

	if serviceName == "" {
		for _, name := range file.AccessoryNames() {
			accessory, err := file.Accessory(name)
			if err != nil {
				return err
			}
			for _, serverName := range accessory.Servers {
				server, err := file.Server(serverName)
				if err != nil {
					return fmt.Errorf("accessories.%s.servers: %w", name, err)
				}
				if err := deployAccessory(ctx, reporter, configPath, file, name, accessory, serverName, server); err != nil {
					return err
				}
			}
		}
	}

	for _, name := range file.ServiceNames() {
		service, err := file.Service(name)
		if err != nil {
			return err
		}
		if serviceName != "" && serviceName != name {
			continue
		}
		for _, serverName := range service.Servers {
			server, err := file.Server(serverName)
			if err != nil {
				return fmt.Errorf("services.%s.servers: %w", name, err)
			}
			if err := deployService(ctx, reporter, configPath, file, name, service, serverName, server, builtImages[name]); err != nil {
				return err
			}
		}
	}

	return nil
}

func deployAccessory(ctx context.Context, reporter *ui.Reporter, configPath string, file config.File, name string, accessory *config.Accessory, serverName string, server *config.Server) error {
	step := reporter.Step("Deploy accessory %q on %q", name, serverName)

	sshRunner := run.NewSSH(server.Host, server.User, server.Port, reporter.Output())
	sshDocker := docker.New(sshRunner)

	env, err := accessory.RuntimeEnv(configPath)
	if err != nil {
		return err
	}
	volumes := accessory.ResolvedVolumes(file.Name, name)
	fingerprint, err := accessory.Fingerprint(configPath, file.Name, name)
	if err != nil {
		return err
	}

	containerName := docker.AccessoryContainerName(file.Name, name, serverName) + "-" + fingerprint[:12]
	containers, err := sshDocker.ContainersByPrefix(ctx, docker.AccessoryContainerName(file.Name, name, serverName)+"-")
	if err != nil {
		return err
	}

	desiredExists := false
	oldContainers := []docker.ContainerInfo{}
	for _, container := range containers {
		if container.Name == containerName {
			if container.State == "running" {
				for _, old := range containers {
					if old.Name == containerName {
						continue
					}
					cleanupDeployment(ctx, step, sshDocker, old.Name, old.Image)
				}
				return nil
			}
			desiredExists = true
			continue
		}
		oldContainers = append(oldContainers, container)
	}

	created := false
	if !desiredExists {
		reporter.Step("Prepare accessory %q on %q", name, serverName)
		if err := sshDocker.Pull(ctx, accessory.Image); err != nil {
			return err
		}

		networkName := fmt.Sprintf("cadock-%s", file.Name)
		if err := sshDocker.EnsureNetwork(ctx, networkName); err != nil {
			return err
		}

		if err := sshDocker.Create(ctx, docker.ContainerSpec{
			Name:       containerName,
			Image:      accessory.Image,
			Network:    networkName,
			Ports:      accessory.Ports,
			Entrypoint: accessory.Entrypoint,
			Command:    accessory.Command,
			Env:        env,
			Volumes:    volumes,
		}); err != nil {
			return err
		}
		created = true
	}

	stoppedOld := []docker.ContainerInfo{}
	if len(oldContainers) > 0 {
		step = reporter.Step("Stop old accessory %q on %q", name, serverName)
		for _, old := range oldContainers {
			if old.State != "running" {
				continue
			}
			if err := sshDocker.Stop(ctx, old.Name); err != nil {
				if created {
					cleanupDeployment(ctx, step, sshDocker, containerName, "")
				}
				for _, stopped := range stoppedOld {
					if err := sshDocker.Start(ctx, stopped.Name); err != nil {
						step.Warn("could not restart previous accessory %q: %v", stopped.Name, err)
					}
				}
				return err
			}
			stoppedOld = append(stoppedOld, old)
		}
	}

	step = reporter.Step("Start accessory %q on %q", name, serverName)
	if err := sshDocker.Start(ctx, containerName); err != nil {
		if created {
			cleanupDeployment(ctx, step, sshDocker, containerName, "")
		}
		for _, old := range stoppedOld {
			if err := sshDocker.Start(ctx, old.Name); err != nil {
				step.Warn("could not restart previous accessory %q: %v", old.Name, err)
			}
		}
		return err
	}

	for _, container := range oldContainers {
		cleanupDeployment(ctx, step, sshDocker, container.Name, container.Image)
	}

	return nil
}

func deployService(ctx context.Context, reporter *ui.Reporter, configPath string, file config.File, name string, service *config.Service, serverName string, server *config.Server, image string) error {
	step := reporter.Step("Deploy service %q on %q", name, serverName)

	sshRunner := run.NewSSH(server.Host, server.User, server.Port, reporter.Output())
	sshDocker := docker.New(sshRunner)
	sshCaddy := caddy.New(sshRunner)

	password, err := secret.Get(configPath, file.Registry.Password)
	if err != nil {
		return err
	}
	if err := sshDocker.Login(ctx, file.Registry.Server, file.Registry.Username, password); err != nil {
		return err
	}

	env, err := service.RuntimeEnv(configPath)
	if err != nil {
		return err
	}
	volumes := service.ResolvedVolumes(file.Name, name)
	fingerprint, err := service.Fingerprint(configPath, file.Name, name, image)
	if err != nil {
		return err
	}

	containers, err := sshDocker.ContainersByPrefix(ctx, docker.ServiceContainerPrefix(file.Name, name, serverName))
	if err != nil {
		return err
	}

	existing := map[string]docker.ContainerInfo{}
	for _, container := range containers {
		existing[container.Name] = container
	}

	desired := map[string]struct{}{}
	upstreams := []string{}
	created := []string{}
	replicas := service.ReplicaCount()
	pulled := false
	networkName := fmt.Sprintf("cadock-%s", file.Name)
	port := 0
	if service.Caddy != nil {
		port = service.Caddy.UpstreamPort
	}

	for replica := 1; replica <= replicas; replica++ {
		containerName := docker.ServiceContainerName(file.Name, name, serverName, fingerprint[:12], replica)
		desired[containerName] = struct{}{}

		if container, ok := existing[containerName]; ok {
			recreate := false
			started := container.State != "running"
			if started {
				step = reporter.Step("Start service %q on %q", name, serverName)
				if err := sshDocker.Start(ctx, container.Name); err != nil {
					return err
				}
			}
			if service.HasCaddy() {
				hostPort, published, err := sshDocker.ContainerHostPort(ctx, container.Name, port)
				if err != nil {
					return err
				}
				if !published {
					step.Warn("service %q on %q is missing published port %d; recreating", name, serverName, port)
					if err := sshDocker.Remove(ctx, container.Name); err != nil {
						return err
					}
					delete(existing, containerName)
					recreate = true
				} else {
					if service.HasHealthcheck() {
						step = reporter.Step("Wait for service %q on %q", name, serverName)
						healthHost := container.IP
						healthPort := service.Caddy.UpstreamPort
						if healthHost == "" {
							healthHost = "127.0.0.1"
							healthPort, err = strconv.Atoi(hostPort)
							if err != nil {
								return err
							}
						}
						endpoint := service.HealthcheckEndpoint(healthHost, healthPort)
						interval, timeout, err := service.HealthcheckTiming()
						if err != nil {
							return err
						}
						if _, err := sshDocker.WaitOnHTTP(ctx, endpoint, interval, timeout, 60); err != nil {
							return err
						}
					}
					upstreams = append(upstreams, "127.0.0.1:"+hostPort)
					continue
				}
			}
			if !recreate {
				continue
			}
		}

		step = reporter.Step("Prepare service %q on %q", name, serverName)
		if !pulled {
			if err := sshDocker.Pull(ctx, image); err != nil {
				return err
			}
			if err := sshDocker.EnsureNetwork(ctx, networkName); err != nil {
				return err
			}
			pulled = true
		}

		if err := sshDocker.Create(ctx, docker.ContainerSpec{
			Name:       containerName,
			Image:      image,
			Network:    networkName,
			Port:       port,
			Entrypoint: service.Entrypoint,
			Command:    service.Command,
			Env:        env,
			Volumes:    volumes,
		}); err != nil {
			for _, name := range created {
				cleanupDeployment(ctx, step, sshDocker, name, "")
			}
			return err
		}
		created = append(created, containerName)

		if err := sshDocker.Start(ctx, containerName); err != nil {
			cleanupDeployment(ctx, step, sshDocker, containerName, "")
			return err
		}

		if !service.HasCaddy() {
			continue
		}

		step = reporter.Step("Wait for service %q on %q", name, serverName)
		hostPort, published, err := sshDocker.ContainerHostPort(ctx, containerName, port)
		if err != nil {
			cleanupDeployment(ctx, step, sshDocker, containerName, "")
			return err
		}
		if !published {
			cleanupDeployment(ctx, step, sshDocker, containerName, "")
			return fmt.Errorf("service %q on %q did not publish port %d", name, serverName, port)
		}

		if service.HasHealthcheck() {
			containerInfo, err := sshDocker.ContainerByName(ctx, containerName)
			if err != nil {
				cleanupDeployment(ctx, step, sshDocker, containerName, "")
				return err
			}
			healthHost := containerInfo.IP
			healthPort := service.Caddy.UpstreamPort
			if healthHost == "" {
				healthHost = "127.0.0.1"
				healthPort, err = strconv.Atoi(hostPort)
				if err != nil {
					cleanupDeployment(ctx, step, sshDocker, containerName, "")
					return err
				}
			}
			endpoint := service.HealthcheckEndpoint(healthHost, healthPort)
			interval, timeout, err := service.HealthcheckTiming()
			if err != nil {
				cleanupDeployment(ctx, step, sshDocker, containerName, "")
				return err
			}
			if _, err := sshDocker.WaitOnHTTP(ctx, endpoint, interval, timeout, 60); err != nil {
				cleanupDeployment(ctx, step, sshDocker, containerName, "")
				return err
			}
		}

		upstreams = append(upstreams, "127.0.0.1:"+hostPort)
	}

	if service.HasCaddy() {
		step = reporter.Step("Switch traffic for %q on %q", name, serverName)
		if err := ensureServiceRoute(ctx, sshCaddy, file, name, service, upstreams); err != nil {
			for _, name := range created {
				cleanupDeployment(ctx, step, sshDocker, name, "")
			}
			return err
		}
	}

	for _, container := range containers {
		if _, ok := desired[container.Name]; ok {
			continue
		}
		cleanupDeployment(ctx, step, sshDocker, container.Name, container.Image)
	}

	return nil
}

func ensureServiceRoute(ctx context.Context, sshCaddy caddy.Caddy, file config.File, name string, service *config.Service, upstreams []string) error {
	routeID := caddy.RouteID(file.Name, name)
	if err := sshCaddy.EnsureRoute(ctx, caddy.RouteSpec{
		RouteID:   routeID,
		Domains:   service.Caddy.Domains,
		Upstreams: upstreams,
	}); err != nil {
		return err
	}
	return nil
}

func cleanupDeployment(ctx context.Context, step *ui.Step, sshDocker docker.Docker, containerName string, imageName string) {
	cleanupCtx := ctx
	if cleanupCtx == nil || cleanupCtx.Err() != nil {
		cleanupCtx = context.Background()
	}
	if containerName != "" {
		container, err := sshDocker.ContainerByName(cleanupCtx, containerName)
		if err == nil && container.State == "running" {
			if err := sshDocker.Stop(cleanupCtx, containerName); err != nil {
				step.Warn("could not stop container %q gracefully: %v", containerName, err)
			}
		}
	}
	if err := sshDocker.Remove(cleanupCtx, containerName); err != nil {
		step.Warn("could not remove container %q: %v", containerName, err)
	}
	if imageName == "" {
		return
	}
	if err := sshDocker.RemoveImage(cleanupCtx, imageName); err != nil {
		step.Warn("could not remove image %q: %v", imageName, err)
	}
}
