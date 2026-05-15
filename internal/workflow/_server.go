package workflow

import (
	"context"
	"fmt"

	"github.com/leandergangso/cadock/internal/run"
	"github.com/leandergangso/cadock/internal/system"
	"github.com/leandergangso/cadock/internal/ui"
)

type ServerHardenOptions struct {
	Port int

	SkipUpdate   bool
	SkipFirewall bool
	SkipFail2Ban bool
	SkipDocker   bool
	SkipCaddy    bool
	SkipSSHD     bool
}

func (w workflow) RunServerHarden(ctx context.Context, user string, host string, opts ServerHardenOptions) error {
	var step *ui.Step

	if opts.Port < 1 || opts.Port > 65535 {
		return fmt.Errorf("invalid SSH port %d", opts.Port)
	}

	localExec := run.NewLocal(step.Output)
	localSys := system.New(localExec)

	step = w.reporter.Step("Check SSH client")
	err := localSys.Require(ctx, []string{"ssh"})
	if err != nil {
		return err
	}
	step.Info("ssh client ok")

	err = w.serverHarden(ctx, user, host, opts)
	if err != nil {
		return err
	}
	return nil
}

// NOTE: drop this and just have inline ?
func (w workflow) serverHarden(ctx context.Context, user string, host string, opts ServerHardenOptions) error {
	var step *ui.Step

	sshExec := run.NewSSH(host, user, opts.Port, step.Output)
	sshSystem := system.New(sshExec)
	_ = sshSystem

	if !opts.SkipUpdate {
		step = w.reporter.Step("Update system")
	}
	if !opts.SkipFirewall {
		step = w.reporter.Step("Setup firewall")
	}
	if !opts.SkipFail2Ban {
		step = w.reporter.Step("Setup Fail2Ban")
	}
	if !opts.SkipDocker {
		step = w.reporter.Step("Setup Docker")
	}
	if !opts.SkipCaddy {
		step = w.reporter.Step("Setup Caddy")
	}
	if !opts.SkipSSHD {
		step = w.reporter.Step("Setup SSHD")
	}

	return nil
}
