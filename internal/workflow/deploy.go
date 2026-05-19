package workflow

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/joho/godotenv"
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

func (w workflow) RunDeploy(ctx context.Context, configFile config.File, configPath string, serviceName string, opts DeployOptions) error {
	var step *ui.Step

	localExec := run.NewLocal(nil)
	localSys := system.New(localExec)
	localGit := git.New(localExec)
	localDocker := docker.New(localExec)

	w.reporter.Section("Pre deployment")

	step = w.reporter.Step("Check client system")
	if err := localSys.Require(ctx, []string{"git", "ssh", "docker"}); err != nil {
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
	if isDirty {
		step.Warn("git worktree is dirty")
	} else {
		step.Info("git worktree is clean")
	}

	step = w.reporter.Step("Use config file: %s", configPath)
	step.Info("config file ready")

	tag, err := localGit.ShortSHA(ctx)
	if err != nil {
		return err
	}
	if isDirty {
		tag += fmt.Sprintf("-dirty-%d", time.Now().Unix())
	}

	step = w.reporter.Step("Login to registry")
	password, err := secret.Get(configPath, configFile.Registry.Password)
	if err != nil {
		return err
	}
	if err := localDocker.Login(ctx, configFile.Registry.Server, configFile.Registry.Username, password); err != nil {
		return err
	}
	step.Info("login successful")

	builtImages := map[string]string{}
	for name, service := range configFile.Services {
		if serviceName != "" && serviceName != name {
			continue
		}
		if service.Image == "" {
			return fmt.Errorf("services.%s.image is required", name)
		}

		image := config.ResolveImage(service.Image)
		fullImage := docker.FullImage(configFile.Registry.Server, image, tag)
		builtImages[name] = fullImage

		step = w.reporter.Step("Build & push image for %q", name)
		if !strings.Contains(service.Image, configFile.Registry.Server) {
			step.Warn("image %q uses registry %q for this deploy", service.Image, configFile.Registry.Server)
		}
		build := docker.BuildSpec{}
		if service.Build != nil {
			build.ContextDir = service.Build.Context
			build.Dockerfile = service.Build.Dockerfile
		}
		buildSpec := docker.BuildSpec{
			Image:      fullImage,
			Tag:        tag,
			ContextDir: build.ContextDir,
			Dockerfile: build.Dockerfile,
		}
		if err := localDocker.Build(ctx, buildSpec); err != nil {
			return err
		}
		if err := localDocker.Push(ctx, configFile.Registry.Server, image, tag); err != nil {
			return err
		}
	}
	if serviceName != "" {
		if _, ok := builtImages[serviceName]; !ok {
			return fmt.Errorf("service %q not found", serviceName)
		}
	}

	w.reporter.Section("Verify servers")
	for name, server := range configFile.Servers {
		step = w.reporter.Step("Verify server %q", name)
		sshExec := run.NewSSH(server.Host, server.User, server.Port, step.Output)
		sshSys := system.New(sshExec)
		sshCaddy := caddy.New(sshExec)

		if err := sshSys.Require(ctx, []string{"docker", "curl"}); err != nil {
			return fmt.Errorf("server %q is not deploy-ready: %w", name, err)
		}
		if err := sshCaddy.Status(ctx); err != nil {
			return fmt.Errorf("server %q caddy admin api is not reachable: %w", name, err)
		}
		step.Info("server is deploy-ready")
	}

	if len(configFile.Accessories) > 0 {
		w.reporter.Section("Deploy accessories")
		for name, accessory := range configFile.Accessories {
			for _, serverName := range accessory.Servers {
				server, ok := configFile.Servers[serverName]
				if !ok {
					return fmt.Errorf("accessories.%s.servers references unknown server %q", name, serverName)
				}
				if err := w.deployAccessory(ctx, configPath, configFile, name, accessory, serverName, server); err != nil {
					return err
				}
			}
		}
	}

	w.reporter.Section("Deploy services")
	for name, service := range configFile.Services {
		if serviceName != "" && serviceName != name {
			continue
		}
		for _, serverName := range service.Servers {
			server, ok := configFile.Servers[serverName]
			if !ok {
				return fmt.Errorf("services.%s.servers references unknown server %q", name, serverName)
			}
			fullImage := builtImages[name]
			if err := w.deployService(ctx, configPath, configFile, name, service, serverName, server, fullImage, tag); err != nil {
				return err
			}
		}
	}

	return nil
}

func (w workflow) deployAccessory(ctx context.Context, configPath string, configFile config.File, name string, accessory *config.Accessory, serverName string, server *config.Server) error {
	step := w.reporter.Step("Ensure accessory %q on server %q", name, serverName)

	sshExec := run.NewSSH(server.Host, server.User, server.Port, step.Output)
	sshDocker := docker.New(sshExec)

	existing, err := sshDocker.AccessoryContainers(ctx, configFile.Name, name, serverName)
	if err != nil {
		return err
	}
	if len(existing) > 0 {
		for _, container := range existing {
			if container.State != "running" {
				if err := sshDocker.Start(ctx, container.Name); err != nil {
					return err
				}
			}
		}
		step.Info("accessory already exists")
		return nil
	}

	if err := sshDocker.Pull(ctx, accessory.Image); err != nil {
		return err
	}

	networkName := fmt.Sprintf("cadock-%s", configFile.Name)
	if err := sshDocker.EnsureNetwork(ctx, networkName); err != nil {
		return err
	}

	env, err := accessoryEnv(configPath, accessory)
	if err != nil {
		return err
	}
	volumes := config.ResolveVolumes(configFile.Name, "accessory", name, accessory.Volumes)

	containerName := fmt.Sprintf("cadock-%s-%s-%s", configFile.Name, name, serverName)
	if err := sshDocker.Create(ctx, docker.ContainerSpec{
		Name:       containerName,
		Image:      accessory.Image,
		Network:    networkName,
		Ports:      accessory.Ports,
		Entrypoint: accessory.Entrypoint,
		Command:    accessory.Command,
		Env:        env,
		Volumes:    volumes,
		Labels: map[string]string{
			"cadock.managed":    "true",
			"cadock.project":    configFile.Name,
			"cadock.accessory":  name,
			"cadock.server":     serverName,
			"cadock.kind":       "accessory",
			"cadock.image":      accessory.Image,
			"cadock.created-at": fmt.Sprintf("%d", time.Now().Unix()),
		},
	}); err != nil {
		return err
	}
	if err := sshDocker.Start(ctx, containerName); err != nil {
		_ = sshDocker.Remove(ctx, containerName)
		return err
	}

	return nil
}

func (w workflow) deployService(ctx context.Context, configPath string, configFile config.File, name string, service *config.Service, serverName string, server *config.Server, image string, generation string) error {
	step := w.reporter.Step("Deploy service %q on server %q", name, serverName)

	sshExec := run.NewSSH(server.Host, server.User, server.Port, step.Output)
	sshDocker := docker.New(sshExec)
	sshCaddy := caddy.New(sshExec)

	password, err := secret.Get(configPath, configFile.Registry.Password) // NOTE: maybe this should use config.File instead directly or just the config.Secrets object?
	if err != nil {
		return err
	}
	if err := sshDocker.Login(ctx, configFile.Registry.Server, configFile.Registry.Username, password); err != nil {
		return err
	}
	step.Info("registry login successful")

	if err := sshDocker.Pull(ctx, image); err != nil {
		return err
	}

	networkName := fmt.Sprintf("cadock-%s", configFile.Name)
	if err := sshDocker.EnsureNetwork(ctx, networkName); err != nil {
		return err
	}

	env, err := serviceEnv(configPath, service)
	if err != nil {
		return err
	}
	volumes := config.ResolveVolumes(configFile.Name, "service", name, service.Volumes)

	containerName := fmt.Sprintf("cadock-%s-%s-%s-%d", configFile.Name, name, generation, time.Now().Unix())
	port := 0
	if service.Caddy != nil {
		port = service.Caddy.UpstreamPort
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
		Labels: map[string]string{
			"cadock.managed":    "true",
			"cadock.project":    configFile.Name,
			"cadock.service":    name,
			"cadock.server":     serverName,
			"cadock.kind":       "service",
			"cadock.generation": generation,
			"cadock.image":      image,
			"cadock.created-at": fmt.Sprintf("%d", time.Now().Unix()),
		},
	}); err != nil {
		return err
	}

	if err := sshDocker.Start(ctx, containerName); err != nil {
		_ = sshDocker.Remove(ctx, containerName)
		return err
	}

	hostPorts, err := sshDocker.ContainerHostPorts(ctx, containerName)
	if err != nil {
		_ = sshDocker.Remove(ctx, containerName)
		return err
	}

	if service.Caddy != nil {
		if len(hostPorts) == 0 {
			_ = sshDocker.Remove(ctx, containerName)
			return fmt.Errorf("container %q did not publish a host port", containerName)
		}

		endpoint := "http://127.0.0.1:" + hostPorts[0]
		if service.Healthcheck != nil {
			endpoint += service.Healthcheck.Path
			interval, timeout, err := healthcheckTiming(service.Healthcheck)
			if err != nil {
				_ = sshDocker.Remove(ctx, containerName)
				return err
			}
			if _, err := sshDocker.WaitOnHTTP(ctx, endpoint, interval, timeout, 60); err != nil {
				_ = sshDocker.Remove(ctx, containerName)
				return err
			}
		} else {
			step.Warn("no healthcheck configured; switching after container start")
		}

		upstream := "127.0.0.1:" + hostPorts[0]
		routeID := caddy.RouteID(configFile.Name, name)
		proxyID := caddy.ProxyID(configFile.Name, name)
		if err := sshCaddy.EnsureRoute(ctx, caddy.RouteSpec{
			RouteID:  routeID,
			ProxyID:  proxyID,
			Domains:  service.Caddy.Domains,
			Upstream: upstream,
		}); err != nil {
			_ = sshDocker.Remove(ctx, containerName)
			return err
		}
		if err := sshCaddy.PatchUpstream(ctx, proxyID, upstream); err != nil {
			_ = sshDocker.Remove(ctx, containerName)
			return err
		}
		step.Info("caddy upstream switched to %s", upstream)
	}

	if err := sshDocker.StopOldServiceContainers(ctx, configFile.Name, name, serverName, containerName); err != nil {
		return err
	}
	if err := sshDocker.PruneServiceContainers(ctx, configFile.Name, name, serverName, 3); err != nil {
		return err
	}

	return nil
}

func serviceEnv(configPath string, service *config.Service) (map[string]string, error) {
	return runtimeEnv(configPath, service.EnvFile, service.Env, service.Secrets)
}

func accessoryEnv(configPath string, accessory *config.Accessory) (map[string]string, error) {
	return runtimeEnv(configPath, accessory.EnvFile, accessory.Env, accessory.Secrets)
}

func runtimeEnv(configPath string, envFileRef string, inline map[string]string, secrets []string) (map[string]string, error) {
	env := map[string]string{}

	if envFileRef != "" {
		envFile := envFileRef
		if !filepath.IsAbs(envFile) {
			envFile = filepath.Join(filepath.Dir(configPath), envFile)
		}
		if _, err := os.Stat(envFile); err != nil {
			return nil, err
		}
		values, err := godotenv.Read(envFile)
		if err != nil {
			return nil, err
		}
		maps.Copy(env, values)
	}

	maps.Copy(env, inline)

	for _, key := range secrets {
		value, err := secret.Get(configPath, key)
		if err != nil {
			return nil, err
		}
		env[key] = value
	}

	return env, nil
}

func healthcheckTiming(healthcheck *config.Healthcheck) (time.Duration, time.Duration, error) {
	interval, err := time.ParseDuration(healthcheck.Interval)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid healthcheck interval %q: %w", healthcheck.Interval, err)
	}
	timeout, err := time.ParseDuration(healthcheck.Timeout)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid healthcheck timeout %q: %w", healthcheck.Timeout, err)
	}
	return interval, timeout, nil
}
