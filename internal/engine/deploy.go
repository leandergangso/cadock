package engine

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/leandergangso/cadock/internal/deploy"
	"github.com/leandergangso/cadock/internal/docker"
	"github.com/leandergangso/cadock/internal/git"
	"github.com/leandergangso/cadock/internal/plan"
	"github.com/leandergangso/cadock/internal/run"
)

// Deploy builds, pushes, and deploys services from a deploy file.
func Deploy(
	ctx context.Context,
	filePath string,
	serviceName string,
	tag string,
	dirty bool,
	noBuild bool,
	noPush bool,
	hostLimit string,
	groupLimit string,
	skipHealthcheck bool,
	verbose bool,
	reporter plan.Reporter,
) error {
	var file deploy.File
	var resolvedTag string
	var selected map[string]deploy.Service

	var localExec run.Local
	localDocker := docker.New(localExec)
	gitClient := git.New()

	deployPlan := plan.New("Deploy")

	deployPlan.Add(plan.Step("check-vps", "Check VPS health", func(ctx plan.Context) error {
		// TODO: check if vps is bootstrapped, if not ask user to do so
		// bootstrapPlan := plan.New("Bootstrap VPS")
		// bootstrapPlan := BootstrapVPS(...)
		return nil
	}))

	deployPlan.Add(plan.Step("read-deploy", "Read deploy.yaml", func(ctx plan.Context) error {
		loaded, err := deploy.Load(filePath)
		if err != nil {
			return err
		}
		file = loaded
		ctx.Output("loaded " + filePath)
		return nil
	}))

	deployPlan.Add(plan.Step("check-git", "Check git state", func(ctx plan.Context) error {
		if dirty {
			ctx.Warn("deploying dirty working tree")
			return nil
		}
		return gitClient.RequireClean(ctx.Context)
	}))

	deployPlan.Add(plan.Step("resolve-tag", "Resolve image tag", func(ctx plan.Context) error {
		if tag != "" {
			resolvedTag = tag
			ctx.Output("using explicit tag " + resolvedTag)
			return nil
		}

		sha, err := gitClient.ShortSHA(ctx.Context)
		if err != nil {
			return err
		}

		resolvedTag = sha
		ctx.Output("using git tag " + resolvedTag)
		return nil
	}))

	deployPlan.Add(plan.Step("select-services", "Select services", func(ctx plan.Context) error {
		selected = map[string]deploy.Service{}

		if serviceName != "" {
			service, ok := file.Services[serviceName]
			if !ok {
				return fmt.Errorf("service %q not found", serviceName)
			}

			selected[serviceName] = service
			return nil
		}

		maps.Copy(selected, file.Services)

		return nil
	}))

	deployPlan.Add(plan.Step("build-images", "Build images", func(ctx plan.Context) error {
		for name, service := range selected {
			if service.Build == nil {
				ctx.Output("skip " + name + ": no build config")
				continue
			}

			image := deploy.ResolveImage(file.Registry, service.Image, resolvedTag)
			spec := docker.BuildSpec{
				Image:      image,
				Context:    service.Build.Context,
				Dockerfile: service.Build.Dockerfile,
			}

			err := localDocker.Build(ctx.Context, spec, run.WithOutput(ctx.Output), run.WithErrorOutput(ctx.Output))
			if err != nil {
				return err
			}
		}

		return nil
	}, plan.WithCondition(func(ctx context.Context) (bool, string, error) {
		return !noBuild, "--no-build", nil
	})))

	deployPlan.Add(plan.Step("push-images", "Push images", func(ctx plan.Context) error {
		for _, service := range selected {
			image := deploy.ResolveImage(file.Registry, service.Image, resolvedTag)
			err := localDocker.Push(ctx.Context, image, run.WithOutput(ctx.Output), run.WithErrorOutput(ctx.Output))
			if err != nil {
				return err
			}
		}

		return nil
	}, plan.WithCondition(func(ctx context.Context) (bool, string, error) {
		return !noPush, "--no-push", nil
	})))

	deployPlan.Add(plan.Step("deploy-remote", "Deploy on VPS hosts", func(ctx plan.Context) error {
		if len(selected) == 0 {
			return errors.New("no services selected")
		}

		for name, service := range selected {
			image := deploy.ResolveImage(file.Registry, service.Image, resolvedTag)
			err := deployServicePlaceholder(ctx, file, name, service, image, hostLimit, groupLimit, skipHealthcheck)
			if err != nil {
				return err
			}
		}

		return nil
	}, plan.WithTimeout(30*time.Minute)))

	executor := plan.NewExecutor(reporter)
	_, err := executor.Execute(ctx, deployPlan)
	return err
}

func deployServicePlaceholder(ctx plan.Context, file deploy.File, name string, service deploy.Service, image string, hostLimit string, groupLimit string, skipHealthcheck bool) error {
	for _, groupName := range service.Hosts {
		if groupLimit != "" && groupName != groupLimit {
			continue
		}

		group := file.Servers[groupName]
		for _, hostName := range group.Hosts {
			if hostLimit != "" && hostName != hostLimit {
				continue
			}

			//runner := run.SSH{Host: run.Host{Name: hostName, Host: hostName, User: group.User, Port: group.Port}}
			runner := run.SSH{
				Host: hostLimit,
				Port: group.Port,
			}
			remoteDocker := docker.New(runner)

			ctx.Output("deploy " + name + " to " + hostName)

			err := remoteDocker.Pull(ctx.Context, image, run.WithOutput(ctx.Output), run.WithErrorOutput(ctx.Output))
			if err != nil {
				return err
			}

			if service.Caddy != nil {
				ctx.Output("caddy route would be updated for " + name)
			}

			if service.Healthcheck != nil && !skipHealthcheck {
				ctx.Output("healthcheck " + service.Healthcheck.Path)
			}
		}
	}
	return nil
}
