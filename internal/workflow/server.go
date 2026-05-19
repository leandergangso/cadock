package workflow

import (
	"context"
	"fmt"

	"github.com/leandergangso/cadock/internal/caddy"
	"github.com/leandergangso/cadock/internal/docker"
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

	if user == "" {
		return fmt.Errorf("user is required")
	}
	if host == "" {
		return fmt.Errorf("host is required")
	}
	if opts.Port < 1 || opts.Port > 65535 {
		return fmt.Errorf("invalid SSH port %d", opts.Port)
	}

	localExec := run.NewLocal(nil)
	step = w.reporter.Step("Check SSH client")
	if err := system.New(localExec).Require(ctx, []string{"ssh"}); err != nil {
		return err
	}
	step.Info("ssh client ok")

	step = w.reporter.Step("Connect to %s@%s", user, host)
	sshExec := run.NewSSH(host, user, opts.Port, step.Output)
	sshSystem := system.New(sshExec)
	if err := sshSystem.Require(ctx, []string{"bash", "apt-get", "systemctl", "curl"}); err != nil {
		return err
	}
	step.Info("remote shell looks ready")

	step = w.reporter.Step("Install base packages")
	upgrade := "false"
	if !opts.SkipUpdate {
		upgrade = "true"
	}
	baseScript := fmt.Sprintf(`
if [ "$(id -u)" -eq 0 ]; then
	SUDO=""
elif sudo -n true >/dev/null 2>&1; then
	SUDO="sudo"
else
	echo "root or passwordless sudo is required" >&2
	exit 1
fi

if [ ! -r /etc/os-release ]; then
	echo "cannot detect operating system" >&2
	exit 1
fi

. /etc/os-release

case "$ID" in
	ubuntu|debian)
		;;
	*)
		echo "unsupported operating system: $ID" >&2
		exit 1
		;;
esac

$SUDO apt-get update
if [ "%s" = "true" ]; then
	$SUDO apt-get upgrade -y
fi
$SUDO apt-get install -y ca-certificates curl openssh-server ufw fail2ban
`, upgrade)
	if _, err := sshExec.Run(ctx, "server harden base packages", baseScript); err != nil {
		return err
	}
	step.Info("base packages installed")

	if !opts.SkipFirewall {
		step = w.reporter.Step("Configure firewall")
		firewallScript := fmt.Sprintf(`
if [ "$(id -u)" -eq 0 ]; then
	SUDO=""
elif sudo -n true >/dev/null 2>&1; then
	SUDO="sudo"
else
	echo "root or passwordless sudo is required" >&2
	exit 1
fi

$SUDO ufw default deny incoming
$SUDO ufw default allow outgoing
$SUDO ufw allow %s/tcp
$SUDO ufw allow 80/tcp
$SUDO ufw allow 443/tcp
$SUDO ufw --force enable
`, fmt.Sprintf("%d", opts.Port))
		if _, err := sshExec.Run(ctx, "server harden firewall", firewallScript); err != nil {
			return err
		}
		step.Info("firewall configured")
	}

	if !opts.SkipFail2Ban {
		step = w.reporter.Step("Configure fail2ban")
		fail2banScript := `
if [ "$(id -u)" -eq 0 ]; then
	SUDO=""
elif sudo -n true >/dev/null 2>&1; then
	SUDO="sudo"
else
	echo "root or passwordless sudo is required" >&2
	exit 1
fi

$SUDO systemctl enable --now fail2ban
`
		if _, err := sshExec.Run(ctx, "server harden fail2ban", fail2banScript); err != nil {
			return err
		}
		step.Info("fail2ban enabled")
	}

	if !opts.SkipDocker {
		step = w.reporter.Step("Install Docker")
		if err := docker.New(sshExec).EnsureInstalled(ctx); err != nil {
			return err
		}
		step.Info("docker installed")
	}

	if !opts.SkipCaddy {
		step = w.reporter.Step("Install Caddy")
		if err := caddy.New(sshExec).EnsureInstalled(ctx); err != nil {
			return err
		}
		step.Info("caddy installed")
	}

	if !opts.SkipSSHD {
		step = w.reporter.Step("Configure SSHD")
		sshdScript := `
if [ "$(id -u)" -eq 0 ]; then
	SUDO=""
elif sudo -n true >/dev/null 2>&1; then
	SUDO="sudo"
else
	echo "root or passwordless sudo is required" >&2
	exit 1
fi

$SUDO install -d -m 0755 /etc/ssh/sshd_config.d
$SUDO tee /etc/ssh/sshd_config.d/99-cadock.conf >/dev/null <<'EOF'
PasswordAuthentication no
KbdInteractiveAuthentication no
PermitRootLogin no
PubkeyAuthentication yes
EOF

$SUDO sshd -t
$SUDO systemctl restart ssh >/dev/null 2>&1 || $SUDO systemctl restart sshd
`
		if _, err := sshExec.Run(ctx, "server harden sshd", sshdScript); err != nil {
			return err
		}
		step.Info("sshd hardened")
	}

	return nil
}
