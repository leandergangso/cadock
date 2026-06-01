package workflow

import (
	"context"
	"fmt"
	"maps"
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

func RunDeploy(ctx context.Context, file config.File, tag string, allowDirty bool, pushLatest bool) error {
	reporter := ui.NewReporter()
	defer reporter.Close()

	projectID, err := config.ProjectIdentity(file)
	if err != nil {
		return reporter.Failed(err)
	}

	deploy := &deploy{
		reporter:         reporter,
		file:             file,
		projectID:        projectID,
		managed:          docker.NewManagedProject(projectID),
		tag:              tag,
		allowDirty:       allowDirty,
		pushLatest:       pushLatest,
		isDirty:          false,
		containersToKeep: make(map[string]map[string]struct{}),
	}
	err = deploy.run(ctx)
	if err != nil {
		return reporter.Failed(err)
	}
	return nil
}

type deploy struct {
	reporter   *ui.Reporter
	file       config.File
	projectID  string
	managed    docker.ManagedProject
	allowDirty bool
	pushLatest bool
	tag        string

	isDirty          bool
	containersToKeep map[string]map[string]struct{}
}

func (d *deploy) run(ctx context.Context) error {
	buildImages := d.tag == ""
	if !buildImages && d.pushLatest {
		return fmt.Errorf("--latest can only be used when building images")
	}

	if err := d.prepareLocal(ctx, buildImages); err != nil {
		return err
	}
	if err := d.checkServers(ctx); err != nil {
		return err
	}
	if buildImages {
		if err := d.buildAndPushImages(ctx); err != nil {
			return err
		}
	}

	for serverName, server := range d.file.Servers {
		if err := d.deployServer(ctx, serverName, server); err != nil {
			return err
		}
	}

	return nil
}

func (d *deploy) buildAndPushImages(ctx context.Context) error {
	localRunner := run.NewLocal(d.reporter.Output())
	localDocker := docker.New(localRunner)

	for name, service := range d.file.Services {
		d.reporter.Step("Build image %q", name)
		if err := localDocker.Build(ctx, docker.BuildSpec{
			Registry:   d.file.Registry.Server,
			Image:      service.Image,
			Tag:        d.tag,
			Context:    service.Build.Context,
			Dockerfile: service.Build.Dockerfile,
		}); err != nil {
			return err
		}

		d.reporter.Step("Push image %q", name)
		if err := localDocker.Push(ctx, d.file.Registry.Server, service.Image, d.tag, d.pushLatest); err != nil {
			return err
		}
	}

	return nil
}

func (d *deploy) deployServer(ctx context.Context, serverName string, server config.Server) error {
	sshRunner := run.NewSSH(server.Host, server.User, server.Port, d.reporter.Output())
	sshDocker := docker.New(sshRunner)
	sshCaddy := caddy.New(sshRunner)

	if err := d.prepareServer(ctx, serverName, sshDocker, sshCaddy); err != nil {
		return err
	}
	if err := d.deployAccessories(ctx, serverName, sshDocker); err != nil {
		return err
	}
	if err := d.deployServices(ctx, serverName, sshDocker, sshCaddy); err != nil {
		return err
	}
	if err := d.pruneRoutes(ctx, serverName, sshCaddy); err != nil {
		return err
	}
	if err := d.prune(ctx, serverName, sshDocker); err != nil {
		return err
	}

	return nil
}

func (d *deploy) checkServers(ctx context.Context) error {
	for serverName, server := range d.file.Servers {
		sshRunner := run.NewSSH(server.Host, server.User, server.Port, d.reporter.Output())
		sshDocker := docker.New(sshRunner)
		sshCaddy := caddy.New(sshRunner)

		if err := d.checkServer(ctx, serverName, sshDocker, sshCaddy); err != nil {
			return err
		}
	}
	return nil
}

func (d *deploy) checkServer(ctx context.Context, serverName string, sshDocker docker.Docker, sshCaddy caddy.Caddy) error {
	d.reporter.Step("Check docker on %q", serverName)
	if err := sshDocker.CheckReady(ctx); err != nil {
		return fmt.Errorf("server %q docker is not deploy-ready: %w", serverName, err)
	}

	if !serverUsesCaddy(d.file, serverName) {
		return nil
	}

	d.reporter.Step("Check caddy on %q", serverName)
	if err := sshCaddy.CheckReady(ctx); err != nil {
		return fmt.Errorf("server %q caddy is not deploy-ready: %w", serverName, err)
	}

	return nil
}

func (d *deploy) prepareLocal(ctx context.Context, buildImages bool) error {
	localRunner := run.NewLocal(d.reporter.Output())
	localDocker := docker.New(localRunner)

	commands := []string{"ssh"}
	if buildImages {
		commands = append(commands, "git", "docker")
	} else {
		commands = append(commands, "docker")
	}

	d.reporter.Step("Check client system")
	var missing []string
	for _, command := range commands {
		script := fmt.Sprintf("command -v %s >/dev/null", run.ShellQuote(command))
		_, err := localRunner.Run(ctx, "check client system", script)
		if err != nil {
			missing = append(missing, command)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required commands: %s", strings.Join(missing, ", "))
	}

	var err error
	if buildImages {
		step := d.reporter.Step("Check GIT state")
		result, err := localRunner.Run(ctx, "git is dirty", "git status --porcelain")
		if err != nil {
			return err
		}
		d.isDirty = result.StdoutText() != ""
		if d.isDirty && !d.allowDirty {
			return fmt.Errorf("git worktree is dirty, stash or commit changes")
		}
		if d.isDirty {
			step.Warn("git worktree is dirty")
		}

		result, err = localRunner.Run(ctx, "git short SHA", "git rev-parse --short HEAD")
		if err != nil {
			return err
		}
		d.tag = result.StdoutText()
		if d.isDirty {
			d.tag += fmt.Sprintf("-dirty-%d", time.Now().Unix())
		}
	}

	d.reporter.Step("Check docker daemon")
	_, err = localRunner.Run(ctx, "check docker daemon", "docker info >/dev/null")
	if err != nil {
		return err
	}

	d.reporter.Step("Login to registry")
	password, err := secret.Get(d.file.Secrets.File, d.file.Registry.Password)
	if err != nil {
		return err
	}
	err = localDocker.Login(ctx, d.file.Registry.Server, d.file.Registry.Username, password)
	if err != nil {
		return err
	}

	if !buildImages {
		for name, service := range d.file.Services {
			d.reporter.Step("Check image tag %q", name)
			err = localDocker.HasManifest(ctx, d.file.Registry.Server, service.Image, d.tag)
			if err != nil {
				return err
			}
		}
		return nil
	}

	return nil
}

func (d *deploy) prepareServer(ctx context.Context, serverName string, sshDocker docker.Docker, sshCaddy caddy.Caddy) error {
	d.reporter.Step("Check docker on %q", serverName)
	if err := sshDocker.CheckReady(ctx); err != nil {
		return fmt.Errorf("server %q docker is not deploy-ready: %w", serverName, err)
	}

	if !serverUsesCaddy(d.file, serverName) {
		return nil
	}

	d.reporter.Step("Check caddy on %q", serverName)
	if err := sshCaddy.CheckReady(ctx); err != nil {
		return fmt.Errorf("server %q caddy is not deploy-ready: %w", serverName, err)
	}

	endpoint := d.file.Caddy.OnDemandTLS.Endpoint
	subjects := d.file.Caddy.OnDemandTLS.Subjects
	currentEndpoint, err := sshCaddy.GetOnDemandTLS(ctx)
	if err != nil {
		return fmt.Errorf("server %q caddy tls automation is not deploy-ready: %w", serverName, err)
	}
	if currentEndpoint != "" && endpoint == "" {
		ok, err := ui.Confirm(ctx, fmt.Sprintf("Clear Caddy on-demand TLS permission endpoint on %q? This affects all services on the server.", serverName))
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("server %q caddy on-demand tls permission endpoint remains %q, refusing to continue with desired empty value", serverName, currentEndpoint)
		}
		err = sshCaddy.SetOnDemandTLS(ctx, endpoint, subjects)
		if err != nil {
			return fmt.Errorf("server %q caddy tls automation is not deploy-ready: %w", serverName, err)
		}
		return nil
	}
	if currentEndpoint != "" && currentEndpoint != endpoint {
		ok, err := ui.Confirm(ctx, fmt.Sprintf("Override Caddy on-demand TLS permission endpoint on %q? This affects all services on the server.", serverName))
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("server %q caddy on-demand tls permission endpoint remains %q, refusing to continue with desired %q", serverName, currentEndpoint, endpoint)
		}
		err = sshCaddy.SetOnDemandTLS(ctx, endpoint, subjects)
		if err != nil {
			return fmt.Errorf("server %q caddy tls automation is not deploy-ready: %w", serverName, err)
		}
		return nil
	}
	if endpoint != "" {
		err = sshCaddy.SetOnDemandTLS(ctx, endpoint, subjects)
		if err != nil {
			return fmt.Errorf("server %q caddy tls automation is not deploy-ready: %w", serverName, err)
		}
		return nil
	}

	return nil
}

func (d *deploy) deployAccessories(ctx context.Context, serverName string, sshDocker docker.Docker) error {
	for name, accessory := range d.file.Accessories {
		if !slices.Contains(accessory.Servers, serverName) {
			continue
		}
		step := d.reporter.Step("Deploy accessory %q on %q", name, serverName)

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
		containers, err := sshDocker.ContainersByLabels(ctx, d.managed.BaseLabels())
		if err != nil {
			return err
		}

		d.reporter.Step("Prepare accessory %q on %q", name, serverName)
		err = sshDocker.Pull(ctx, "", imageRef, "")
		if err != nil {
			return err
		}
		imageID, err := sshDocker.InspectImageID(ctx, "", imageRef, "")
		if err != nil {
			return err
		}
		plan := d.managed.Accessory(name, fingerprint, imageID, serverName)

		currentContainers, err := sshDocker.ContainersByLabels(ctx, plan.CurrentLabels)
		if err != nil {
			return err
		}

		desiredName := plan.DesiredName
		if d.containersToKeep[serverName] == nil {
			d.containersToKeep[serverName] = map[string]struct{}{}
		}
		d.containersToKeep[serverName][desiredName] = struct{}{}

		kept, err := d.keepRunningContainer(ctx, sshDocker, desiredName, currentContainers)
		if err != nil {
			return err
		}
		if kept {
			for _, existing := range containers {
				if existing == desiredName {
					continue
				}
				err = sshDocker.Remove(ctx, existing)
				if err != nil {
					step.Warn("could not remove old accessory %q: %v", existing, err)
				}
			}
			continue
		}

		createBeforeReplace := len(containers) > 0 && len(accessory.Ports) == 0
		replacementName := desiredName
		if createBeforeReplace {
			replacementName = plan.ReplacementName
		}

		if len(containers) > 0 {
			message := fmt.Sprintf("Replace accessory %q on %q? Old containers will be removed before the replacement starts because ports are published.", name, serverName)
			if createBeforeReplace {
				message = fmt.Sprintf("Replace accessory %q on %q? A replacement will be started before old containers are removed.", name, serverName)
			}
			ok, err := ui.Confirm(ctx, message)
			if err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("accessory %q on %q needs replacement", name, serverName)
			}
			if !createBeforeReplace {
				for _, existing := range containers {
					err = sshDocker.Remove(ctx, existing)
					if err != nil {
						return err
					}
				}
			}
		}

		labels := plan.CurrentLabels

		networkName := plan.NetworkName
		volumeOwner := plan.VolumeOwner
		err = sshDocker.EnsureNetwork(ctx, networkName)
		if err != nil {
			return err
		}
		err = sshDocker.Create(ctx, docker.ContainerSpec{
			Name:         replacementName,
			VolumeOwner:  volumeOwner,
			Image:        accessory.Image,
			Labels:       labels,
			Network:      networkName,
			PortMappings: accessory.Ports,
			Entrypoint:   accessory.Entrypoint,
			Command:      accessory.Command,
			Env:          env,
			Volumes:      accessory.Volumes,
		})
		if err != nil {
			return err
		}
		err = sshDocker.Start(ctx, replacementName)
		if err != nil {
			removeErr := sshDocker.Remove(ctx, replacementName)
			if removeErr != nil {
				step.Warn("could not remove container %q: %v", replacementName, removeErr)
			}
			return err
		}
		if createBeforeReplace {
			for _, existing := range containers {
				err = sshDocker.Remove(ctx, existing)
				if err != nil {
					return err
				}
			}
			err = sshDocker.Rename(ctx, replacementName, desiredName)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func (d *deploy) deployServices(ctx context.Context, serverName string, sshDocker docker.Docker, sshCaddy caddy.Caddy) error {
	for name, service := range d.file.Services {
		if !slices.Contains(service.Servers, serverName) {
			continue
		}

		step := d.reporter.Step("Deploy service %q on %q", name, serverName)

		password, err := secret.Get(d.file.Secrets.File, d.file.Registry.Password)
		if err != nil {
			return err
		}
		err = sshDocker.Login(ctx, d.file.Registry.Server, d.file.Registry.Username, password)
		if err != nil {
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
			"registry":   d.file.Registry.Server,
			"image":      service.Image,
			"tag":        d.tag,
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

		d.reporter.Step("Prepare service %q on %q", name, serverName)
		err = sshDocker.Pull(ctx, d.file.Registry.Server, service.Image, d.tag)
		if err != nil {
			return err
		}
		imageID, err := sshDocker.InspectImageID(ctx, d.file.Registry.Server, service.Image, d.tag)
		if err != nil {
			return err
		}

		containers, err := sshDocker.ContainersByLabels(ctx, d.managed.BaseLabels())
		if err != nil {
			return err
		}

		plan := d.managed.Service(name, fingerprint, imageID)

		networkName := plan.NetworkName
		err = sshDocker.EnsureNetwork(ctx, networkName)
		if err != nil {
			return err
		}

		var upstreams []string
		var created []string
		keep := map[string]struct{}{}
		for replica := 1; replica <= service.Replicas; replica++ {
			replicaPlan := plan.Replica(serverName, replica)

			currentContainers, err := sshDocker.ContainersByLabels(ctx, replicaPlan.CurrentLabels)
			if err != nil {
				return err
			}

			desiredName := replicaPlan.DesiredName
			if d.containersToKeep[serverName] == nil {
				d.containersToKeep[serverName] = map[string]struct{}{}
			}
			d.containersToKeep[serverName][desiredName] = struct{}{}
			keep[desiredName] = struct{}{}

			kept, err := d.keepRunningContainer(ctx, sshDocker, desiredName, currentContainers)
			if err != nil {
				return err
			}
			if !kept {
				volumeOwner := replicaPlan.VolumeOwner
				containerLabels := replicaPlan.CurrentLabels
				err = sshDocker.Create(ctx, docker.ContainerSpec{
					Name:        desiredName,
					VolumeOwner: volumeOwner,
					Registry:    d.file.Registry.Server,
					Image:       service.Image,
					Tag:         d.tag,
					Labels:      containerLabels,
					Network:     networkName,
					PublishPort: port,
					Entrypoint:  service.Entrypoint,
					Command:     service.Command,
					Env:         env,
					Volumes:     service.Volumes,
				})
				if err != nil {
					d.removeCreated(ctx, step, sshDocker, created)
					return err
				}
				err = sshDocker.Start(ctx, desiredName)
				if err != nil {
					d.removeCreated(ctx, step, sshDocker, append(created, desiredName))
					return err
				}
				created = append(created, desiredName)
			}

			if service.Caddy == nil {
				continue
			}
			upstream, err := d.waitService(ctx, sshDocker, service, serverName, desiredName, created, step)
			if err != nil {
				return err
			}
			upstreams = append(upstreams, upstream)
		}

		if service.Caddy != nil {
			d.reporter.Step("Switch traffic for %q on %q", name, serverName)
			err = sshCaddy.EnsureRoute(ctx, d.projectID, name, service.Caddy.Domains, upstreams, service.Caddy.LoadBalancing, service.Caddy.Healthcheck)
			if err != nil {
				d.removeCreated(ctx, step, sshDocker, created)
				return err
			}
		}

		for _, existing := range containers {
			_, keepExisting := keep[existing]
			if keepExisting {
				continue
			}
			err = sshDocker.Remove(ctx, existing)
			if err != nil {
				step.Warn("could not remove old service %q: %v", existing, err)
			}
		}
	}

	return nil
}

func (d *deploy) waitService(ctx context.Context, sshDocker docker.Docker, service config.Service, serverName string, containerName string, created []string, step *ui.Step) (string, error) {
	d.reporter.Step("Wait for service %q on %q", containerName, serverName)
	port := service.Caddy.UpstreamPort
	hostPort, published, err := sshDocker.ContainerHostPort(ctx, containerName, port)
	if err != nil {
		d.removeCreated(ctx, step, sshDocker, created)
		return "", err
	}
	if !published {
		d.removeCreated(ctx, step, sshDocker, created)
		return "", fmt.Errorf("service container %q on %q did not publish port %d", containerName, serverName, port)
	}

	path := service.Caddy.Healthcheck.Path
	if path == "" {
		return "127.0.0.1:" + hostPort, nil
	}

	healthPort, err := strconv.Atoi(hostPort)
	if err != nil {
		d.removeCreated(ctx, step, sshDocker, created)
		return "", err
	}
	endpoint := fmt.Sprintf("http://127.0.0.1:%d%s", healthPort, path)
	interval, err := time.ParseDuration(service.Caddy.Healthcheck.Interval)
	if err != nil {
		d.removeCreated(ctx, step, sshDocker, created)
		return "", fmt.Errorf("invalid healthcheck interval %q: %w", service.Caddy.Healthcheck.Interval, err)
	}
	timeout, err := time.ParseDuration(service.Caddy.Healthcheck.Timeout)
	if err != nil {
		d.removeCreated(ctx, step, sshDocker, created)
		return "", fmt.Errorf("invalid healthcheck timeout %q: %w", service.Caddy.Healthcheck.Timeout, err)
	}
	if err = sshDocker.WaitOnHTTP(ctx, endpoint, interval, timeout, 60); err != nil {
		d.removeCreated(ctx, step, sshDocker, created)
		return "", err
	}

	return "127.0.0.1:" + hostPort, nil
}

func (d *deploy) prune(ctx context.Context, serverName string, sshDocker docker.Docker) error {
	step := d.reporter.Step("Prune tracked containers on %q", serverName)
	containers, err := sshDocker.ContainersByLabels(ctx, d.managed.BaseLabels())
	if err != nil {
		return err
	}
	for _, containerName := range containers {
		if shouldKeepContainer(d.containersToKeep, serverName, containerName) {
			continue
		}
		err = sshDocker.Remove(ctx, containerName)
		if err != nil {
			step.Warn("could not remove stale container %q: %v", containerName, err)
		}
	}
	return nil
}

func (d *deploy) pruneRoutes(ctx context.Context, serverName string, sshCaddy caddy.Caddy) error {
	if !serverUsesCaddy(d.file, serverName) {
		return nil
	}

	err := sshCaddy.SyncProjectRoutes(ctx, d.projectID, serverName, d.file)
	if err != nil {
		return fmt.Errorf("remove stale routes on %q: %w", serverName, err)
	}
	return nil
}

func (d *deploy) serviceEnv(service config.Service) (map[string]string, error) {
	env, err := d.readEnvFile(service.EnvFile)
	if err != nil {
		return nil, err
	}
	maps.Copy(env, service.EnvMap)
	for _, key := range service.Secrets {
		value, err := secret.Get(d.file.Secrets.File, key)
		if err != nil {
			return nil, err
		}
		env[key] = value
	}
	return env, nil
}

func (d *deploy) accessoryEnv(accessory config.Accessory) (map[string]string, error) {
	env, err := d.readEnvFile(accessory.EnvFile)
	if err != nil {
		return nil, err
	}
	maps.Copy(env, accessory.Env)
	for _, key := range accessory.Secrets {
		value, err := secret.Get(d.file.Secrets.File, key)
		if err != nil {
			return nil, err
		}
		env[key] = value
	}
	return env, nil
}

func (d *deploy) readEnvFile(path string) (map[string]string, error) {
	if path == "" {
		return map[string]string{}, nil
	}
	if !strings.HasPrefix(path, "/") && d.file.BaseDir != "" {
		path = d.file.BaseDir + "/" + path
	}
	values, err := godotenv.Read(path)
	if err != nil {
		return nil, err
	}
	return values, nil
}

func (d *deploy) keepRunningContainer(ctx context.Context, sshDocker docker.Docker, name string, existing []string) (bool, error) {
	if !slices.Contains(existing, name) {
		return false, nil
	}
	running, err := sshDocker.Running(ctx, name)
	if err != nil {
		return false, err
	}
	if running {
		return true, nil
	}
	err = sshDocker.Remove(ctx, name)
	if err != nil {
		return false, err
	}
	return false, nil
}

func (d *deploy) removeCreated(ctx context.Context, step *ui.Step, sshDocker docker.Docker, names []string) {
	for _, name := range names {
		err := sshDocker.Remove(ctx, name)
		if err != nil {
			step.Warn("could not remove container %q: %v", name, err)
		}
	}
}

func shouldKeepContainer(containersToKeep map[string]map[string]struct{}, serverName string, containerName string) bool {
	containers := containersToKeep[serverName]
	if containers == nil {
		return false
	}
	_, ok := containers[containerName]
	return ok
}

func serverUsesCaddy(file config.File, serverName string) bool {
	for _, service := range file.Services {
		if service.Caddy == nil {
			continue
		}
		if slices.Contains(service.Servers, serverName) {
			return true
		}
	}
	return false
}
