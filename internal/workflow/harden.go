package workflow

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/leandergangso/cadock/internal/docker"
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

func RunHarden(ctx context.Context, sshTarget string, sshPort int, timezone string, user string, sshKey string, yes bool) error {
	reporter := ui.NewReporter()
	defer reporter.Close()

	if sshPort <= 0 {
		sshPort = 22
	}
	timezone = strings.TrimSpace(timezone)
	if timezone == "" {
		timezone = "UTC"
	}
	user = strings.TrimSpace(user)
	sshKey = strings.TrimSpace(sshKey)

	sshRunner := run.NewSSHTarget(sshTarget, sshPort, reporter.Output())
	err := runHarden(ctx, reporter, sshRunner, sshTarget, sshPort, timezone, user, sshKey, yes)
	if err != nil {
		return reporter.Failed(err)
	}
	return nil
}

func runHarden(ctx context.Context, reporter *ui.Reporter, sshRunner *run.SSH, sshTarget string, sshPort int, timezone string, user string, sshKey string, yes bool) error {
	reporter.Step("Harden server %q", sshTarget)
	ui.Line("  target: %s", sshTarget)
	ui.Line("  ssh port: %d", sshPort)
	ui.Line("  timezone: %s", timezone)
	if user != "" {
		ui.Line("  admin user: %s", user)
	}
	ui.Line("")
	ui.Warn("This will update packages, change SSH config, and enable the firewall on %s.", sshTarget)
	ui.Warn("It will disable root SSH login.")
	ui.Warn("Make sure you have another working admin path before continuing.")
	if user != "" {
		ui.Warn("It will also bootstrap admin user %s, install Docker, and add the user to sudo and docker groups.", user)
	}
	if !yes {
		confirmed, err := ui.Confirm("Continue?")
		if err != nil {
			return err
		}
		if !confirmed {
			return fmt.Errorf("aborted")
		}
	}

	reporter.Step("Update packages")
	if _, err := sshRunner.Run(ctx, "hardening update packages", hardenScript(`
$SUDO apt-get update
$SUDO apt-get -y upgrade
$SUDO apt-get -y autoremove
`)); err != nil {
		return err
	}

	reporter.Step("Set timezone")
	if _, err := sshRunner.Run(ctx, "hardening timezone", hardenScript(fmt.Sprintf(`
$SUDO timedatectl set-timezone %s
	`, run.ShellQuote(timezone)))); err != nil {
		return err
	}

	reporter.Step("Install security packages")
	securityPackages := []string{"ufw", "fail2ban", "unattended-upgrades"}
	if user != "" {
		securityPackages = append(securityPackages, "sudo")
	}
	if _, err := sshRunner.Run(ctx, "hardening install packages", hardenScript(`
$SUDO apt-get install -y `+strings.Join(securityPackages, " ")+`
`)); err != nil {
		return err
	}

	if user != "" {
		reporter.Step("Install Docker")
		if err := docker.New(sshRunner).EnsureInstalled(ctx); err != nil {
			return err
		}

		adminKey, err := localSSHPublicKey(sshKey)
		if err != nil {
			return err
		}

		reporter.Step("Bootstrap admin user")
		if _, err := sshRunner.Run(ctx, "hardening bootstrap admin user", hardenScript(bootstrapAdminUserScript(user, adminKey))); err != nil {
			return err
		}
	}

	reporter.Step("Harden SSH")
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

	reporter.Step("Configure firewall")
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

	reporter.Step("Configure fail2ban")
	if _, err := sshRunner.Run(ctx, "hardening fail2ban", hardenScript(fmt.Sprintf(`
client_ip="${SSH_CONNECTION%% *}"
if [ -z "$client_ip" ] && [ -n "${SSH_CLIENT:-}" ]; then
	client_ip="${SSH_CLIENT%% *}"
fi

ignoreip="127.0.0.1/8 ::1"
if [ -n "$client_ip" ]; then
	ignoreip="$ignoreip $client_ip"
fi

cat <<EOF | $SUDO tee /etc/fail2ban/jail.local >/dev/null
[DEFAULT]
ignoreip = $ignoreip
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

	reporter.Step("Enable unattended upgrades")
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

	reporter.Step("Enable time sync")
	if _, err := sshRunner.Run(ctx, "hardening timesync", hardenScript(`
if systemctl list-unit-files systemd-timesyncd.service >/dev/null 2>&1; then
	$SUDO systemctl enable --now systemd-timesyncd
fi
	`)); err != nil {
		return err
	}

	reporter.Step("Schedule SSH restart")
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
sleep 1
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

func localSSHPublicKey(sshKey string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	candidates := []string{}
	if sshKey != "" {
		if strings.HasSuffix(sshKey, ".pub") {
			candidates = append(candidates, sshKey)
		} else {
			candidates = append(candidates, sshKey+".pub")
		}
	} else {
		candidates = []string{
			filepath.Join(home, ".ssh", "id_ed25519.pub"),
			filepath.Join(home, ".ssh", "id_ecdsa.pub"),
			filepath.Join(home, ".ssh", "id_rsa.pub"),
			filepath.Join(home, ".ssh", "id_ed25519_sk.pub"),
			filepath.Join(home, ".ssh", "id_ecdsa_sk.pub"),
		}
	}

	var lastErr error
	for _, path := range candidates {
		content, err := os.ReadFile(path)
		if err != nil {
			lastErr = err
			continue
		}

		key := strings.TrimSpace(string(content))
		if key == "" {
			lastErr = fmt.Errorf("SSH public key %q is empty", path)
			continue
		}

		return key, nil
	}

	if lastErr != nil {
		return "", fmt.Errorf("no SSH public key found in %s/.ssh; generate one with `ssh-keygen -t ed25519` if needed: %w", home, lastErr)
	}
	return "", fmt.Errorf("no SSH public key found in %s/.ssh; generate one with `ssh-keygen -t ed25519` if needed", home)
}

func bootstrapAdminUserScript(user string, publicKey string) string {
	quotedUser := run.ShellQuote(user)
	quotedKey := run.ShellQuote(publicKey)

	return fmt.Sprintf(`
ADMIN_USER=%s
ADMIN_KEY=%s

if ! id -u "$ADMIN_USER" >/dev/null 2>&1; then
	useradd -m -s /bin/bash -G sudo,adm "$ADMIN_USER"
fi
$SUDO usermod -aG docker "$ADMIN_USER"
$SUDO usermod -aG sudo,adm "$ADMIN_USER"

admin_home="$(getent passwd "$ADMIN_USER" | cut -d: -f6)"
if [ -z "$admin_home" ]; then
	echo "could not determine home directory for $ADMIN_USER" >&2
	exit 1
fi

$SUDO install -d -m 0700 -o "$ADMIN_USER" -g "$ADMIN_USER" "$admin_home/.ssh"
printf '%%s\n' "$ADMIN_KEY" | $SUDO tee "$admin_home/.ssh/authorized_keys" >/dev/null
$SUDO chmod 600 "$admin_home/.ssh/authorized_keys"
$SUDO chown -R "$ADMIN_USER":"$ADMIN_USER" "$admin_home/.ssh"

sudoers_file="/etc/sudoers.d/99-cadock-$ADMIN_USER"
printf '%%s ALL=(ALL) NOPASSWD:ALL\n' "$ADMIN_USER" | $SUDO tee "$sudoers_file" >/dev/null
$SUDO chmod 0440 "$sudoers_file"
$SUDO visudo -cf "$sudoers_file"
`, quotedUser, quotedKey)
}
