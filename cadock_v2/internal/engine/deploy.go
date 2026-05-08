package engine

import (
	"context"
	"fmt"

	"github.com/leandergangso/cadock/internal/caddy"
	"github.com/leandergangso/cadock/internal/deploy"
	"github.com/leandergangso/cadock/internal/docker"
	"github.com/leandergangso/cadock/internal/git"
	"github.com/leandergangso/cadock/internal/plan"
	"github.com/leandergangso/cadock/internal/run"
)

// Deploy builds, pushes, and deploys services.
// The current implementation is intentionally readable and conservative; refine step internals as the schema settles.
func (engine Engine) Deploy(ctx context.Context, flags DeployFlags) error {
	file, err := deploy.Load(flags.File)
	if err != nil {
		return err
	}

	err = file.Validate()
	if err != nil {
		return err
	}

	tag := flags.Tag
	if tag == "" {
		gitClient := git.New()
		tag, err = gitClient.ShortSHA(ctx)
		if err != nil {
			return err
		}

		if !flags.Dirty {
			dirty, err := gitClient.IsDirty(ctx)
			if err != nil {
				return err
			}

			if dirty {
				return fmt.Errorf("git working tree is dirty; use --dirty to deploy anyway")
			}
		}
	}

	p := plan.New("Deploy services")
	localDocker := docker.New(run.Local{})

	for serviceName, service := range file.Services {
		if flags.Service != "" && flags.Service != serviceName {
			continue
		}

		image := file.ResolveImage(service.Image, tag)

		if !flags.NoBuild && service.Build.Context != "" {
			build := service.Build
			p.Add(plan.NewStep("build-"+serviceName, "Build "+serviceName, func(ctx context.Context, exec *plan.Execution) error {
				return localDocker.Build(ctx, image, build.Context, build.Dockerfile)
			}))
		}

		if !flags.NoPush {
			p.Add(plan.NewStep("push-"+serviceName, "Push "+serviceName, func(ctx context.Context, exec *plan.Execution) error {
				return localDocker.Push(ctx, image)
			}))
		}

		for _, groupName := range service.Hosts {
			if flags.Group != "" && flags.Group != groupName {
				continue
			}

			server := file.Servers[groupName]
			for _, hostName := range server.Hosts {
				if flags.Host != "" && flags.Host != hostName {
					continue
				}

				host := run.Host{Name: hostName, Host: hostName, User: server.User, Port: server.Port}
				runner := run.SSH{Host: host}
				remoteDocker := docker.New(runner)
				remoteCaddy := caddy.New(runner)
				network := docker.NetworkName(file.Name)
				container := docker.ContainerName(file.Name, serviceName, "green")
				upstream := container
				if service.Port > 0 {
					upstream = fmt.Sprintf("%s:%d", container, service.Port)
				}

				p.Add(plan.NewStep("pull-"+serviceName+"-"+hostName, "Pull "+serviceName+" on "+hostName, func(ctx context.Context, exec *plan.Execution) error {
					return remoteDocker.Pull(ctx, image)
				}))

				p.Add(plan.NewStep("network-"+serviceName+"-"+hostName, "Ensure network on "+hostName, func(ctx context.Context, exec *plan.Execution) error {
					return remoteDocker.EnsureNetwork(ctx, network)
				}))

				p.Add(plan.NewStep("container-"+serviceName+"-"+hostName, "Start "+serviceName+" on "+hostName, func(ctx context.Context, exec *plan.Execution) error {
					spec := docker.ContainerSpec{
						Name:       container,
						Image:      image,
						Network:    network,
						Volumes:    service.Volumes,
						Entrypoint: service.Entrypoint,
						Command:    service.Command,
						Labels: map[string]string{
							"cadock.managed": "true",
							"cadock.project": file.Name,
							"cadock.service": serviceName,
						},
					}

					return remoteDocker.RunContainer(ctx, spec)
				}, plan.WithCleanup(func(ctx context.Context, exec *plan.Execution) error {
					return remoteDocker.Remove(ctx, container)
				})))

				if len(service.Caddy.Domains) > 0 {
					p.Add(plan.NewStep("caddy-route-"+serviceName+"-"+hostName, "Ensure Caddy route for "+serviceName, func(ctx context.Context, exec *plan.Execution) error {
						spec := caddy.RouteSpec{Project: file.Name, Service: serviceName, Domains: service.Caddy.Domains, Upstream: upstream}
						return remoteCaddy.EnsureRoute(ctx, spec)
					}))

					p.Add(plan.NewStep("caddy-switch-"+serviceName+"-"+hostName, "Switch Caddy upstream for "+serviceName, func(ctx context.Context, exec *plan.Execution) error {
						return remoteCaddy.PatchUpstream(ctx, file.Name, serviceName, upstream)
					}))
				}
			}
		}
	}

	return engine.execute(ctx, p)
}
