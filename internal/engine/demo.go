package engine

import (
	"context"
	"errors"
	"time"

	"github.com/leandergangso/cadock/internal/plan"
)

// DemoPlan runs a fake deploy plan for visual testing.
func DemoPlan(ctx context.Context, failAt string, warn bool, reporter plan.Reporter) error {
	p := plan.New("Demo deployment plan")

	steps := []struct {
		id   string
		name string
	}{
		{id: "read-deploy", name: "Read deploy.yaml"},
		{id: "build-image", name: "Build image"},
		{id: "push-image", name: "Push image"},
		{id: "pull-image", name: "Pull image on services"},
		{id: "start-container", name: "Start green container"},
		{id: "healthcheck", name: "Healthcheck"},
		{id: "switch-caddy", name: "Switch Caddy upstream"},
		{id: "drain", name: "Drain old container"},
	}

	for _, item := range steps {
		id := item.id
		name := item.name

		p.Add(plan.Step(id, name,
			func(ctx plan.Context) error {
				ctx.Output("running " + id)
				time.Sleep(time.Millisecond * 500)

				if warn && id == "healthcheck" {
					ctx.Warn("healthcheck took longer than expected")
				}

				if failAt == id {
					ctx.Output("simulated failure output line 1")
					ctx.Output("simulated failure output line 2")
					return errors.New("simulated failure")
				}

				return nil
			},
			plan.WithRollback(func(ctx plan.Context) error {
				ctx.Output("undo " + id)
				time.Sleep(100 * time.Millisecond)
				return nil
			}),
		))
	}

	p.Add(plan.Step("skip", "Skip me", func(ctx plan.Context) error { return nil }, plan.WithCondition(func(ctx context.Context) (bool, string, error) {
		return false, "not needed", nil
	})))

	executor := plan.NewExecutor(reporter)
	_, err := executor.Execute(ctx, p)
	return err
}
