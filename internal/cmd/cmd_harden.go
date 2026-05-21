package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/leandergangso/cadock/internal/run"
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/spf13/cobra"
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

func newHardenCmd(*globalFlags) *cobra.Command {
	var flags struct {
		sshTarget string
		sshPort   int
		timezone  string
		yes       bool
	}

	cmd := &cobra.Command{
		Use:   "harden",
		Short: "Apply a VPS hardening baseline",
		Args:  exactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			if flags.sshTarget == "" {
				return fmt.Errorf("ssh target is required")
			}
			if flags.sshPort <= 0 {
				return fmt.Errorf("ssh port is required")
			}
			timezone := strings.TrimSpace(flags.timezone)
			if timezone == "" {
				timezone = "UTC"
			}

			sshRunner := run.NewSSHTarget(flags.sshTarget, flags.sshPort, func(line string) {
				ui.Line("%s", line)
			})

			ui.Info("Hardening server")
			ui.Line("  target: %s", flags.sshTarget)
			ui.Line("  ssh port: %d", flags.sshPort)
			ui.Line("  timezone: %s", timezone)
			ui.Line("")
			ui.Warn("This will update packages, change SSH config, and enable the firewall on %s.", flags.sshTarget)
			ui.Warn("Make sure you have another working admin path before continuing.")
			if !flags.yes {
				if fi, err := os.Stdin.Stat(); err != nil {
					return err
				} else if fi.Mode()&os.ModeCharDevice == 0 {
					return fmt.Errorf("hardening requires --yes when stdin is not a terminal")
				}
				fmt.Fprint(os.Stdout, "Continue? [y/N] ")
				reader := bufio.NewReader(os.Stdin)
				answer, err := reader.ReadString('\n')
				if err != nil {
					return err
				}
				answer = strings.TrimSpace(strings.ToLower(answer))
				if answer != "y" && answer != "yes" {
					return fmt.Errorf("aborted")
				}
			}

			ui.Info("Updating packages")
			if _, err := sshRunner.Run(cmd.Context(), "hardening update packages", hardenPrelude+`
$SUDO apt-get update
$SUDO apt-get -y upgrade
$SUDO apt-get -y autoremove
`); err != nil {
				return err
			}

			ui.Info("Setting timezone")
			if _, err := sshRunner.Run(cmd.Context(), "hardening timezone", hardenPrelude+fmt.Sprintf(`
$SUDO timedatectl set-timezone %s
`, run.ShellQuote(timezone))); err != nil {
				return err
			}

			ui.Info("Installing security packages")
			if _, err := sshRunner.Run(cmd.Context(), "hardening install packages", hardenPrelude+`
$SUDO apt-get install -y ufw fail2ban unattended-upgrades
`); err != nil {
				return err
			}

			ui.Info("Hardening SSH")
			sshConfig := "PermitRootLogin no\nPasswordAuthentication no\nKbdInteractiveAuthentication no\nChallengeResponseAuthentication no\nPermitEmptyPasswords no\n"
			if flags.sshPort != 22 {
				sshConfig = "Port " + strconv.Itoa(flags.sshPort) + "\n" + sshConfig
			}
			if _, err := sshRunner.Run(cmd.Context(), "hardening sshd", hardenPrelude+fmt.Sprintf(`
$SUDO install -d -m 0755 /etc/ssh/sshd_config.d

cat <<'EOF' | $SUDO tee /etc/ssh/sshd_config.d/99-cadock-hardening.conf >/dev/null
%sEOF

$SUDO sshd -t
`, sshConfig)); err != nil {
				return err
			}

			ui.Info("Configuring firewall")
			if _, err := sshRunner.Run(cmd.Context(), "hardening firewall", hardenPrelude+fmt.Sprintf(`
$SUDO ufw --force reset
$SUDO ufw default deny incoming
$SUDO ufw default allow outgoing
$SUDO ufw allow %d/tcp
$SUDO ufw allow 80/tcp
$SUDO ufw allow 443/tcp
$SUDO ufw --force enable
`, flags.sshPort)); err != nil {
				return err
			}

			ui.Info("Configuring fail2ban")
			if _, err := sshRunner.Run(cmd.Context(), "hardening fail2ban", hardenPrelude+fmt.Sprintf(`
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
`, flags.sshPort)); err != nil {
				return err
			}

			ui.Info("Enabling unattended upgrades")
			if _, err := sshRunner.Run(cmd.Context(), "hardening unattended upgrades", hardenPrelude+`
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
`); err != nil {
				return err
			}

			ui.Info("Enabling time sync")
			if _, err := sshRunner.Run(cmd.Context(), "hardening timesync", hardenPrelude+`
if systemctl list-unit-files systemd-timesyncd.service >/dev/null 2>&1; then
	$SUDO systemctl enable --now systemd-timesyncd
fi
`); err != nil {
				return err
			}

			ui.Info("Scheduling SSH restart")
			if _, err := sshRunner.Run(cmd.Context(), "hardening schedule ssh restart", hardenPrelude+`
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
`); err != nil {
				return err
			}

			ui.Line("")
			ui.Success("Hardening complete; SSH restart scheduled")
			return nil
		},
	}

	cmd.Flags().StringVar(&flags.sshTarget, "ssh", "", "SSH target string like root@host or a host alias from ~/.ssh/config")
	cmd.Flags().IntVar(&flags.sshPort, "ssh-port", 0, "SSH port for the target host")
	cmd.Flags().StringVar(&flags.timezone, "timezone", "UTC", "timezone to set on the server")
	cmd.Flags().BoolVar(&flags.yes, "yes", false, "skip the hardening confirmation prompt")

	return cmd
}
