package workflow

import (
	"context"
	"fmt"
	"maps"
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

func RunDeployAI(ctx context.Context, file config.File, tag string, allowDirty bool) error {
	reporter := ui.NewReporter()
	defer reporter.Close()

	deploy := &DeployAI{
		Reporter:   reporter,
		File:       file,
		Tag:        tag,
		AllowDirty: allowDirty,
	}
	if err := deploy.Run(ctx); err != nil {
		return reporter.Failed(err)
	}
	return nil
}

type DeployAI struct {
	Reporter *ui.Reporter
	File     config.File

	Tag                string
	AllowDirty         bool
	ReplaceAccessories bool

	imageTag string
	isDirty  bool
}

type deployAIRuntime struct {
	runner run.Runner
	docker docker.Docker
	caddy  caddy.Caddy
}

func (d *DeployAI) Run(ctx context.Context) error {
	if d.Reporter == nil {
		d.Reporter = ui.NewReporter()
		defer d.Reporter.Close()
	}

	d.imageTag = strings.TrimSpace(d.Tag)
	buildImages := d.imageTag == ""

	if err := d.checkClient(ctx, buildImages); err != nil {
		return err
	}
	if buildImages {
		if err := d.resolveGitTag(ctx); err != nil {
			return err
		}
		if err := d.loginLocal(ctx); err != nil {
			return err
		}
		if err := d.buildAndPushServices(ctx); err != nil {
			return err
		}
	}

	runtimes, err := d.prepareServers(ctx)
	if err != nil {
		return err
	}

	desired := map[string]map[string]struct{}{}
	if err := d.deployAccessories(ctx, runtimes, desired); err != nil {
		return err
	}
	if err := d.deployServices(ctx, runtimes, desired); err != nil {
		return err
	}
	return d.prune(ctx, runtimes, desired)
}

func (d *DeployAI) checkClient(ctx context.Context, buildImages bool) error {
	localRunner := run.NewLocal(d.Reporter.Output())

	commands := []string{"ssh"}
	if buildImages {
		commands = append(commands, "git", "docker")
	}

	d.Reporter.Step("Check client system")
	var missing []string
	for _, command := range commands {
		script := fmt.Sprintf("command -v %s >/dev/null", run.ShellQuote(command))
		if _, err := localRunner.Run(ctx, "check client system", script); err != nil {
			missing = append(missing, command)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required commands: %s", strings.Join(missing, ", "))
	}

	if !buildImages {
		return nil
	}

	d.Reporter.Step("Check docker daemon")
	if _, err := localRunner.Run(ctx, "check docker daemon", "docker info >/dev/null"); err != nil {
		return err
	}

	step := d.Reporter.Step("Check GIT state")
	result, err := localRunner.Run(ctx, "git is dirty", "git status --porcelain")
	if err != nil {
		return err
	}
	d.isDirty = result.StdoutText() != ""
	if d.isDirty && !d.AllowDirty {
		return fmt.Errorf("git worktree is dirty, stash or commit changes")
	}
	if d.isDirty {
		step.Warn("git worktree is dirty")
	}

	return nil
}

func (d *DeployAI) resolveGitTag(ctx context.Context) error {
	localRunner := run.NewLocal(d.Reporter.Output())
	result, err := localRunner.Run(ctx, "git short SHA", "git rev-parse --short HEAD")
	if err != nil {
		return err
	}

	d.imageTag = result.StdoutText()
	if d.isDirty {
		d.imageTag += fmt.Sprintf("-dirty-%d", time.Now().Unix())
	}
	return nil
}

func (d *DeployAI) loginLocal(ctx context.Context) error {
	localRunner := run.NewLocal(d.Reporter.Output())
	localDocker := docker.New(localRunner)

	d.Reporter.Step("Login to registry")
	password, err := secret.Get(d.File.Secrets.File, d.File.Registry.Password)
	if err != nil {
		return err
	}
	return localDocker.Login(ctx, d.File.Registry.Server, d.File.Registry.Username, password)
}

func (d *DeployAI) buildAndPushServices(ctx context.Context) error {
	localRunner := run.NewLocal(d.Reporter.Output())
	localDocker := docker.New(localRunner)

	for name, service := range d.File.Services {
		d.Reporter.Step("Build image %q", name)
		if err := localDocker.Build(ctx, docker.BuildSpec{
			Registry:   d.File.Registry.Server,
			Image:      service.Image,
			Tag:        d.imageTag,
			ContextDir: service.Build.Context,
			Dockerfile: service.Build.Dockerfile,
		}); err != nil {
			return err
		}

		d.Reporter.Step("Push image %q", name)
		if err := localDocker.Push(ctx, d.File.Registry.Server, service.Image, d.imageTag); err != nil {
			return err
		}
	}

	return nil
}

func (d *DeployAI) prepareServers(ctx context.Context) (map[string]deployAIRuntime, error) {
	runtimes := map[string]deployAIRuntime{}

	for serverName, server := range d.File.Servers {
		d.Reporter.Step("Verify server %q", serverName)
		sshRunner := run.NewSSH(server.Host, server.User, server.Port, d.Reporter.Output())
		sshDocker := docker.New(sshRunner)
		sshCaddy := caddy.New(sshRunner)

		if err := sshDocker.EnsureInstalled(ctx); err != nil {
			return nil, fmt.Errorf("server %q docker is not deploy-ready: %w", serverName, err)
		}

		needsCaddy, onDemandAsk := d.serverNeedsCaddy(serverName)
		if needsCaddy {
			if err := sshCaddy.EnsureInstalled(ctx); err != nil {
				return nil, fmt.Errorf("server %q caddy admin api is not deploy-ready: %w", serverName, err)
			}
			hasRoutes, err := sshCaddy.HasRoutes(ctx)
			if err != nil {
				return nil, err
			}
			if !hasRoutes {
				if err := sshCaddy.OnDemandTLS(ctx, onDemandAsk); err != nil {
					return nil, fmt.Errorf("server %q caddy tls automation is not deploy-ready: %w", serverName, err)
				}
			}
		}

		runtimes[serverName] = deployAIRuntime{
			runner: sshRunner,
			docker: sshDocker,
			caddy:  sshCaddy,
		}
	}

	return runtimes, nil
}

func (d *DeployAI) serverNeedsCaddy(serverName string) (bool, string) {
	needed := false
	onDemandAsk := ""
	for _, service := range d.File.Services {
		if service.Caddy == nil || !containsString(service.Servers, serverName) {
			continue
		}
		needed = true
		if ask := strings.TrimSpace(service.Caddy.OnDemandTLS.Ask); ask != "" {
			onDemandAsk = ask
		}
	}
	return needed, onDemandAsk
}

func (d *DeployAI) deployAccessories(ctx context.Context, runtimes map[string]deployAIRuntime, desired map[string]map[string]struct{}) error {
	for name, accessory := range d.File.Accessories {
		for _, serverName := range accessory.Servers {
			runtime := runtimes[serverName]
			step := d.Reporter.Step("Deploy accessory %q on %q", name, serverName)

			env, err := d.accessoryEnv(accessory)
			if err != nil {
				return err
			}
			fingerprint, err := config.HashData(map[string]any{
				"image":      accessory.Image,
				"entrypoint": accessory.Entrypoint,
				"command":    accessory.Command,
				"ports":      accessory.Ports,
				"volumes":    accessory.Volumes,
				"env_file":   accessory.EnvFile,
				"env":        env,
			})
			if err != nil {
				return err
			}

			imageRef := accessory.Image
			prefix := containerPrefix(d.File.Name, name, serverName)
			containers, err := runtime.docker.ContainersByPrefix(ctx, prefix)
			if err != nil {
				return err
			}

			d.Reporter.Step("Prepare accessory %q on %q", name, serverName)
			if err := runtime.docker.Pull(ctx, "", imageRef, ""); err != nil {
				return err
			}
			imageID, err := inspectImageID(ctx, runtime.runner, imageRef)
			if err != nil {
				return err
			}
			desiredName := containerName(prefix, fingerprint, imageID)
			rememberDesired(desired, serverName, desiredName)
			existing := namesSet(containers)

			if kept, err := keepRunningContainer(ctx, runtime.docker, desiredName, existing); err != nil {
				return err
			} else if kept {
				for _, existing := range containers {
					if existing == desiredName {
						continue
					}
					if err := runtime.docker.Remove(ctx, existing); err != nil {
						step.Warn("could not remove old accessory %q: %v", existing, err)
					}
				}
				continue
			}

			if len(containers) > 0 && !d.ReplaceAccessories {
				return fmt.Errorf("accessory %q on %q may need replacement; rerun with ReplaceAccessories enabled to allow downtime", name, serverName)
			}

			if d.ReplaceAccessories {
				for _, existing := range containers {
					if err := runtime.docker.Remove(ctx, existing); err != nil {
						return err
					}
				}
			}

			networkName := projectNetwork(d.File.Name)
			volumeOwner := fmt.Sprintf("%s-%s-%s", d.File.Name, name, serverName)
			if err := runtime.docker.EnsureNetwork(ctx, networkName); err != nil {
				return err
			}
			if err := runtime.docker.Create(ctx, docker.ContainerSpec{
				Name:        desiredName,
				Alias:       name,
				VolumeOwner: volumeOwner,
				Image:       accessory.Image,
				Network:     networkName,
				Ports:       accessory.Ports,
				Entrypoint:  accessory.Entrypoint,
				Command:     accessory.Command,
				Env:         env,
				Volumes:     accessory.Volumes,
			}); err != nil {
				return err
			}
			if err := runtime.docker.Start(ctx, desiredName); err != nil {
				if removeErr := runtime.docker.Remove(ctx, desiredName); removeErr != nil {
					step.Warn("could not remove container %q: %v", desiredName, removeErr)
				}
				return err
			}
		}
	}

	return nil
}

func (d *DeployAI) deployServices(ctx context.Context, runtimes map[string]deployAIRuntime, desired map[string]map[string]struct{}) error {
	for name, service := range d.File.Services {
		for _, serverName := range service.Servers {
			if err := d.deployService(ctx, name, service, serverName, runtimes[serverName], desired); err != nil {
				return err
			}
		}
	}
	return nil
}

func (d *DeployAI) deployService(ctx context.Context, name string, service config.Service, serverName string, runtime deployAIRuntime, desired map[string]map[string]struct{}) error {
	step := d.Reporter.Step("Deploy service %q on %q", name, serverName)

	password, err := secret.Get(d.File.Secrets.File, d.File.Registry.Password)
	if err != nil {
		return err
	}
	if err := runtime.docker.Login(ctx, d.File.Registry.Server, d.File.Registry.Username, password); err != nil {
		return err
	}

	env, err := d.serviceEnv(service)
	if err != nil {
		return err
	}

	port := 0
	if service.Caddy != nil {
		port = service.Caddy.UpstreamPort
	}
	fingerprint, err := config.HashData(map[string]any{
		"registry":   d.File.Registry.Server,
		"image":      service.Image,
		"tag":        d.imageTag,
		"entrypoint": service.Entrypoint,
		"command":    service.Command,
		"port":       port,
		"volumes":    service.Volumes,
		"env_file":   service.EnvFile,
		"env":        env,
	})
	if err != nil {
		return err
	}

	d.Reporter.Step("Prepare service %q on %q", name, serverName)
	if err := runtime.docker.Pull(ctx, d.File.Registry.Server, service.Image, d.imageTag); err != nil {
		return err
	}
	imageRef := aiImageRef(d.File.Registry.Server, service.Image, d.imageTag)
	imageID, err := inspectImageID(ctx, runtime.runner, imageRef)
	if err != nil {
		return err
	}

	prefix := containerPrefix(d.File.Name, name, serverName)
	containers, err := runtime.docker.ContainersByPrefix(ctx, prefix)
	if err != nil {
		return err
	}
	existing := namesSet(containers)

	networkName := projectNetwork(d.File.Name)
	if err := runtime.docker.EnsureNetwork(ctx, networkName); err != nil {
		return err
	}

	var upstreams []string
	var created []string
	keep := map[string]struct{}{}
	for replica := 1; replica <= service.Replicas; replica++ {
		replicaPrefix := fmt.Sprintf("%s-%d", prefix, replica)
		desiredName := containerName(replicaPrefix, fingerprint, imageID)
		rememberDesired(desired, serverName, desiredName)
		keep[desiredName] = struct{}{}

		if kept, err := keepRunningContainer(ctx, runtime.docker, desiredName, existing); err != nil {
			return err
		} else if !kept {
			volumeOwner := fmt.Sprintf("%s-%s-%s-%d", d.File.Name, name, serverName, replica)
			if err := runtime.docker.Create(ctx, docker.ContainerSpec{
				Name:        desiredName,
				Alias:       name,
				VolumeOwner: volumeOwner,
				Registry:    d.File.Registry.Server,
				Image:       service.Image,
				Tag:         d.imageTag,
				Network:     networkName,
				Port:        port,
				Entrypoint:  service.Entrypoint,
				Command:     service.Command,
				Env:         env,
				Volumes:     service.Volumes,
			}); err != nil {
				removeCreated(ctx, step, runtime.docker, created)
				return err
			}
			if err := runtime.docker.Start(ctx, desiredName); err != nil {
				removeCreated(ctx, step, runtime.docker, append(created, desiredName))
				return err
			}
			created = append(created, desiredName)
		}

		if service.Caddy == nil {
			continue
		}
		upstream, err := d.waitService(ctx, runtime.docker, service, serverName, desiredName, created, step)
		if err != nil {
			return err
		}
		upstreams = append(upstreams, upstream)
	}

	if service.Caddy != nil {
		d.Reporter.Step("Switch traffic for %q on %q", name, serverName)
		if err := runtime.caddy.EnsureRoute(ctx, service.Caddy.Domains, upstreams, service.Caddy.LoadBalancing, service.Caddy.Healthcheck); err != nil {
			removeCreated(ctx, step, runtime.docker, created)
			return err
		}
	}

	for _, existing := range containers {
		if _, ok := keep[existing]; ok {
			continue
		}
		if err := runtime.docker.Remove(ctx, existing); err != nil {
			step.Warn("could not remove old service %q: %v", existing, err)
		}
	}

	return nil
}

func (d *DeployAI) waitService(ctx context.Context, sshDocker docker.Docker, service config.Service, serverName string, containerName string, created []string, step *ui.Step) (string, error) {
	d.Reporter.Step("Wait for service %q on %q", containerName, serverName)
	port := service.Caddy.UpstreamPort
	hostPort, published, err := sshDocker.ContainerHostPort(ctx, containerName, port)
	if err != nil {
		removeCreated(ctx, step, sshDocker, created)
		return "", err
	}
	if !published {
		removeCreated(ctx, step, sshDocker, created)
		return "", fmt.Errorf("service container %q on %q did not publish port %d", containerName, serverName, port)
	}

	path := strings.TrimSpace(service.Caddy.Healthcheck.Path)
	if path == "" {
		return "127.0.0.1:" + hostPort, nil
	}

	healthPort, err := strconv.Atoi(hostPort)
	if err != nil {
		removeCreated(ctx, step, sshDocker, created)
		return "", err
	}
	endpoint := fmt.Sprintf("http://127.0.0.1:%d%s", healthPort, path)
	interval, err := time.ParseDuration(service.Caddy.Healthcheck.Interval)
	if err != nil {
		removeCreated(ctx, step, sshDocker, created)
		return "", fmt.Errorf("invalid healthcheck interval %q: %w", service.Caddy.Healthcheck.Interval, err)
	}
	timeout, err := time.ParseDuration(service.Caddy.Healthcheck.Timeout)
	if err != nil {
		removeCreated(ctx, step, sshDocker, created)
		return "", fmt.Errorf("invalid healthcheck timeout %q: %w", service.Caddy.Healthcheck.Timeout, err)
	}
	if _, err := sshDocker.WaitOnHTTP(ctx, endpoint, interval, timeout, 60); err != nil {
		removeCreated(ctx, step, sshDocker, created)
		return "", err
	}

	return "127.0.0.1:" + hostPort, nil
}

func (d *DeployAI) prune(ctx context.Context, runtimes map[string]deployAIRuntime, desired map[string]map[string]struct{}) error {
	prefix := "cadock-" + normalizeDockerName(d.File.Name) + "-"
	for serverName, runtime := range runtimes {
		step := d.Reporter.Step("Prune managed containers on %q", serverName)
		containers, err := runtime.docker.ContainersByPrefix(ctx, prefix)
		if err != nil {
			return err
		}
		for _, containerName := range containers {
			if _, ok := desired[serverName][containerName]; ok {
				continue
			}
			if err := runtime.docker.Remove(ctx, containerName); err != nil {
				step.Warn("could not remove stale container %q: %v", containerName, err)
			}
		}
	}
	return nil
}

func (d *DeployAI) serviceEnv(service config.Service) (map[string]string, error) {
	env, err := readEnvFile(service.EnvFile)
	if err != nil {
		return nil, err
	}
	maps.Copy(env, service.EnvMap)
	for _, key := range service.Secrets {
		value, err := secret.Get(d.File.Secrets.File, key)
		if err != nil {
			return nil, err
		}
		env[key] = value
	}
	return env, nil
}

func (d *DeployAI) accessoryEnv(accessory config.Accessory) (map[string]string, error) {
	env, err := readEnvFile(accessory.EnvFile)
	if err != nil {
		return nil, err
	}
	maps.Copy(env, accessory.Env)
	for _, key := range accessory.Secrets {
		value, err := secret.Get(d.File.Secrets.File, key)
		if err != nil {
			return nil, err
		}
		env[key] = value
	}
	return env, nil
}

func readEnvFile(path string) (map[string]string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return map[string]string{}, nil
	}
	cleanPath := filepath.Clean(path)
	values, err := godotenv.Read(cleanPath)
	if err != nil {
		return nil, err
	}
	return values, nil
}

func inspectImageID(ctx context.Context, runner run.Runner, imageRef string) (string, error) {
	script := "docker image inspect -f '{{.Id}}' " + run.ShellQuote(imageRef)
	result, err := runner.Run(ctx, "docker image id", script)
	if err != nil {
		return "", err
	}
	imageID := result.StdoutText()
	if imageID == "" {
		return "", fmt.Errorf("could not inspect image id for %q", imageRef)
	}
	return imageID, nil
}

func keepRunningContainer(ctx context.Context, sshDocker docker.Docker, name string, existing map[string]struct{}) (bool, error) {
	if _, ok := existing[name]; !ok {
		return false, nil
	}
	running, err := sshDocker.Running(ctx, name)
	if err != nil {
		return false, err
	}
	if running {
		return true, nil
	}
	if err := sshDocker.Remove(ctx, name); err != nil {
		return false, err
	}
	return false, nil
}

func namesSet(names []string) map[string]struct{} {
	set := make(map[string]struct{}, len(names))
	for _, name := range names {
		set[name] = struct{}{}
	}
	return set
}

func removeCreated(ctx context.Context, step *ui.Step, sshDocker docker.Docker, names []string) {
	for _, name := range names {
		if err := sshDocker.Remove(ctx, name); err != nil {
			step.Warn("could not remove container %q: %v", name, err)
		}
	}
}

func rememberDesired(desired map[string]map[string]struct{}, serverName string, containerName string) {
	if desired[serverName] == nil {
		desired[serverName] = map[string]struct{}{}
	}
	desired[serverName][containerName] = struct{}{}
}

func projectNetwork(project string) string {
	return "cadock-" + normalizeDockerName(project)
}

func containerPrefix(project string, name string, serverName string) string {
	return strings.Join([]string{
		"cadock",
		normalizeDockerName(project),
		normalizeDockerName(name),
		normalizeDockerName(serverName),
	}, "-")
}

func containerName(prefix string, fingerprint string, imageID string) string {
	parts := []string{prefix, shortHash(fingerprint)}
	if imageID != "" {
		parts = append(parts, shortHash(imageID))
	}
	return strings.Join(parts, "-")
}

func shortHash(value string) string {
	value = strings.TrimSpace(value)
	value = strings.TrimPrefix(value, "sha256:")
	if len(value) > 12 {
		return value[:12]
	}
	return value
}

func normalizeDockerName(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var builder strings.Builder
	lastDash := false
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
			builder.WriteRune(r)
			lastDash = false
		case r >= '0' && r <= '9':
			builder.WriteRune(r)
			lastDash = false
		case r == '_' || r == '.':
			builder.WriteRune(r)
			lastDash = false
		default:
			if !lastDash {
				builder.WriteByte('-')
				lastDash = true
			}
		}
	}
	name := strings.Trim(builder.String(), "-.")
	if name == "" {
		return "default"
	}
	return name
}

func containsString(values []string, want string) bool {
	return slices.Contains(values, want)
}

func aiImageRef(registry string, image string, tag string) string {
	image = strings.TrimSpace(image)
	image = strings.TrimLeft(image, "/")
	if strings.TrimSpace(registry) != "" && !hasAIRegistryHost(image) {
		image = strings.TrimRight(registry, "/") + "/" + image
	}
	if tag != "" && !strings.Contains(filepath.Base(image), ":") {
		image += ":" + tag
	}
	return image
}

func hasAIRegistryHost(image string) bool {
	first, _, ok := strings.Cut(image, "/")
	if !ok {
		return false
	}
	return strings.Contains(first, ".") ||
		strings.Contains(first, ":") ||
		first == "localhost" ||
		first == "127.0.0.1"
}
