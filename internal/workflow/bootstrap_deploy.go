package workflow

import (
	"context"
	"fmt"
	"slices"

	"github.com/leandergangso/cadock/internal/caddy"
	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/docker"
	"github.com/leandergangso/cadock/internal/run"
	"github.com/leandergangso/cadock/internal/system"
)

func (w workflow) BootstrapDeploy(ctx context.Context, configPath string) error {
	var err error

	localExec := run.Local{}
	localSys := system.New(localExec)

	w.reporter.Start("Bootstrapping VPS for deployment")
	w.reporter.Section("Locally")

	step := w.reporter.Step("Load config file")
	configFile, err := config.Load(configPath)
	if err != nil {
		return step.Failed(err)
	}
	step.Info("config file loaded: %s", configPath)
	step.Success()

	step = w.reporter.Step("Check SSH client")
	err = localSys.Require(ctx, []string{"ssh"}, run.WithOutput(step.Output))
	if err != nil {
		return step.Failed(err)
	}
	step.Success()

	for _, server := range configFile.Servers {
		for _, host := range server.Hosts {
			w.reporter.Section("Bootstrap server %q", host)

			sshExec := run.SSH{
				Host: host,
				User: server.User,
				Port: server.Port,
			}
			sshSys := system.New(sshExec)
			sshCaddy := caddy.New(sshExec)
			sshDocker := docker.New(sshExec)

			step = w.reporter.Step("Check system requirements")
			isRoot, err := sshSys.IsRoot(ctx)
			if err != nil {
				return step.Failed(err)
			}
			if isRoot {
				step.Warn("using root user, we highly recommend to use another user")
			}

			whoami, err := sshSys.Whoami(ctx)
			if err != nil {
				return step.Failed(err)
			}

			distroID, err := sshSys.DistroID(ctx)
			if err != nil {
				return step.Failed(err)
			}
			if !slices.Contains([]string{"debian", "ubuntu"}, distroID) {
				return step.Failed(fmt.Errorf("%s is used, but only Debian and Ubuntu is supported", distroID))
			}

			initSys, err := sshSys.InitSystem(ctx)
			if err != nil {
				return step.Failed(err)
			}
			if initSys != "systemd" {
				return step.Failed(fmt.Errorf("systemd is required, but using: %s", initSys))
			}

			ok, err := sshSys.CanSudoWithoutPassword(ctx)
			if err != nil {
				return step.Failed(err)
			}
			if !ok {
				errMsg := `user %q missing sudo access or requires password on host %q

Fix one of these:

  1. Allow passwordless sudo:
     > sudo visudo -f /etc/sudoers.d/cadock

	 %s ALL=(root) NOPASSWD: /usr/bin/docker, /usr/bin/systemctl, /usr/bin/apt-get, /usr/bin/install, /usr/bin/mkdir, /usr/bin/chown, /usr/bin/chmod, /usr/bin/curl, /usr/bin/tee

  2. Connect as another SSH user`
				return step.Failed(fmt.Errorf(errMsg, whoami, host, whoami))
			}
			step.Success()

			step = w.reporter.Step("Ensure Caddy on remote")
			err = sshCaddy.EnsureInstalled(ctx, run.WithOutput(step.Output))
			if err != nil {
				return step.Failed(err)
			}
			step.Success()

			step = w.reporter.Step("Ensure Docker on remote")
			err = sshDocker.EnsureInstalled(ctx, run.WithOutput(step.Output))
			if err != nil {
				return step.Failed(err)
			}
			step.Success()
		}
	}

	w.reporter.Success("Successfully bootstrapped VPS")
	return nil
}
