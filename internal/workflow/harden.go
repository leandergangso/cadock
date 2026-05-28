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

var hardenPrelude = run.LinuxSudoPrelude("hardening") + `
export DEBIAN_FRONTEND=noninteractive
`

func RunHarden(ctx context.Context, sshTarget string, sshPort int, timezone string, user string, sshKey string, yes bool) error {
	reporter := ui.NewReporter()
	defer reporter.Close()

	if sshPort <= 0 {
		sshPort = 22
	}
	if timezone == "" {
		timezone = "UTC"
	}

	h := &harden{
		reporter:  reporter,
		sshTarget: sshTarget,
		sshPort:   sshPort,
		sshKey:    sshKey,
		timezone:  timezone,
		user:      user,
		yes:       yes,
	}
	err := h.run(ctx)
	if err != nil {
		return reporter.Failed(err)
	}
	return nil
}

type harden struct {
	reporter  *ui.Reporter
	sshTarget string
	sshPort   int
	sshKey    string
	timezone  string
	user      string
	yes       bool
}

func (h *harden) run(ctx context.Context) error {
	sshRunner := run.NewSSH(h.sshTarget, "", h.sshPort, h.reporter.Output())

	h.reporter.Step("Harden server %q", h.sshTarget)
	ui.Line("  target: %s", h.sshTarget)
	ui.Line("  ssh port: %d", h.sshPort)
	ui.Line("  timezone: %s", h.timezone)
	if h.user != "" {
		ui.Line("  admin user: %s", h.user)
	}
	ui.Line("")
	ui.Warn("This will update packages, change SSH config, and enable the firewall on %s.", h.sshTarget)
	ui.Warn("It will disable root SSH login.")
	ui.Warn("Make sure you have another working admin path before continuing.")
	if h.user != "" {
		ui.Warn("It will also bootstrap admin user %s, install Docker, and add the user to sudo and docker groups.", h.user)
	}
	if !h.yes {
		confirmed, err := ui.Confirm("Continue?")
		if err != nil {
			return err
		}
		if !confirmed {
			return fmt.Errorf("aborted")
		}
	}

	h.reporter.Step("Update packages")
	if _, err := sshRunner.Run(ctx, "hardening update packages", h.script(`
$SUDO apt-get update
$SUDO apt-get -y upgrade
$SUDO apt-get -y autoremove
`)); err != nil {
		return err
	}

	h.reporter.Step("Set timezone")
	if _, err := sshRunner.Run(ctx, "hardening timezone", h.script(fmt.Sprintf(`
$SUDO timedatectl set-timezone %s
	`, run.ShellQuote(h.timezone)))); err != nil {
		return err
	}

	h.reporter.Step("Install security packages")
	securityPackages := []string{"ufw", "fail2ban", "unattended-upgrades"}
	if h.user != "" {
		securityPackages = append(securityPackages, "sudo")
	}
	if _, err := sshRunner.Run(ctx, "hardening install packages", h.script(`
$SUDO apt-get install -y `+strings.Join(securityPackages, " ")+`
`)); err != nil {
		return err
	}

	if h.user != "" {
		h.reporter.Step("Install Docker")
		if err := docker.New(sshRunner).EnsureInstalled(ctx); err != nil {
			return err
		}

		adminKey, err := h.localSSHPublicKey(h.sshKey)
		if err != nil {
			return err
		}

		h.reporter.Step("Bootstrap admin user")
		if _, err := sshRunner.Run(ctx, "hardening bootstrap admin user", h.script(h.bootstrapAdminUserScript(h.user, adminKey))); err != nil {
			return err
		}
	}

	h.reporter.Step("Harden SSH")
	sshConfig := "PermitRootLogin no\nPasswordAuthentication no\nKbdInteractiveAuthentication no\nChallengeResponseAuthentication no\nPermitEmptyPasswords no\n"
	if h.sshPort != 22 {
		sshConfig = "Port " + strconv.Itoa(h.sshPort) + "\n" + sshConfig
	}
	if _, err := sshRunner.Run(ctx, "hardening sshd", h.script(fmt.Sprintf(`
$SUDO install -d -m 0755 /etc/ssh/sshd_config.d

cat <<'EOF' | $SUDO tee /etc/ssh/sshd_config.d/99-cadock-hardening.conf >/dev/null
%sEOF

$SUDO sshd -t
	`, sshConfig))); err != nil {
		return err
	}

	h.reporter.Step("Configure firewall")
	if _, err := sshRunner.Run(ctx, "hardening firewall", h.script(fmt.Sprintf(`
$SUDO ufw --force reset
$SUDO ufw default deny incoming
$SUDO ufw default allow outgoing
$SUDO ufw allow %d/tcp
$SUDO ufw allow 80/tcp
$SUDO ufw allow 443/tcp
$SUDO ufw --force enable
	`, h.sshPort))); err != nil {
		return err
	}

	h.reporter.Step("Configure fail2ban")
	if _, err := sshRunner.Run(ctx, "hardening fail2ban", h.script(fmt.Sprintf(`
cat <<EOF | $SUDO tee /etc/fail2ban/jail.local >/dev/null
[DEFAULT]
bantime = 600
findtime = 600
maxretry = 3

[sshd]
enabled = true
port = %d
EOF

$SUDO systemctl enable --now fail2ban
	`, h.sshPort))); err != nil {
		return err
	}

	h.reporter.Step("Enable unattended upgrades")
	if _, err := sshRunner.Run(ctx, "hardening unattended upgrades", h.script(`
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

	h.reporter.Step("Enable time sync")
	if _, err := sshRunner.Run(ctx, "hardening timesync", h.script(`
if systemctl list-unit-files systemd-timesyncd.service >/dev/null 2>&1; then
	$SUDO systemctl enable --now systemd-timesyncd
fi
	`)); err != nil {
		return err
	}

	h.reporter.Step("Restart SSH")
	if _, err := sshRunner.Run(ctx, "hardening restart ssh", h.script(`
if systemctl list-unit-files ssh.service >/dev/null 2>&1; then
	ssh_service="ssh"
elif systemctl list-unit-files sshd.service >/dev/null 2>&1; then
	ssh_service="sshd"
else
	echo "could not find ssh service" >&2
	exit 1
fi

$SUDO systemctl restart "$ssh_service"
	`)); err != nil {
		ui.Warn("SSH restart may have closed the connection: %v", err)
	}
	return nil
}

func (h *harden) script(body string) string {
	return hardenPrelude + body
}

func (h *harden) localSSHPublicKey(sshKey string) (string, error) {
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

func (h *harden) bootstrapAdminUserScript(user string, publicKey string) string {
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
auth_file="$admin_home/.ssh/authorized_keys"
$SUDO touch "$auth_file"
if ! $SUDO grep -qxF "$ADMIN_KEY" "$auth_file"; then
	printf '%%s\n' "$ADMIN_KEY" | $SUDO tee -a "$auth_file" >/dev/null
fi
$SUDO chmod 600 "$auth_file"
$SUDO chown -R "$ADMIN_USER":"$ADMIN_USER" "$admin_home/.ssh"

sudoers_file="/etc/sudoers.d/99-cadock-$ADMIN_USER"
printf '%%s ALL=(ALL) NOPASSWD:ALL\n' "$ADMIN_USER" | $SUDO tee "$sudoers_file" >/dev/null
$SUDO chmod 0440 "$sudoers_file"
$SUDO visudo -cf "$sudoers_file"
`, quotedUser, quotedKey)
}
