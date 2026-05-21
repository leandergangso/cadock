package workflow

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/leandergangso/cadock/internal/caddy"
	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/docker"
	"github.com/leandergangso/cadock/internal/run"
	"github.com/leandergangso/cadock/internal/secret"
	"github.com/leandergangso/cadock/internal/ui"
)

func RunDeploy(ctx context.Context, file config.File, configPath string, serviceName string, tag string, allowDirty bool) error {
	reporter := ui.NewReporter()
	defer reporter.Close()

	err := runDeploy(ctx, reporter, file, configPath, serviceName, tag, allowDirty)
	if err != nil {
		return reporter.Failed(err)
	}
	return nil
}

func runDeploy(ctx context.Context, reporter *ui.Reporter, file config.File, configPath string, serviceName string, tag string, allowDirty bool) error {
	if serviceName != "" {
		if file.Services[serviceName] == nil {
			return fmt.Errorf("service %q not found", serviceName)
		}
	}

	localRunner := run.NewLocal(reporter.Output())
	silentLocalRunner := run.NewLocal(nil)
	localDocker := docker.New(localRunner)
	secretPaths, err := config.ResolveSecretPaths(configPath)
	if err != nil {
		return err
	}

	useExistingTag := strings.TrimSpace(tag) != ""
	imageTag := strings.TrimSpace(tag)
	if imageTag == "" {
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
		if _, err := silentLocalRunner.Run(ctx, "check local docker daemon", "docker info"); err != nil {
			return err
		}

		step := reporter.Step("Check GIT state")
		result, err := silentLocalRunner.Run(ctx, "git is dirty", "git status --porcelain")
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

		result, err = silentLocalRunner.Run(ctx, "git short SHA", "git rev-parse --short HEAD")
		if err != nil {
			return err
		}
		imageTag = strings.TrimSpace(result.Stdout)
		if isDirty {
			imageTag += fmt.Sprintf("-dirty-%d", time.Now().Unix())
		}

		reporter.Step("Login to registry")
		password, err := secret.Get(secretPaths.SecretsFile, file.Registry.Password)
		if err != nil {
			return err
		}
		if err := localDocker.Login(ctx, file.Registry.Server, file.Registry.Username, password); err != nil {
			return err
		}
	}

	selectedServices := []string{}
	if serviceName != "" {
		selectedServices = []string{serviceName}
	} else {
		selectedServices = slices.Sorted(maps.Keys(file.Services))
	}
	for _, name := range selectedServices {
		service := file.Services[name]
		if service == nil {
			return fmt.Errorf("service %q not found", name)
		}

		image := docker.ResolveImage(service.Image)
		fullImageRef := strings.TrimRight(file.Registry.Server, "/") + "/" + strings.TrimLeft(image, "/")
		if imageTag != "" {
			fullImageRef += ":" + imageTag
		}
		if useExistingTag {
			continue
		}

		reporter.Step("Build & push image for %q", name)

		build := docker.BuildSpec{
			Image:      fullImageRef,
			ContextDir: service.Build.Context,
			Dockerfile: service.Build.Dockerfile,
		}
		if err := localDocker.Build(ctx, build); err != nil {
			return err
		}
		if err := localDocker.Push(ctx, file.Registry.Server, image, imageTag, true); err != nil {
			return err
		}
	}

	return runRelease(ctx, reporter, file, configPath, serviceName, imageTag)
}

func runRelease(ctx context.Context, reporter *ui.Reporter, file config.File, configPath string, serviceName string, imageTag string) error {
	selectedServices := []string{}
	if serviceName != "" {
		selectedServices = []string{serviceName}
	} else {
		selectedServices = slices.Sorted(maps.Keys(file.Services))
	}
	var selectedServers []string
	if serviceName == "" {
		selectedServers = slices.Sorted(maps.Keys(file.Servers))
	} else {
		service := file.Services[serviceName]
		if service == nil {
			return fmt.Errorf("service %q not found", serviceName)
		}
		selectedServers = slices.Clone(service.Servers)
		slices.Sort(selectedServers)
	}

	for _, name := range selectedServers {
		server := file.Servers[name]
		if server == nil {
			return fmt.Errorf("server %q not found", name)
		}
		reporter.Step("Verify server %q", name)
		sshExec := run.NewSSH(server.Host, server.User, server.Port, nil)
		sshDocker := docker.New(sshExec)
		sshCaddy := caddy.New(sshExec)
		if err := sshDocker.EnsureInstalled(ctx); err != nil {
			return fmt.Errorf("server %q docker is not deploy-ready: %w", name, err)
		}

		serverHasCaddy := false
		onDemandAsk := ""
		for _, serviceName := range selectedServices {
			service := file.Services[serviceName]
			if service == nil {
				return fmt.Errorf("service %q not found", serviceName)
			}
			if service.Caddy == nil || !slices.Contains(service.Servers, name) {
				continue
			}
			serverHasCaddy = true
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
				if err := sshCaddy.ConfigureOnDemandTLS(ctx, onDemandAsk); err != nil {
					return fmt.Errorf("server %q caddy tls automation is not deploy-ready: %w", name, err)
				}
			}
		}
	}

	if serviceName == "" {
		for _, name := range slices.Sorted(maps.Keys(file.Accessories)) {
			accessory := file.Accessories[name]
			if accessory == nil {
				return fmt.Errorf("accessory %q not found", name)
			}
			for _, serverName := range accessory.Servers {
				if err := deployAccessory(ctx, reporter, configPath, file, name, serverName); err != nil {
					return err
				}
			}
		}
	}

	for _, name := range selectedServices {
		service := file.Services[name]
		if service == nil {
			return fmt.Errorf("service %q not found", name)
		}
		for _, serverName := range service.Servers {
			if err := deployService(ctx, reporter, configPath, file, name, serverName, imageTag); err != nil {
				return err
			}
		}
	}

	return nil
}

func deployAccessory(ctx context.Context, reporter *ui.Reporter, configPath string, file config.File, name string, serverName string) error {
	step := reporter.Step("Deploy accessory %q on %q", name, serverName)

	accessory := file.Accessories[name]
	if accessory == nil {
		return fmt.Errorf("accessory %q not found", name)
	}
	server := file.Servers[serverName]
	if server == nil {
		return fmt.Errorf("server %q not found", serverName)
	}

	sshRunner := run.NewSSH(server.Host, server.User, server.Port, nil)
	sshDocker := docker.New(sshRunner)

	env := map[string]string{}
	if accessory.EnvFile != "" {
		envFile := accessory.EnvFile
		if !filepath.IsAbs(envFile) {
			envFile = filepath.Join(filepath.Dir(configPath), envFile)
		}
		if _, err := os.Stat(envFile); err != nil {
			return err
		}
		values, err := godotenv.Read(envFile)
		if err != nil {
			return err
		}
		maps.Copy(env, values)
	}
	maps.Copy(env, accessory.Env)
	secretPaths, err := config.ResolveSecretPaths(configPath)
	if err != nil {
		return err
	}
	for _, key := range accessory.Secrets {
		value, err := secret.Get(secretPaths.SecretsFile, key)
		if err != nil {
			return err
		}
		env[key] = value
	}
	volumes := make([]*config.Volume, 0, len(accessory.Volumes))
	for _, volume := range accessory.Volumes {
		if volume == nil {
			volumes = append(volumes, nil)
			continue
		}
		resolved := *volume
		if resolved.Name == "" {
			resolved.Name = config.VolumeName(file.Name, "accessory", name, resolved.Target)
		}
		volumes = append(volumes, &resolved)
	}
	fingerprint, err := config.HashData(struct {
		Image      string            `json:"image"`
		Entrypoint []string          `json:"entrypoint,omitempty"`
		Command    []string          `json:"command,omitempty"`
		Ports      []string          `json:"ports,omitempty"`
		Env        map[string]string `json:"env,omitempty"`
		Volumes    []*config.Volume  `json:"volumes,omitempty"`
	}{
		Image:      accessory.Image,
		Entrypoint: accessory.Entrypoint,
		Command:    accessory.Command,
		Ports:      accessory.Ports,
		Env:        env,
		Volumes:    volumes,
	})
	if err != nil {
		return err
	}

	containerName := fmt.Sprintf("cadock-%s-%s-%s-%s", file.Name, name, serverName, fingerprint[:12])
	containers, err := sshDocker.AccessoryContainers(ctx, file.Name, name, serverName)
	if err != nil {
		return err
	}

	desiredExists := false
	oldContainers := []containerState{}
	for _, existingName := range containers {
		_, running, err := sshDocker.ContainerByName(ctx, existingName)
		if err != nil {
			return err
		}
		container := containerState{name: existingName, running: running}
		if existingName == containerName {
			if container.running {
				for _, old := range containers {
					if old == containerName {
						continue
					}
					cleanupDeployment(ctx, step, sshDocker, old)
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

	stoppedOld := []containerState{}
	if len(oldContainers) > 0 {
		step = reporter.Step("Stop old accessory %q on %q", name, serverName)
		for _, old := range oldContainers {
			if !old.running {
				continue
			}
			if err := sshDocker.Stop(ctx, old.name); err != nil {
				if created {
					cleanupDeployment(ctx, step, sshDocker, containerName)
				}
				for _, stopped := range stoppedOld {
					if err := sshDocker.Start(ctx, stopped.name); err != nil {
						step.Warn("could not restart previous accessory %q: %v", stopped.name, err)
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
			cleanupDeployment(ctx, step, sshDocker, containerName)
		}
		for _, old := range stoppedOld {
			if err := sshDocker.Start(ctx, old.name); err != nil {
				step.Warn("could not restart previous accessory %q: %v", old.name, err)
			}
		}
		return err
	}

	for _, container := range oldContainers {
		cleanupDeployment(ctx, step, sshDocker, container.name)
	}

	return nil
}

func deployService(ctx context.Context, reporter *ui.Reporter, configPath string, file config.File, name string, serverName string, imageTag string) error {
	step := reporter.Step("Deploy service %q on %q", name, serverName)

	service := file.Services[name]
	if service == nil {
		return fmt.Errorf("service %q not found", name)
	}
	server := file.Servers[serverName]
	if server == nil {
		return fmt.Errorf("server %q not found", serverName)
	}

	sshRunner := run.NewSSH(server.Host, server.User, server.Port, nil)
	sshDocker := docker.New(sshRunner)
	sshCaddy := caddy.New(sshRunner)

	secretPaths, err := config.ResolveSecretPaths(configPath)
	if err != nil {
		return err
	}
	password, err := secret.Get(secretPaths.SecretsFile, file.Registry.Password)
	if err != nil {
		return err
	}
	if err := sshDocker.Login(ctx, file.Registry.Server, file.Registry.Username, password); err != nil {
		return err
	}

	image := strings.TrimRight(file.Registry.Server, "/") + "/" + strings.TrimLeft(docker.ResolveImage(service.Image), "/")
	if imageTag != "" {
		image += ":" + imageTag
	}
	env := map[string]string{}
	if service.EnvFile != "" {
		envFile := service.EnvFile
		if !filepath.IsAbs(envFile) {
			envFile = filepath.Join(filepath.Dir(configPath), envFile)
		}
		if _, err := os.Stat(envFile); err != nil {
			return err
		}
		values, err := godotenv.Read(envFile)
		if err != nil {
			return err
		}
		maps.Copy(env, values)
	}
	maps.Copy(env, service.Env)
	for _, key := range service.Secrets {
		value, err := secret.Get(secretPaths.SecretsFile, key)
		if err != nil {
			return err
		}
		env[key] = value
	}
	volumes := make([]*config.Volume, 0, len(service.Volumes))
	for _, volume := range service.Volumes {
		if volume == nil {
			volumes = append(volumes, nil)
			continue
		}
		resolved := *volume
		if resolved.Name == "" {
			resolved.Name = config.VolumeName(file.Name, "service", name, resolved.Target)
		}
		volumes = append(volumes, &resolved)
	}
	port := 0
	if service.Caddy != nil {
		port = service.Caddy.UpstreamPort
	}
	fingerprint, err := config.HashData(struct {
		Image      string            `json:"image"`
		Entrypoint []string          `json:"entrypoint,omitempty"`
		Command    []string          `json:"command,omitempty"`
		Port       int               `json:"port,omitempty"`
		Env        map[string]string `json:"env,omitempty"`
		Volumes    []*config.Volume  `json:"volumes,omitempty"`
	}{
		Image:      image,
		Entrypoint: service.Entrypoint,
		Command:    service.Command,
		Port:       port,
		Env:        env,
		Volumes:    volumes,
	})
	if err != nil {
		return err
	}

	containers, err := sshDocker.ServiceContainers(ctx, file.Name, name, serverName)
	if err != nil {
		return err
	}

	existing := map[string]containerState{}
	for _, existingName := range containers {
		_, running, err := sshDocker.ContainerByName(ctx, existingName)
		if err != nil {
			return err
		}
		existing[existingName] = containerState{name: existingName, running: running}
	}

	desired := map[string]struct{}{}
	upstreams := []string{}
	created := []string{}
	replicas := service.Replicas
	pulled := false
	networkName := fmt.Sprintf("cadock-%s", file.Name)

	for replica := 1; replica <= replicas; replica++ {
		containerName := fmt.Sprintf("cadock-%s-%s-%s-%s-%d", file.Name, name, serverName, fingerprint[:12], replica)
		desired[containerName] = struct{}{}

		if container, ok := existing[containerName]; ok {
			recreate := false
			started := !container.running
			if started {
				step = reporter.Step("Start service %q on %q", name, serverName)
				if err := sshDocker.Start(ctx, container.name); err != nil {
					return err
				}
			}
			if service.Caddy != nil {
				hostPort, published, err := sshDocker.ContainerHostPort(ctx, container.name, port)
				if err != nil {
					if started {
						cleanupDeployment(ctx, step, sshDocker, container.name)
					}
					return err
				}
				if !published {
					step.Warn("service %q on %q is missing published port %d; recreating", name, serverName, port)
					if err := sshDocker.Remove(ctx, container.name); err != nil {
						return err
					}
					delete(existing, containerName)
					recreate = true
				} else {
					if service.Caddy != nil && service.Caddy.Healthcheck != nil {
						step = reporter.Step("Wait for service %q on %q", name, serverName)
						healthPort, err := strconv.Atoi(hostPort)
						if err != nil {
							if started {
								cleanupDeployment(ctx, step, sshDocker, container.name)
							}
							return err
						}
						endpoint := fmt.Sprintf("http://127.0.0.1:%d%s", healthPort, service.Caddy.Healthcheck.Path)
						interval, err := time.ParseDuration(service.Caddy.Healthcheck.Interval)
						if err != nil {
							if started {
								cleanupDeployment(ctx, step, sshDocker, container.name)
							}
							return fmt.Errorf("invalid healthcheck interval %q: %w", service.Caddy.Healthcheck.Interval, err)
						}
						timeout, err := time.ParseDuration(service.Caddy.Healthcheck.Timeout)
						if err != nil {
							if started {
								cleanupDeployment(ctx, step, sshDocker, container.name)
							}
							return fmt.Errorf("invalid healthcheck timeout %q: %w", service.Caddy.Healthcheck.Timeout, err)
						}
						if _, err := sshDocker.WaitOnHTTP(ctx, endpoint, interval, timeout, 60); err != nil {
							if started {
								cleanupDeployment(ctx, step, sshDocker, container.name)
							}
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
				cleanupDeployment(ctx, step, sshDocker, name)
			}
			return err
		}
		created = append(created, containerName)

		if err := sshDocker.Start(ctx, containerName); err != nil {
			cleanupDeployment(ctx, step, sshDocker, containerName)
			return err
		}

		if service.Caddy == nil {
			continue
		}

		step = reporter.Step("Wait for service %q on %q", name, serverName)
		hostPort, published, err := sshDocker.ContainerHostPort(ctx, containerName, port)
		if err != nil {
			cleanupDeployment(ctx, step, sshDocker, containerName)
			return err
		}
		if !published {
			cleanupDeployment(ctx, step, sshDocker, containerName)
			return fmt.Errorf("service %q on %q did not publish port %d", name, serverName, port)
		}

		if service.Caddy != nil && service.Caddy.Healthcheck != nil {
			healthPort, err := strconv.Atoi(hostPort)
			if err != nil {
				cleanupDeployment(ctx, step, sshDocker, containerName)
				return err
			}
			endpoint := fmt.Sprintf("http://127.0.0.1:%d%s", healthPort, service.Caddy.Healthcheck.Path)
			interval, err := time.ParseDuration(service.Caddy.Healthcheck.Interval)
			if err != nil {
				cleanupDeployment(ctx, step, sshDocker, containerName)
				return fmt.Errorf("invalid healthcheck interval %q: %w", service.Caddy.Healthcheck.Interval, err)
			}
			timeout, err := time.ParseDuration(service.Caddy.Healthcheck.Timeout)
			if err != nil {
				cleanupDeployment(ctx, step, sshDocker, containerName)
				return fmt.Errorf("invalid healthcheck timeout %q: %w", service.Caddy.Healthcheck.Timeout, err)
			}
			if _, err := sshDocker.WaitOnHTTP(ctx, endpoint, interval, timeout, 60); err != nil {
				cleanupDeployment(ctx, step, sshDocker, containerName)
				return err
			}
		}

		upstreams = append(upstreams, "127.0.0.1:"+hostPort)
	}

	if service.Caddy != nil {
		step = reporter.Step("Switch traffic for %q on %q", name, serverName)
		if err := sshCaddy.EnsureRoute(ctx, caddy.RouteSpec{
			Name:          file.Name + "-" + name,
			Domains:       service.Caddy.Domains,
			Upstreams:     upstreams,
			LoadBalancing: service.Caddy.LoadBalancing,
			Healthcheck:   service.Caddy.Healthcheck,
		}); err != nil {
			for _, name := range created {
				cleanupDeployment(ctx, step, sshDocker, name)
			}
			return err
		}
	}

	for _, container := range containers {
		if _, ok := desired[container]; ok {
			continue
		}
		cleanupDeployment(ctx, step, sshDocker, container)
	}

	return nil
}

type containerState struct {
	name    string
	running bool
}

func cleanupDeployment(ctx context.Context, step *ui.Step, sshDocker docker.Docker, containerName string) {
	cleanupCtx := ctx
	if cleanupCtx == nil || cleanupCtx.Err() != nil {
		cleanupCtx = context.Background()
	}
	imageName := ""
	if containerName != "" {
		image, running, err := sshDocker.ContainerByName(cleanupCtx, containerName)
		if err == nil {
			imageName = image
		}
		if err == nil && running {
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
