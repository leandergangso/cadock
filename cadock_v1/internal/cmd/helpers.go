package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/leandergangso/cadock/internal/deploy"
	"github.com/leandergangso/cadock/internal/engine"
	"github.com/leandergangso/cadock/internal/plan"
	"github.com/leandergangso/cadock/internal/secret"
	"github.com/leandergangso/cadock/internal/ui"
)

func loadDeployFile(app *App) (deploy.File, error) {
	return deploy.Load(app.File)
}

func newReporter(app *App) plan.Reporter {
	return ui.NewPlanReporter(
		ui.WithVerbose(app.Verbose),
		ui.WithNoColor(app.NoColor),
	)
}

func runPlan(ctx context.Context, app *App, p plan.Plan) error {
	reporter := newReporter(app)
	executor := plan.NewExecutor(plan.WithReporter(reporter))
	_, err := executor.Execute(ctx, p)
	return err
}

func runPlans(ctx context.Context, app *App, plans []plan.Plan) error {
	for _, p := range plans {
		err := runPlan(ctx, app, p)
		if err != nil {
			return err
		}
	}

	return nil
}

func loadSecrets(file deploy.File) (map[string]string, error) {
	if file.Secrets.File == "" {
		return map[string]string{}, nil
	}

	return secret.LoadAgeDotenv(file.Secrets.File, "")
}

func loadEngine(app *App) *engine.Engine {
	return engine.New(newReporter(app))
}

func ensureFileDoesNotExist(path string, force bool) error {
	_, err := os.Stat(path)
	if err == nil && !force {
		return fmt.Errorf("%s already exists; use --force to overwrite", path)
	}

	if err != nil && !os.IsNotExist(err) {
		return err
	}

	return nil
}
