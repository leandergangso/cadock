package engine

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/leandergangso/cadock/internal/caddy"
	"github.com/leandergangso/cadock/internal/deploy"
	"github.com/leandergangso/cadock/internal/docker"
	"github.com/leandergangso/cadock/internal/git"
	"github.com/leandergangso/cadock/internal/plan"
	"github.com/leandergangso/cadock/internal/remote"
	"github.com/leandergangso/cadock/internal/secret"
)

// DeployPlan builds the full release plan for one or all services.
func (e *Engine) DeployPlan(ctx context.Context, input DeployInput) (plan.Plan, error) {
	tag := input.Tag
	if tag == "" {
		sha, err := git.ShortSHA(ctx)
		if err != nil {
			return plan.Plan{}, err
		}

		tag = sha
	}

	if !input.Dirty {
		dirty, err := git.IsDirty(ctx)
		if err != nil {
			return plan.Plan{}, err
		}

		if dirty {
			return plan.Plan{}, fmt.Errorf("git working tree is dirty; use --dirty to deploy anyway")
		}
	}

	p := plan.New("Deploy " + input.File.Name)
	localDocker := docker.New(remote.NewLocalRunner())

	for serviceName, service := range input.File.Services {
		if input.Service != "" && input.Service != serviceName {
			continue
		}

		image := deploy.ResolveImage(input.File.Registry, service.Image, tag)

		if service.Build.Enabled && !input.NoBuild && !input.NoPush {
			build := service.Build
			p.Add(plan.NewStep("build-"+serviceName, "Build image "+serviceName, func(ctx context.Context, exec *plan.Execution) error {
				return localDocker.Build(ctx, image, build.Context, build.Dockerfile, false)
			}))
		}

		if !input.NoPush {
			p.Add(plan.NewStep("push-"+serviceName, "Push image "+serviceName, func(ctx context.Context, exec *plan.Execution) error {
				return localDocker.Push(ctx, image)
			}))
		}

		hosts, err := SelectHosts(input.File, service.Hosts, input.Host, input.Group)
		if err != nil {
			return plan.Plan{}, err
		}

		for _, host := range hosts {
			e.addServiceHostSteps(&p, input, serviceName, service, host, image)
		}
	}

	if len(p.Steps) == 0 {
		return plan.Plan{}, fmt.Errorf("no services matched deploy request")
	}

	return p, nil
}

func (e *Engine) addServiceHostSteps(p *plan.Plan, input DeployInput, serviceName string, service deploy.Service, host remote.Host, image string) {
	runner := remote.NewSSHRunner(host)
	dockerClient := docker.New(runner)
	caddyClient := caddy.New(runner)

	network := deploy.NetworkName(input.File.Name)
	activeKey := serviceName + ":" + host.String() + ":active-upstreams"
	newContainersKey := serviceName + ":" + host.String() + ":new-containers"

	p.Add(plan.NewStep("login-"+serviceName+"-"+host.Name, "Docker login on "+host.String(), func(ctx context.Context, exec *plan.Execution) error {
		return dockerClient.Login(ctx, input.File.Registry.Server, input.File.Registry.Username, input.RegistryPass)
	}, plan.WithOptional()))

	p.Add(plan.NewStep("pull-"+serviceName+"-"+host.Name, "Pull image on "+host.String(), func(ctx context.Context, exec *plan.Execution) error {
		return dockerClient.Pull(ctx, image)
	}))

	p.Add(plan.NewStep("network-"+serviceName+"-"+host.Name, "Ensure network on "+host.String(), func(ctx context.Context, exec *plan.Execution) error {
		return dockerClient.EnsureNetwork(ctx, network)
	}))

	p.Add(plan.NewStep("read-caddy-"+serviceName+"-"+host.Name, "Read active upstream on "+host.String(), func(ctx context.Context, exec *plan.Execution) error {
		if len(service.Caddy.Domains) == 0 {
			exec.Set(activeKey, []string{})
			return nil
		}

		upstreams, err := caddyClient.GetUpstreams(ctx, deploy.ProxyID(input.File.Name, serviceName))
		if err != nil {
			exec.Set(activeKey, []string{})
			return nil
		}

		exec.Set(activeKey, upstreams)
		return nil
	}, plan.WithOptional()))

	p.Add(plan.NewStep("create-"+serviceName+"-"+host.Name, "Create new containers on "+host.String(), func(ctx context.Context, exec *plan.Execution) error {
		active, _ := plan.Value[[]string](exec, activeKey)
		slot := inactiveSlot(active)
		containers := make([]string, 0, service.Replicas)

		env, err := secret.BuildRuntimeEnv(service.EnvFile, service.Env, service.Secrets, input.Secrets)
		if err != nil {
			return err
		}

		for replica := 1; replica <= service.Replicas; replica++ {
			name := deploy.ContainerName(input.File.Name, serviceName, slot, replica)
			containers = append(containers, name)

			removeErr := dockerClient.RemoveContainer(ctx, name)
			if removeErr != nil {
				return removeErr
			}

			spec := docker.ContainerSpec{
				Name:       name,
				Image:      image,
				Network:    network,
				Entrypoint: service.Entrypoint,
				Command:    service.Command,
				Labels:     docker.Labels(input.File.Name, "service", serviceName, slot),
				Volumes:    service.Volumes,
				Env:        env,
			}

			err = dockerClient.CreateContainer(ctx, spec)
			if err != nil {
				return err
			}

			err = dockerClient.StartContainer(ctx, name)
			if err != nil {
				return err
			}
		}

		exec.Set(newContainersKey, containers)
		return nil
	}, plan.WithCleanup(func(ctx context.Context, exec *plan.Execution) error {
		containers, ok := plan.Value[[]string](exec, newContainersKey)
		if !ok {
			return nil
		}

		for _, name := range containers {
			err := dockerClient.RemoveContainer(ctx, name)
			if err != nil {
				return err
			}
		}

		return nil
	})))

	if !input.SkipHealthcheck {
		p.Add(plan.NewStep("health-"+serviceName+"-"+host.Name, "Healthcheck on "+host.String(), func(ctx context.Context, exec *plan.Execution) error {
			containers, ok := plan.Value[[]string](exec, newContainersKey)
			if !ok {
				return fmt.Errorf("new containers were not recorded")
			}

			for _, name := range containers {
				err := waitRunning(ctx, dockerClient, name, service.Healthcheck.Timeout)
				if err != nil {
					return err
				}
			}

			return nil
		}))
	}

	if len(service.Caddy.Domains) > 0 {
		p.Add(plan.NewStep("ensure-caddy-"+serviceName+"-"+host.Name, "Ensure Caddy route on "+host.String(), func(ctx context.Context, exec *plan.Execution) error {
			containers, ok := plan.Value[[]string](exec, newContainersKey)
			if !ok {
				return fmt.Errorf("new containers were not recorded")
			}

			upstreams := containerUpstreams(containers, service.Port)
			spec := caddy.RouteSpec{
				RouteID:   deploy.RouteID(input.File.Name, serviceName),
				ProxyID:   deploy.ProxyID(input.File.Name, serviceName),
				Domains:   service.Caddy.Domains,
				Upstreams: upstreams,
				Headers:   service.Caddy.Headers.Response,
			}

			return caddyClient.EnsureRoute(ctx, spec)
		}))

		p.Add(plan.NewStep("switch-caddy-"+serviceName+"-"+host.Name, "Switch Caddy upstream on "+host.String(), func(ctx context.Context, exec *plan.Execution) error {
			containers, ok := plan.Value[[]string](exec, newContainersKey)
			if !ok {
				return fmt.Errorf("new containers were not recorded")
			}

			return caddyClient.PatchUpstreams(ctx, deploy.ProxyID(input.File.Name, serviceName), containerUpstreams(containers, service.Port))
		}, plan.WithRollback(func(ctx context.Context, exec *plan.Execution) error {
			active, _ := plan.Value[[]string](exec, activeKey)
			if len(active) == 0 {
				return nil
			}

			return caddyClient.PatchUpstreams(ctx, deploy.ProxyID(input.File.Name, serviceName), active)
		})))
	}

	p.Add(plan.NewStep("drain-"+serviceName+"-"+host.Name, "Drain old containers on "+host.String(), func(ctx context.Context, exec *plan.Execution) error {
		drain, err := time.ParseDuration(input.File.Deploy.DrainTimeout)
		if err != nil {
			return err
		}

		time.Sleep(drain)
		return nil
	}))
}

func inactiveSlot(upstreams []string) string {
	joined := strings.Join(upstreams, " ")
	if strings.Contains(joined, "-blue-") {
		return "green"
	}

	return "blue"
}

func containerUpstreams(containers []string, port int) []string {
	upstreams := make([]string, 0, len(containers))

	for _, container := range containers {
		upstreams = append(upstreams, fmt.Sprintf("%s:%d", container, port))
	}

	return upstreams
}

func waitRunning(ctx context.Context, client *docker.Client, name string, timeoutText string) error {
	timeout := 30 * time.Second
	if timeoutText != "" {
		parsed, err := time.ParseDuration(timeoutText)
		if err == nil {
			timeout = parsed
		}
	}

	deadline := time.Now().Add(timeout)

	for {
		running, err := client.InspectRunning(ctx, name)
		if err == nil && running {
			return nil
		}

		if time.Now().After(deadline) {
			return fmt.Errorf("container %s did not become running within %s", name, timeout)
		}

		time.Sleep(1 * time.Second)
	}
}
