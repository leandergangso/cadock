package workflow

import (
	"context"
	"fmt"

	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/git"
	"github.com/leandergangso/cadock/internal/run"
	"github.com/leandergangso/cadock/internal/system"
	"github.com/leandergangso/cadock/internal/ui"
)

func loadDeployFile(ctx context.Context, reporter *ui.Reporter, configPath string) (config.File, error) {
	var configFile config.File
	step := reporter.Step("Load deploy.yaml")
	loaded, err := config.Load(configPath)
	if err != nil {
		return configFile, step.Failed(err)
	}
	configFile = loaded
	step.Info("loaded %s", configPath)
	err = configFile.Validate()
	if err != nil {
		return configFile, step.Failed(err)
	}
	step.Success()
	return configFile, nil
}

func checkSystemDependencies(ctx context.Context, reporter *ui.Reporter, sys system.System) error {
	step := reporter.Step("Check system dependencies")
	err := sys.Require(ctx, []string{"git", "ssh", "docker"}, run.WithOutput(step.Output))
	if err != nil {
		return step.Failed(err)
	}
	step.Success()
	return nil
}

func checkGitState(ctx context.Context, reporter *ui.Reporter, gitClient git.Git) error {
	step := reporter.Step("Check GIT state")
	isDirty, err := gitClient.IsDirty(ctx)
	if err != nil {
		return step.Failed(err)
	}
	if isDirty {
		return step.Failed(fmt.Errorf("git is in a dirty state, stash or commit changes"))
	}
	step.Success()
	return nil
}
