package workflow

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"sort"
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

func (w workflow) RunDeploy(ctx context.Context, file config.File, configPath string, serviceName string, opts DeployOptions) error {
	w.reporter.Section("Pre deployment")

	localRunner := run.NewLocal()
	localSys := system.New(localRunner)
	localGit := git.New(localRunner)
	localDocker := docker.New(localRunner)

	step := w.reporter.Step("Check client system")
	localRunner.SetOutput(step.Output)
	if err := localSys.Require(ctx, []string{"git", "ssh", "docker"}); err != nil {
		return err
	}
	step.Info("system looks good")

	step = w.reporter.Step("Check GIT state")
	localRunner.SetOutput(step.Output)
	isDirty, err := localGit.IsDirty(ctx)
	if err != nil {
		return err
	}
	if isDirty && !opts.AllowDirty {
		return fmt.Errorf("git worktree is dirty, stash or commit changes")
	}
	if isDirty {
		step.Warn("git worktree is dirty")
	} else {
		step.Info("git worktree is clean")
	}

	tag, err := localGit.ShortSHA(ctx)
	if err != nil {
		return err
	}
	if isDirty {
		tag += fmt.Sprintf("-dirty-%d", time.Now().Unix())
	}

	step = w.reporter.Step("Login to registry")
	password, err := secret.Get(configPath, file.Registry.Password)
	if err != nil {
		return err
	}
	localRunner.SetOutput(step.Output)
	if err := localDocker.Login(ctx, file.Registry.Server, file.Registry.Username, password); err != nil {
		return err
	}
	step.Info("login successful")

	builtImages := map[string]string{}
	for _, name := range sortedKeys(file.Services) {
		service := file.Services[name]
		if serviceName != "" && serviceName != name {
			continue
		}
		if service.Image == "" {
			return fmt.Errorf("services.%s.image is required", name)
		}

		image := config.ResolveImage(service.Image)
		fullImage := docker.FullImage(file.Registry.Server, image, tag)
		builtImages[name] = fullImage

		step = w.reporter.Step("Build & push image for %q", name)
		localRunner.SetOutput(step.Output)
		if !strings.Contains(service.Image, file.Registry.Server) {
			step.Info("image %q uses registry %q for this deploy", service.Image, file.Registry.Server)
		}

		build := docker.BuildSpec{
			Image:      fullImage,
			Tag:        tag,
			ContextDir: ".",
			Dockerfile: "Dockerfile",
		}
		if service.Build != nil {
			build.ContextDir = service.Build.Context
			build.Dockerfile = service.Build.Dockerfile
		}
		if err := localDocker.Build(ctx, build); err != nil {
			return err
		}
		if err := localDocker.Push(ctx, file.Registry.Server, image, tag); err != nil {
			return err
		}
	}
	if serviceName != "" {
		if _, ok := builtImages[serviceName]; !ok {
			return fmt.Errorf("service %q not found", serviceName)
		}
	}

	w.reporter.Section("Prepare servers")
	for _, name := range sortedKeys(file.Servers) {
		server := file.Servers[name]
		step = w.reporter.Step("Verify server %q", name)
		sshExec := run.NewSSH(server.Host, server.User, server.Port)
		sshExec.SetOutput(step.Output)
		sshDocker := docker.New(sshExec)
		sshCaddy := caddy.New(sshExec)
		if err := sshDocker.EnsureInstalled(ctx); err != nil {
			return fmt.Errorf("server %q docker is not deploy-ready: %w", name, err)
		}
		if err := sshCaddy.EnsureInstalled(ctx); err != nil {
			return fmt.Errorf("server %q caddy admin api is not deploy-ready: %w", name, err)
		}
		step.Info("server is deploy-ready")
	}

	if len(file.Accessories) > 0 {
		w.reporter.Section("Deploy accessories")
		for _, name := range sortedKeys(file.Accessories) {
			accessory := file.Accessories[name]
			for _, serverName := range accessory.Servers {
				server, ok := file.Servers[serverName]
				if !ok {
					return fmt.Errorf("accessories.%s.servers references unknown server %q", name, serverName)
				}
				if err := w.deployAccessory(ctx, configPath, file, name, accessory, serverName, server); err != nil {
					return err
				}
			}
		}
	}

	w.reporter.Section("Deploy services")
	for _, name := range sortedKeys(file.Services) {
		service := file.Services[name]
		if serviceName != "" && serviceName != name {
			continue
		}
		for _, serverName := range service.Servers {
			server, ok := file.Servers[serverName]
			if !ok {
				return fmt.Errorf("services.%s.servers references unknown server %q", name, serverName)
			}
			if err := w.deployService(ctx, configPath, file, name, service, serverName, server, builtImages[name]); err != nil {
				return err
			}
		}
	}

	return nil
}

func (w workflow) deployAccessory(ctx context.Context, configPath string, file config.File, name string, accessory *config.Accessory, serverName string, server *config.Server) error {
	step := w.reporter.Step("Deploy accessory %q on %q", name, serverName)

	sshRunner := run.NewSSH(server.Host, server.User, server.Port)
	sshRunner.SetOutput(step.Output)
	sshDocker := docker.New(sshRunner)

	env, err := runtimeEnv(configPath, accessory.EnvFile, accessory.Env, accessory.Secrets)
	if err != nil {
		return err
	}
	volumes := config.ResolveVolumes(file.Name, "accessory", name, accessory.Volumes)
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

	containerName := docker.AccessoryContainerName(file.Name, name, serverName) + "-" + fingerprint[:12]
	containers, err := sshDocker.AccessoryContainers(ctx, file.Name, name, serverName)
	if err != nil {
		return err
	}

	for _, container := range containers {
		if container.Name == containerName {
			if container.State != "running" {
				if err := sshDocker.Start(ctx, container.Name); err != nil {
					w.warnCleanup(step, "could not start existing container %q: %v", container.Name, err)
					return err
				}
			}
			for _, old := range containers {
				if old.Name == containerName {
					continue
				}
				w.cleanupContainer(ctx, step, sshDocker, old.Name)
				w.cleanupImage(ctx, step, sshDocker, old.Image)
			}
			step.Info("accessory unchanged")
			return nil
		}
	}

	if err := sshDocker.Pull(ctx, accessory.Image); err != nil {
		return err
	}

	networkName := fmt.Sprintf("cadock-%s", file.Name)
	if err := sshDocker.EnsureNetwork(ctx, networkName); err != nil {
		return err
	}

	if len(containers) > 0 {
		step.Info("accessory changed, recreating")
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
	if err := sshDocker.Start(ctx, containerName); err != nil {
		w.cleanupContainer(ctx, step, sshDocker, containerName)
		return err
	}

	for _, container := range containers {
		if container.Name == containerName {
			continue
		}
		w.cleanupContainer(ctx, step, sshDocker, container.Name)
		w.cleanupImage(ctx, step, sshDocker, container.Image)
	}

	return nil
}

func (w workflow) deployService(ctx context.Context, configPath string, file config.File, name string, service *config.Service, serverName string, server *config.Server, image string) error {
	step := w.reporter.Step("Deploy service %q on %q", name, serverName)

	sshRunner := run.NewSSH(server.Host, server.User, server.Port)
	sshRunner.SetOutput(step.Output)
	sshDocker := docker.New(sshRunner)
	sshCaddy := caddy.New(sshRunner)

	password, err := secret.Get(configPath, file.Registry.Password)
	if err != nil {
		return err
	}
	if err := sshDocker.Login(ctx, file.Registry.Server, file.Registry.Username, password); err != nil {
		return err
	}
	step.Info("registry login successful")

	env, err := runtimeEnv(configPath, service.EnvFile, service.Env, service.Secrets)
	if err != nil {
		return err
	}
	volumes := config.ResolveVolumes(file.Name, "service", name, service.Volumes)
	fingerprint, err := config.HashData(struct {
		Image      string               `json:"image"`
		Entrypoint []string             `json:"entrypoint,omitempty"`
		Command    []string             `json:"command,omitempty"`
		Port       int                  `json:"port,omitempty"`
		Caddy      *config.CaddyService `json:"caddy,omitempty"`
		Env        map[string]string    `json:"env,omitempty"`
		Volumes    []*config.Volume     `json:"volumes,omitempty"`
	}{
		Image:      image,
		Entrypoint: service.Entrypoint,
		Command:    service.Command,
		Port:       upstreamPort(service),
		Caddy:      service.Caddy,
		Env:        env,
		Volumes:    volumes,
	})
	if err != nil {
		return err
	}

	containerName := docker.ServiceContainerName(file.Name, name, serverName, fingerprint[:12])
	containers, err := sshDocker.ServiceContainers(ctx, file.Name, name, serverName)
	if err != nil {
		return err
	}

	for _, container := range containers {
		if container.Name == containerName {
			if container.State != "running" {
				if err := sshDocker.Start(ctx, container.Name); err != nil {
					return err
				}
			}
			if service.Caddy != nil {
				hostPorts, err := sshDocker.ContainerHostPorts(ctx, container.Name)
				if err != nil {
					return err
				}
				if len(hostPorts) == 0 {
					return fmt.Errorf("container %q did not publish a host port", containerName)
				}
				if err := w.ensureServiceRoute(ctx, sshCaddy, file, name, service, hostPorts[0], step); err != nil {
					return err
				}
			}
			for _, old := range containers {
				if old.Name == containerName {
					continue
				}
				w.cleanupContainer(ctx, step, sshDocker, old.Name)
				w.cleanupImage(ctx, step, sshDocker, old.Image)
			}
			step.Info("service unchanged")
			return nil
		}
	}

	if err := sshDocker.Pull(ctx, image); err != nil {
		return err
	}

	networkName := fmt.Sprintf("cadock-%s", file.Name)
	if err := sshDocker.EnsureNetwork(ctx, networkName); err != nil {
		return err
	}

	port := upstreamPort(service)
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
		return err
	}
	if err := sshDocker.Start(ctx, containerName); err != nil {
		w.cleanupContainer(ctx, step, sshDocker, containerName)
		return err
	}

	hostPorts, err := sshDocker.ContainerHostPorts(ctx, containerName)
	if err != nil {
		w.cleanupContainer(ctx, step, sshDocker, containerName)
		return err
	}

	if service.Caddy != nil {
		if len(hostPorts) == 0 {
			w.cleanupContainer(ctx, step, sshDocker, containerName)
			return fmt.Errorf("container %q did not publish a host port", containerName)
		}

		endpoint := "http://127.0.0.1:" + hostPorts[0]
		if service.Caddy.Healthcheck != nil {
			endpoint += service.Caddy.Healthcheck.Path
			interval, timeout, err := healthcheckTiming(service.Caddy.Healthcheck)
			if err != nil {
				w.cleanupContainer(ctx, step, sshDocker, containerName)
				return err
			}
			if _, err := sshDocker.WaitOnHTTP(ctx, endpoint, interval, timeout, 60); err != nil {
				w.cleanupContainer(ctx, step, sshDocker, containerName)
				return err
			}
		}

		if err := w.ensureServiceRoute(ctx, sshCaddy, file, name, service, hostPorts[0], step); err != nil {
			w.cleanupContainer(ctx, step, sshDocker, containerName)
			return err
		}
	}

	for _, container := range containers {
		if container.Name == containerName {
			continue
		}
		w.cleanupContainer(ctx, step, sshDocker, container.Name)
		w.cleanupImage(ctx, step, sshDocker, container.Image)
	}

	return nil
}

func (w workflow) ensureServiceRoute(ctx context.Context, sshCaddy caddy.Caddy, file config.File, name string, service *config.Service, hostPort string, step *ui.Step) error {
	upstream := "127.0.0.1:" + hostPort
	routeID := caddy.RouteID(file.Name, name)
	proxyID := caddy.ProxyID(file.Name, name)
	if err := sshCaddy.EnsureRoute(ctx, caddy.RouteSpec{
		RouteID:  routeID,
		ProxyID:  proxyID,
		Domains:  service.Caddy.Domains,
		Upstream: upstream,
	}); err != nil {
		return err
	}
	if err := sshCaddy.PatchUpstream(ctx, proxyID, upstream); err != nil {
		return err
	}
	step.Info("caddy upstream switched to %s", upstream)
	return nil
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

func upstreamPort(service *config.Service) int {
	if service.Caddy == nil {
		return 0
	}
	return service.Caddy.UpstreamPort
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func (w workflow) cleanupContainer(ctx context.Context, step *ui.Step, sshDocker docker.Docker, name string) {
	if err := sshDocker.Remove(ctx, name); err != nil {
		w.warnCleanup(step, "could not remove container %q: %v", name, err)
	}
}

func (w workflow) cleanupImage(ctx context.Context, step *ui.Step, sshDocker docker.Docker, name string) {
	if err := sshDocker.RemoveImage(ctx, name); err != nil {
		w.warnCleanup(step, "could not remove image %q: %v", name, err)
	}
}

func (w workflow) warnCleanup(step *ui.Step, format string, args ...any) {
	if step != nil {
		step.Warn(format, args...)
		return
	}
	ui.Warn(format, args...)
}
