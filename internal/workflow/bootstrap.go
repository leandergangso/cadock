package workflow

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/leandergangso/cadock/internal/caddy"
	"github.com/leandergangso/cadock/internal/docker"
	"github.com/leandergangso/cadock/internal/run"
	"github.com/leandergangso/cadock/internal/ui"
)

func RunBootstrap(ctx context.Context, sshTarget string, sshPort int, timezone string, user string, sshKey string, harden bool, yes bool) error {
	reporter := ui.NewReporter()
	defer reporter.Close()

	if sshPort <= 0 {
		sshPort = 22
	}
	if timezone == "" {
		timezone = "UTC"
	}

	h := &bootstrap{
		reporter:  reporter,
		sshTarget: sshTarget,
		sshPort:   sshPort,
		sshKey:    sshKey,
		timezone:  timezone,
		user:      user,
		harden:    harden,
		yes:       yes,
	}
	err := h.run(ctx)
	if err != nil {
		return reporter.Failed(err)
	}
	return nil
}

type bootstrap struct {
	reporter  *ui.Reporter
	sshTarget string
	sshPort   int
	sshKey    string
	timezone  string
	user      string
	harden    bool
	yes       bool
}

func (h *bootstrap) run(ctx context.Context) error {
	sshRunner := run.NewSSH(h.sshTarget, "", h.sshPort, h.reporter.Output())

	if _, err := sshRunner.Run(ctx, "bootstrap root check", `test "$(id -u)" -eq 0`); err != nil {
		return fmt.Errorf("root is required for bootstrapping: %w", err)
	}

	h.reporter.Step("Bootstrap server %q", h.sshTarget)
	ui.Line("  target: %s", h.sshTarget)
	ui.Line("  ssh port: %d", h.sshPort)
	ui.Line("  timezone: %s", h.timezone)
	if h.user != "" {
		ui.Line("  admin user: %s", h.user)
	}
	ui.Line("  harden: %t", h.harden)
	ui.Line("")
	ui.Warn("This will update packages and install Docker and Caddy on %s.", h.sshTarget)
	if h.user != "" {
		ui.Warn("It will also bootstrap admin user %s and add the user to the docker group.", h.user)
	}
	disableRoot := false
	if !h.harden && !h.yes {
		confirmed, err := ui.Confirm("Also harden SSH and firewall?")
		if err != nil {
			return err
		}
		h.harden = confirmed
	}
	if h.harden && h.user != "" {
		disableRoot = true
		if !h.yes {
			confirmed, err := ui.Confirm(fmt.Sprintf("Disable root SSH login after bootstrapping admin user %s?", h.user))
			if err != nil {
				return err
			}
			disableRoot = confirmed
		}
	}
	if h.harden {
		ui.Warn("It will also harden SSH and enable the firewall.")
		if disableRoot {
			ui.Warn("It will disable root SSH login after the admin user is created.")
			ui.Warn("Make sure you have another working admin path before continuing.")
		} else {
			if h.user == "" {
				ui.Warn("Root SSH login will stay enabled because no admin user was specified.")
			} else {
				ui.Warn("Root SSH login will stay enabled because the root-disable confirm was not accepted.")
			}
		}
	}
	if !h.yes {
		confirmText := "Proceed with bootstrap?"
		if h.harden {
			confirmText = "Proceed with bootstrap and hardening?"
		}
		confirmed, err := ui.Confirm(confirmText)
		if err != nil {
			return err
		}
		if !confirmed {
			return fmt.Errorf("aborted")
		}
	}

	h.reporter.Step("Update packages")
	if _, err := sshRunner.Run(ctx, "bootstrap update packages", `
apt-get update -y
apt-get upgrade -y
apt-get autoremove -y
`); err != nil {
		return err
	}

	h.reporter.Step("Set timezone")
	if _, err := sshRunner.Run(ctx, "bootstrap timezone", fmt.Sprintf(`
timedatectl set-timezone %s
`, run.ShellQuote(h.timezone))); err != nil {
		return err
	}

	h.reporter.Step("Install security packages")
	securityPackages := []string{"ufw", "fail2ban", "unattended-upgrades"}
	if _, err := sshRunner.Run(ctx, "bootstrap install packages", `
apt-get install -y `+strings.Join(securityPackages, " ")+`
`); err != nil {
		return err
	}

	h.reporter.Step("Install Docker")
	if err := docker.New(sshRunner).EnsureInstalled(ctx); err != nil {
		return err
	}

	h.reporter.Step("Install Caddy")
	if err := caddy.New(sshRunner).EnsureInstalled(ctx); err != nil {
		return err
	}

	if h.user != "" {
		h.reporter.Step("Bootstrap admin user")
		adminKeyPath := h.sshKey
		if adminKeyPath == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return err
			}
			candidates := []string{
				filepath.Join(home, ".ssh", "id_ed25519.pub"),
				filepath.Join(home, ".ssh", "id_ecdsa.pub"),
				filepath.Join(home, ".ssh", "id_rsa.pub"),
				filepath.Join(home, ".ssh", "id_ed25519_sk.pub"),
				filepath.Join(home, ".ssh", "id_ecdsa_sk.pub"),
			}
			for _, candidate := range candidates {
				content, err := os.ReadFile(candidate)
				if err != nil {
					continue
				}
				adminKeyPath = candidate
				if strings.TrimSpace(string(content)) == "" {
					return fmt.Errorf("SSH public key %q is empty", candidate)
				}
				break
			}
			if adminKeyPath == "" {
				return fmt.Errorf("no SSH public key found in %s/.ssh; generate one with `ssh-keygen -t ed25519` if needed", home)
			}
		} else if !strings.HasSuffix(adminKeyPath, ".pub") {
			adminKeyPath += ".pub"
		}

		adminKey, err := os.ReadFile(adminKeyPath)
		if err != nil {
			return err
		}
		adminKeyText := strings.TrimSpace(string(adminKey))
		if adminKeyText == "" {
			return fmt.Errorf("SSH public key %q is empty", adminKeyPath)
		}

		if _, err := sshRunner.Run(ctx, "bootstrap admin user", fmt.Sprintf(`
ADMIN_USER=%s
ADMIN_KEY=%s

if ! id -u "$ADMIN_USER" >/dev/null 2>&1; then
	useradd -m -s /bin/bash -G adm "$ADMIN_USER"
fi
usermod -aG docker "$ADMIN_USER"

admin_home="$(getent passwd "$ADMIN_USER" | cut -d: -f6)"
if [ -z "$admin_home" ]; then
	echo "could not determine home directory for $ADMIN_USER" >&2
	exit 1
fi

install -d -m 0700 -o "$ADMIN_USER" -g "$ADMIN_USER" "$admin_home/.ssh"
auth_file="$admin_home/.ssh/authorized_keys"
touch "$auth_file"
if ! grep -qxF "$ADMIN_KEY" "$auth_file"; then
	printf '%%s\n' "$ADMIN_KEY" | tee -a "$auth_file" >/dev/null
fi
chmod 600 "$auth_file"
chown -R "$ADMIN_USER":"$ADMIN_USER" "$admin_home/.ssh"
`, run.ShellQuote(h.user), run.ShellQuote(adminKeyText))); err != nil {
			return err
		}
	}

	if h.harden {
		h.reporter.Step("Harden SSH")
		sshConfig := "PasswordAuthentication no\nKbdInteractiveAuthentication no\nChallengeResponseAuthentication no\nPermitEmptyPasswords no\n"
		if disableRoot {
			sshConfig = "PermitRootLogin no\n" + sshConfig
		}
		if h.sshPort != 22 {
			sshConfig = "Port " + strconv.Itoa(h.sshPort) + "\n" + sshConfig
		}
		if _, err := sshRunner.Run(ctx, "hardening sshd", fmt.Sprintf(`
install -d -m 0755 /etc/ssh/sshd_config.d

cat <<'EOF' | tee /etc/ssh/sshd_config.d/99-cadock-hardening.conf >/dev/null
%sEOF

sshd -t
		`, sshConfig)); err != nil {
			return err
		}

		h.reporter.Step("Configure firewall")
		if _, err := sshRunner.Run(ctx, "hardening firewall", fmt.Sprintf(`
ufw --force reset
ufw default deny incoming
ufw default allow outgoing
ufw allow %d/tcp
ufw allow 80/tcp
ufw allow 443/tcp
ufw --force enable
		`, h.sshPort)); err != nil {
			return err
		}

		h.reporter.Step("Configure fail2ban")
		if _, err := sshRunner.Run(ctx, "hardening fail2ban", fmt.Sprintf(`
cat <<EOF | tee /etc/fail2ban/jail.local >/dev/null
[DEFAULT]
bantime = 600
findtime = 600
maxretry = 3

[sshd]
enabled = true
port = %d
EOF

systemctl enable --now fail2ban
		`, h.sshPort)); err != nil {
			return err
		}

		h.reporter.Step("Enable unattended upgrades")
		if _, err := sshRunner.Run(ctx, "hardening unattended upgrades", `
cat <<'EOF' | tee /etc/apt/apt.conf.d/20auto-upgrades >/dev/null
APT::Periodic::Update-Package-Lists "1";
APT::Periodic::Unattended-Upgrade "1";
APT::Periodic::AutocleanInterval "7";
EOF

cat <<'EOF' | tee /etc/apt/apt.conf.d/52cadock-unattended-upgrades >/dev/null
Unattended-Upgrade::MinimalSteps "true";
Unattended-Upgrade::Automatic-Reboot "true";
Unattended-Upgrade::Automatic-Reboot-Time "03:00";
EOF
		`); err != nil {
			return err
		}

		h.reporter.Step("Enable time sync")
		if _, err := sshRunner.Run(ctx, "hardening timesync", `
if systemctl list-unit-files systemd-timesyncd.service >/dev/null 2>&1; then
	systemctl enable --now systemd-timesyncd
fi
		`); err != nil {
			return err
		}

		h.reporter.Step("Restart SSH")
		if _, err := sshRunner.Run(ctx, "hardening restart ssh", `
if systemctl list-unit-files ssh.service >/dev/null 2>&1; then
	ssh_service="ssh"
elif systemctl list-unit-files sshd.service >/dev/null 2>&1; then
	ssh_service="sshd"
else
	echo "could not find ssh service" >&2
	exit 1
fi

systemctl restart "$ssh_service"
		`); err != nil {
			ui.Warn("SSH restart may have closed the connection: %v", err)
		}
	}
	return nil
}
