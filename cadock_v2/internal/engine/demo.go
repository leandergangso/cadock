package engine

import (
	"context"
	"fmt"
	"time"

	"github.com/leandergangso/cadock/internal/plan"
)

// DemoPlan runs a fake deploy-like plan so UI behavior can be reviewed safely.
func (engine Engine) DemoPlan(ctx context.Context, flags DemoPlanFlags) error {
	p := plan.New("Demo deployment plan")

	//p.Add(plan.NewStep("test-stdout", "Docker images",
	//	func(ctx context.Context, exe *plan.Execution) error {
	//	_, err := run.Local{Shell: "bash"}.Run(ctx, "docker build -t alpine:latest .",
	//			run.WithOutput(func(line string) {
	//				exe.Output(ctx, line)
	//			}),
	//		)
	//		return err
	//	},
	//))
	p.Add(demoStep("read-config", "Read deploy.yaml", flags, false))
	p.Add(demoStep("build-image", "Build image", flags, flags.Warn))
	p.Add(demoStep("push-image", "Push image", flags, false))
	p.Add(demoStep("pull-image", "Pull image on services", flags, false))
	p.Add(plan.NewStep("start-container", "Start green container", func(ctx context.Context, exec *plan.Execution) error {
		exec.Output(ctx, "creating container cadock-myapp-api-green")
		time.Sleep(200 * time.Millisecond)
		return failIf(flags, "start-container")
	}, plan.WithCleanup(func(ctx context.Context, exec *plan.Execution) error {
		exec.Output(ctx, "removing cadock-myapp-api-green")
		time.Sleep(100 * time.Millisecond)
		return nil
	})))
	p.Add(demoStep("healthcheck", "Healthcheck", flags, false))
	p.Add(plan.NewStep("switch-caddy", "Switch Caddy upstream", func(ctx context.Context, exec *plan.Execution) error {
		exec.Output(ctx, "PATCH /id/cadock-myapp-api-proxy/upstreams")
		time.Sleep(200 * time.Millisecond)
		return failIf(flags, "switch-caddy")
	}, plan.WithRollback(func(ctx context.Context, exec *plan.Execution) error {
		exec.Output(ctx, "restoring previous upstream")
		time.Sleep(100 * time.Millisecond)
		return nil
	})))
	p.Add(demoStep("drain", "Drain old container", flags, false))
	p.Add(demoStep("cleanup", "Cleanup old containers", flags, false))

	return engine.execute(ctx, p)
}

func demoStep(id string, name string, flags DemoPlanFlags, warn bool) plan.Step {
	return plan.NewStep(id, name, func(ctx context.Context, exec *plan.Execution) error {
		exec.Outputf(ctx, "running %s", id)
		time.Sleep(150 * time.Millisecond)

		if warn {
			exec.Warn(ctx, "demo warning: this is persisted in the summary")
		}

		return failIf(flags, id)
	})
}

func failIf(flags DemoPlanFlags, id string) error {
	if flags.FailAt == id {
		return fmt.Errorf("demo failure at %s", id)
	}

	return nil
}
