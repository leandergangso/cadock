package workflow

import (
	"context"
	"fmt"

	"github.com/leandergangso/cadock/internal/run"
	"github.com/leandergangso/cadock/internal/system"
)

type VpsHardenOptions struct {
	Port int

	SkipUpdate   bool
	SkipFirewall bool
	SkipFail2Ban bool
	SkipDocker   bool
	SkipCaddy    bool
	SkipSSHD     bool
}

func (w workflow) VpsHarden(ctx context.Context, host string, opts VpsHardenOptions) error {
	var err error

	if opts.Port < 1 || opts.Port > 65535 {
		return fmt.Errorf("invalid SSH port %d", opts.Port)
	}

	localExec := run.Local{}
	localSys := system.New(localExec)

	w.reporter.Start("Hardening VPS for production")

	step := w.reporter.Step("Check SSH client")
	err = localSys.Require(ctx, []string{"ssh"}, run.WithOutput(step.Output))
	if err != nil {
		return step.Failed(err)
	}
	step.Success()

	// TODO:
	w.deployBootstrap(ctx, "deploy.yaml") // DEL:

	w.reporter.Success("Successfully bootstrapped VPS")
	return nil
}
