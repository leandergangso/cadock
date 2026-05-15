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
	var err error

	if opts.Port < 1 || opts.Port > 65535 {
		return fmt.Errorf("invalid SSH port %d", opts.Port)
	}

	localExec := run.Local{}
	localSys := system.New(localExec)

	w.reporter.Start("Hardening server %q", host)

	step := w.reporter.Step("Check SSH client")
	err = localSys.Require(ctx, []string{"ssh"}, run.WithOutput(step.Output))
	if err != nil {
		return err
	}

	err = w.serverHarden(ctx, user, host, opts)
	if err != nil {
		return err
	}

	w.reporter.Success("Successfully harden server")
	return nil
}

func (w workflow) serverHarden(ctx context.Context, user string, host string, opts ServerHardenOptions) error {
	var step *ui.Step
	_ = step

	sshExec := run.SSH{
		Host: host,
		User: user,
		Port: opts.Port,
	}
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
