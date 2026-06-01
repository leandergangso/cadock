package workflow

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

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

	projectID, err := config.GetProjectIdentity()
	if err != nil {
		return reporter.Failed(err)
	}

	deploy := &deploy{
		reporter:   reporter,
		file:       file,
		projectID:  projectID,
		tag:        tag,
		allowDirty: allowDirty,
		pushLatest: pushLatest,
		isDirty:    false,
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
	allowDirty bool
	pushLatest bool
	tag        string

	isDirty bool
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
		sshRunner := run.NewSSH(server.Host, server.User, server.Port, d.reporter.Output())
		if err := d.deployServer(ctx, serverName, server, sshRunner); err != nil {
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

func (d *deploy) deployServer(ctx context.Context, serverName string, server config.Server, sshRunner run.Runner) error {
	sshDocker := docker.New(sshRunner)
	sshCaddy := caddy.New(sshRunner)

	if err := d.prepareServer(ctx, serverName, server, sshRunner, sshDocker, sshCaddy); err != nil {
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

func (d *deploy) prepareServer(ctx context.Context, serverName string, server config.Server, sshRunner run.Runner, sshDocker docker.Docker, sshCaddy caddy.Caddy) error {
	step := d.reporter.Step("Check deploy user on %q", serverName)
	result, err := sshRunner.Run(ctx, "check deploy user", "id -u")
	if err == nil && result.StdoutText() == "0" {
		step.Warn("server %q is using root; consider running cadock bootstrap with --user to create a deploy-ready user", serverName)
	}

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
		d.reporter.Step("Deploy accessory %q on %q", name, serverName)
		env, err := d.accessoryEnv(accessory)
		if err != nil {
			return err
		}
		d.reporter.Step("Prepare accessory %q on %q", name, serverName)
		err = sshDocker.EnsureAccessory(ctx, d.projectID, name, accessory, env)
		if err != nil {
			return err
		}
	}

	return nil
}

func (d *deploy) deployServices(ctx context.Context, serverName string, sshDocker docker.Docker, sshCaddy caddy.Caddy) error {
	for name, service := range d.file.Services {
		if !slices.Contains(service.Servers, serverName) {
			continue
		}

		d.reporter.Step("Deploy service %q on %q", name, serverName)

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

		upstreamPort := 0
		if service.Caddy != nil {
			upstreamPort = service.Caddy.UpstreamPort
		}
		d.reporter.Step("Prepare service %q on %q", name, serverName)
		upstreams, err := sshDocker.EnsureService(ctx, d.projectID, name, service, d.file.Registry.Server, d.tag, upstreamPort, env)
		if err != nil {
			return err
		}

		if service.Caddy == nil {
			continue
		}
		d.reporter.Step("Switch traffic for %q on %q", name, serverName)
		err = sshCaddy.EnsureRoute(ctx, d.projectID, name, service.Caddy.Domains, upstreams, service.Caddy.LoadBalancing, service.Caddy.Healthcheck)
		if err != nil {
			return err
		}
	}

	return nil
}

func (d *deploy) prune(ctx context.Context, serverName string, sshDocker docker.Docker) error {
	step := d.reporter.Step("Prune tracked containers on %q", serverName)
	containers, err := sshDocker.ProjectContainers(ctx, d.projectID)
	if err != nil {
		return err
	}
	for _, containerName := range containers {
		keep := false
		for name, service := range d.file.Services {
			if !slices.Contains(service.Servers, serverName) {
				continue
			}
			if strings.HasPrefix(containerName, "cadock-"+d.projectID+"-service-"+name+"-") {
				keep = true
				break
			}
		}
		if !keep {
			for name, accessory := range d.file.Accessories {
				if !slices.Contains(accessory.Servers, serverName) {
					continue
				}
				if strings.HasPrefix(containerName, "cadock-"+d.projectID+"-accessory-"+name) {
					keep = true
					break
				}
			}
		}
		if keep {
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
	env, err := d.file.ReadEnvFile(service.EnvFile)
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
	env, err := d.file.ReadEnvFile(accessory.EnvFile)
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
