package plan

// Package plan provides a small sequential execution planner.
//
// It is intentionally not a DAG/task framework. It is for deployment-style
// workflows where steps run in order, failures trigger rollback/cleanup, and
// all user-facing output is delegated to a Reporter.
//
// Typical flow:
//
//   plan := plan.New("Deploy api",
//       plan.NewStep("pull", "Pull image", pullFn),
//       plan.NewStep("start", "Start container", startFn,
//           plan.WithCleanup(removeNewContainerFn),
//       ),
//       plan.NewStep("switch-caddy", "Switch Caddy upstream", switchFn,
//           plan.WithRollback(switchBackFn),
//       ),
//   )
//
//   result, err := plan.NewExecutor(plan.WithReporter(reporter)).Execute(ctx, plan)
