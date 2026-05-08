# Plan package

example usage

```go
p := plan.New("Deploy api to services",
	plan.NewStep("pull-image", "Pull image", func(ctx context.Context, exec *plan.Execution) error {
		return docker.Pull(ctx, image)
	}),

	plan.NewStep("start-container", "Start green container", func(ctx context.Context, exec *plan.Execution) error {
		container, err := docker.Start(ctx, spec)
		if err != nil {
			return err
		}

		exec.Set("new_container", container.Name)
		return nil
	}, plan.WithCleanup(func(ctx context.Context, exec *plan.Execution) error {
		name, ok := exec.String("new_container")
		if !ok {
			return nil
		}

		return docker.Remove(ctx, name)
	})),

	plan.NewStep("switch-caddy", "Switch Caddy upstream", func(ctx context.Context, exec *plan.Execution) error {
		return caddy.PatchUpstream(ctx, proxyID, newUpstream)
	}, plan.WithRollback(func(ctx context.Context, exec *plan.Execution) error {
		return caddy.PatchUpstream(ctx, proxyID, oldUpstream)
	})),
)

result, err := plan.NewExecutor(
	plan.WithReporter(reporter),
	plan.WithRollbackOnError(true),
	plan.WithCleanupOnError(true),
).Execute(ctx, p)
```
