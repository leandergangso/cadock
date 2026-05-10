package engine

import (
	"context"
	"fmt"

	"github.com/leandergangso/cadock/internal/deploy"
	"github.com/leandergangso/cadock/internal/docker"
	"github.com/leandergangso/cadock/internal/git"
	"github.com/leandergangso/cadock/internal/plan"
	"github.com/leandergangso/cadock/internal/run"
)

func Deploy(
	ctx context.Context,
	reporter plan.Reporter,
	filePath string,
	serviceName string,
	verbose bool,
) error {
	var deployFile deploy.File
	var localExec run.Local
	localDocker := docker.New(localExec)
	gitClient := git.New()

	p := plan.New("Deploy")

	p.Add(plan.Step("check-git", "Check GIT state", func(ctx plan.Context) error {
		isDirty, err := gitClient.IsDirty(ctx.Context())
		if err != nil {
			return err
		}
		if isDirty {
			return fmt.Errorf("git is in a dirty state, stash or commit changes")
		}
		return nil
	}, plan.WithCondition(func(ctx context.Context) (bool, string, error) {
		return false, "allow dirty", nil // FIX:
	})))

	p.Add(plan.Step("check-vps", "Check VPS state", func(ctx plan.Context) error {
		// TODO: check if vps is bootstrapped, if not ask user to do so
		// bootstrapPlan := BootstrapVPS(...)
		return nil
	}, plan.WithCondition(func(ctx context.Context) (bool, string, error) {
		return false, "not implemented", nil
	})))

	p.Add(plan.Step("load-config", "Load deploy.yaml", func(ctx plan.Context) error {
		loaded, err := deploy.Load(filePath)
		if err != nil {
			return err
		}
		deployFile = loaded
		ctx.Output("loaded " + filePath)
		return deployFile.Validate()
	}))

	p.Add(plan.Step("build-images", "Build images", func(ctx plan.Context) error {
		for name, service := range deployFile.Services {
			if service.Build == nil {
				ctx.Output("skip " + name + ": no build config")
				continue
			}
			image := deploy.ResolveImage(deployFile.Registry, service.Image, "") // FIX:
			spec := docker.BuildSpec{
				Image:      image,
				Context:    service.Build.Context,
				Dockerfile: service.Build.Dockerfile,
			}
			err := localDocker.Build(ctx.Context(), spec, run.WithOutput(ctx.Output), run.WithErrorOutput(ctx.Output))
			if err != nil {
				return err
			}
		}
		return nil
	}))

	//deployPlan.Add(plan.Step("push-images", "Push images", func(ctx plan.Context) error {
	//	for _, service := range selected {
	//		image := deploy.ResolveImage(file.Registry, service.Image, resolvedTag)
	//		err := localDocker.Push(ctx.Context, image, run.WithOutput(ctx.Output), run.WithErrorOutput(ctx.Output))
	//		if err != nil {
	//			return err
	//		}
	//	}
	//	return nil
	//}, plan.WithCondition(func(ctx context.Context) (bool, string, error) {
	//	return !noPush, "--no-push", nil
	//})))

	//deployPlan.Add(plan.Step("deploy-remote", "Deploy on VPS hosts", func(ctx plan.Context) error {
	//	if len(selected) == 0 {
	//		return errors.New("no services selected")
	//	}
	//	for name, service := range selected {
	//		image := deploy.ResolveImage(file.Registry, service.Image, resolvedTag)
	//		err := deployServicePlaceholder(ctx, file, name, service, image, hostLimit, groupLimit, skipHealthcheck)
	//		if err != nil {
	//			return err
	//		}
	//	}
	//	return nil
	//}, plan.WithTimeout(30*time.Minute)))

	executor := plan.NewExecutor(reporter)
	_, err := executor.Execute(ctx, p)
	return err
}
