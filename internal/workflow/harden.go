package workflow

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/leandergangso/cadock/internal/run"
	"github.com/leandergangso/cadock/internal/ui"
)

const hardenPrelude = `
if [ ! -r /etc/os-release ]; then
	echo "cannot detect operating system: /etc/os-release not found" >&2
	exit 1
fi

. /etc/os-release

case "$ID" in
	ubuntu|debian)
		;;
	*)
		echo "unsupported operating system for hardening: $ID" >&2
		exit 1
		;;
esac

if [ "$(id -u)" -ne 0 ]; then
	SUDO="sudo"
else
	SUDO=""
fi

if [ -n "$SUDO" ]; then
	if ! command -v sudo >/dev/null 2>&1; then
		echo "sudo is required for hardening" >&2
		exit 1
	fi
	if ! sudo -n true >/dev/null 2>&1; then
		echo "passwordless sudo is required for hardening" >&2
		exit 1
	fi
fi

export SUDO
export DEBIAN_FRONTEND=noninteractive
`

func (w workflow) RunHarden(ctx context.Context, sshTarget string, sshPort int, timezone string, yes bool) error {
	if sshPort <= 0 {
		sshPort = 22
	}
	timezone = strings.TrimSpace(timezone)
	if timezone == "" {
		timezone = "UTC"
	}

	sshRunner := run.NewSSHTarget(sshTarget, sshPort, w.reporter.Output())

	w.reporter.Step("Harden server %q", sshTarget)
	ui.Line("  target: %s", sshTarget)
	ui.Line("  ssh port: %d", sshPort)
	ui.Line("  timezone: %s", timezone)
	ui.Line("")
	ui.Warn("This will update packages, change SSH config, and enable the firewall on %s.", sshTarget)
	ui.Warn("Make sure you have another working admin path before continuing.")
	if !yes {
		confirmed, err := ui.Confirm("Continue?")
		if err != nil {
			return err
		}
		if !confirmed {
			return fmt.Errorf("aborted")
		}
	}

	w.reporter.Step("Update packages")
	if _, err := sshRunner.Run(ctx, "hardening update packages", hardenScript(`
$SUDO apt-get update
$SUDO apt-get -y upgrade
$SUDO apt-get -y autoremove
`)); err != nil {
		return err
	}

	w.reporter.Step("Set timezone")
	if _, err := sshRunner.Run(ctx, "hardening timezone", hardenScript(fmt.Sprintf(`
$SUDO timedatectl set-timezone %s
`, run.ShellQuote(timezone)))); err != nil {
		return err
	}

	w.reporter.Step("Install security packages")
	if _, err := sshRunner.Run(ctx, "hardening install packages", hardenScript(`
$SUDO apt-get install -y ufw fail2ban unattended-upgrades
`)); err != nil {
		return err
	}

	w.reporter.Step("Harden SSH")
	sshConfig := "PermitRootLogin no\nPasswordAuthentication no\nKbdInteractiveAuthentication no\nChallengeResponseAuthentication no\nPermitEmptyPasswords no\n"
	if sshPort != 22 {
		sshConfig = "Port " + strconv.Itoa(sshPort) + "\n" + sshConfig
	}
	if _, err := sshRunner.Run(ctx, "hardening sshd", hardenScript(fmt.Sprintf(`
$SUDO install -d -m 0755 /etc/ssh/sshd_config.d

cat <<'EOF' | $SUDO tee /etc/ssh/sshd_config.d/99-cadock-hardening.conf >/dev/null
%sEOF

$SUDO sshd -t
`, sshConfig))); err != nil {
		return err
	}

	w.reporter.Step("Configure firewall")
	if _, err := sshRunner.Run(ctx, "hardening firewall", hardenScript(fmt.Sprintf(`
$SUDO ufw --force reset
$SUDO ufw default deny incoming
$SUDO ufw default allow outgoing
$SUDO ufw allow %d/tcp
$SUDO ufw allow 80/tcp
$SUDO ufw allow 443/tcp
$SUDO ufw --force enable
`, sshPort))); err != nil {
		return err
	}

	w.reporter.Step("Configure fail2ban")
	if _, err := sshRunner.Run(ctx, "hardening fail2ban", hardenScript(fmt.Sprintf(`
cat <<'EOF' | $SUDO tee /etc/fail2ban/jail.local >/dev/null
[DEFAULT]
bantime = 600
findtime = 600
maxretry = 3

[sshd]
enabled = true
port = %d
EOF

$SUDO systemctl enable --now fail2ban
`, sshPort))); err != nil {
		return err
	}

	w.reporter.Step("Enable unattended upgrades")
	if _, err := sshRunner.Run(ctx, "hardening unattended upgrades", hardenScript(`
cat <<'EOF' | $SUDO tee /etc/apt/apt.conf.d/20auto-upgrades >/dev/null
APT::Periodic::Update-Package-Lists "1";
APT::Periodic::Unattended-Upgrade "1";
APT::Periodic::AutocleanInterval "7";
EOF

cat <<'EOF' | $SUDO tee /etc/apt/apt.conf.d/52cadock-unattended-upgrades >/dev/null
Unattended-Upgrade::MinimalSteps "true";
Unattended-Upgrade::Automatic-Reboot "true";
Unattended-Upgrade::Automatic-Reboot-Time "03:00";
EOF
`)); err != nil {
		return err
	}

	w.reporter.Step("Enable time sync")
	if _, err := sshRunner.Run(ctx, "hardening timesync", hardenScript(`
if systemctl list-unit-files systemd-timesyncd.service >/dev/null 2>&1; then
	$SUDO systemctl enable --now systemd-timesyncd
fi
`)); err != nil {
		return err
	}

	w.reporter.Step("Schedule SSH restart")
	if _, err := sshRunner.Run(ctx, "hardening schedule ssh restart", hardenScript(`
if systemctl list-unit-files ssh.service >/dev/null 2>&1; then
	ssh_service="ssh"
elif systemctl list-unit-files sshd.service >/dev/null 2>&1; then
	ssh_service="sshd"
else
	echo "could not find ssh service" >&2
	exit 1
fi

nohup sh -c '
sleep 5
if [ -n "$SUDO" ]; then
	sudo systemctl restart "$1"
else
	systemctl restart "$1"
fi
' sh "$ssh_service" >/dev/null 2>&1 &
`)); err != nil {
		return err
	}
	return nil
}

func hardenScript(body string) string {
	return hardenPrelude + body
}
