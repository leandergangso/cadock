package engine

import (
	"context"

	"github.com/leandergangso/cadock/internal/plan"
)

// BootstrapVPS prepares hosts for Cadock deployments.
func BootstrapVPS(ctx context.Context, filePath string, reporter plan.Reporter) error {
	//var file deploy.File

	p := plan.New("Bootstrap VPS hosts")

	p.Add(plan.Step("read-deploy", "Read deploy.yaml", func(ctx plan.Context) error {
		//loaded, err := deploy.Load(filePath)
		//if err != nil {
		//	return err
		//}

		//file = loaded
		return nil
	}))

	executor := plan.NewExecutor(reporter)
	_, err := executor.Execute(ctx, p)
	return err
}
