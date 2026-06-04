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

func RunBootstrap(ctx context.Context, sshTarget string, sshPort int, timezone string, user string, harden bool, skipCaddy bool) error {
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
		timezone:  timezone,
		user:      user,
		harden:    harden,
		skipCaddy: skipCaddy,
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
	timezone  string
	user      string
	harden    bool
	skipCaddy bool
}

func (b *bootstrap) run(ctx context.Context) error {
	quietSSH := run.NewSSH(b.sshTarget, "", b.sshPort, nil)
	_, err := quietSSH.Run(ctx, "bootstrap root check", `test "$(id -u)" -eq 0`)
	if err != nil {
		return err
	}

	sshRunner := run.NewSSH(b.sshTarget, "", b.sshPort, b.reporter.Output())

	b.reporter.Step("Bootstrap server %q", b.sshTarget)
	ui.Line("  target: %s", b.sshTarget)
	ui.Line("  ssh port: %d", b.sshPort)
	ui.Line("  timezone: %s", b.timezone)
	if b.user != "" {
		ui.Line("  admin user: %s", b.user)
	}
	ui.Line("  harden: %t", b.harden)
	ui.Line("")
	if b.skipCaddy {
		ui.Warn("It will update packages and install Docker on %s.", b.sshTarget)
	} else {
		ui.Warn("It will update packages and install Docker and Caddy on %s.", b.sshTarget)
		ui.Warn("Cadock will take ownership of Caddy during bootstrap and load a config.")
	}
	if b.user != "" {
		ui.Warn("It will bootstrap admin user %q and add the user to the docker group.", b.user)
	}
	if b.harden {
		ui.Warn("It will harden SSH and setup firewall.")
		if b.user != "" {
			ui.Warn("It will disable root SSH login after the admin user is created.")
		} else {
			ui.Warn("Root SSH login will stay enabled because no --user was specified.")
		}
	}
	confirmText := "Proceed with bootstrap?"
	if b.harden {
		confirmText = "Proceed with bootstrap and hardening?"
	}
	confirmed, err := ui.Confirm(ctx, confirmText)
	if err != nil {
		return err
	}
	if !confirmed {
		return fmt.Errorf("aborted")
	}

	b.reporter.Step("Set timezone")
	_, err = sshRunner.Run(ctx, "bootstrap timezone", fmt.Sprintf(`
timedatectl set-timezone %s && echo "timezone: %s"
`, run.ShellQuote(b.timezone), b.timezone))
	if err != nil {
		return err
	}

	b.reporter.Step("Update packages")
	if _, err := sshRunner.Run(ctx, "bootstrap update packages", `
apt-get update -y
apt-get upgrade -y
apt-get autoremove -y
`); err != nil {
		return err
	}

	b.reporter.Step("Install security packages")
	securityPackages := []string{"ufw", "fail2ban", "unattended-upgrades"}
	_, err = sshRunner.Run(ctx, "bootstrap install packages", `
apt-get install -y `+strings.Join(securityPackages, " ")+`
echo `+strings.Join(securityPackages, ", ")+`
`)
	if err != nil {
		return err
	}

	b.reporter.Step("Install Docker")
	if err := docker.New(sshRunner).EnsureInstalled(ctx); err != nil {
		return err
	}

	if !b.skipCaddy {
		b.reporter.Step("Install Caddy")
		if err := caddy.New(sshRunner).EnsureInstalled(ctx); err != nil {
			return err
		}
	}

	if b.user != "" {
		err = b.adminUser(ctx, sshRunner)
		if err != nil {
			return err
		}
	}

	if b.harden {
		err = b.runHarden(ctx, sshRunner)
		if err != nil {
			return err
		}
	}

	return nil
}

func (b *bootstrap) adminUser(ctx context.Context, sshRunner run.SSH) error {
	b.reporter.Step("Bootstrap admin user")
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	res, err := sshRunner.Run(ctx, "bootstrap read authorized keys", fmt.Sprintf(`
if id -u %s >/dev/null 2>&1; then
	admin_home="$(getent passwd %s | cut -d: -f6)"
	auth_file="$admin_home/.ssh/authorized_keys"
	if [ -r "$auth_file" ]; then
		cat "$auth_file"
	fi
fi
`, run.ShellQuote(b.user), run.ShellQuote(b.user)))
	if err != nil {
		return err
	}
	existingAuthorizedKeys := make(map[string]struct{})
	for line := range strings.SplitSeq(res.StdoutText(), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		existingAuthorizedKeys[line] = struct{}{}
	}
	adminKeyPath, adminKeyText, err := b.selectAdminPublicKey(ctx, home, existingAuthorizedKeys)
	if err != nil {
		return err
	}
	if adminKeyPath == "" {
		return fmt.Errorf("no SSH public key found in %s/.ssh; generate one with `ssh-keygen -t ed25519` if needed", home)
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
`, run.ShellQuote(b.user), run.ShellQuote(adminKeyText))); err != nil {
		return err
	}

	return nil
}

func (b *bootstrap) runHarden(ctx context.Context, sshRunner run.SSH) error {
	b.reporter.Step("Harden SSH")
	sshConfig := "PasswordAuthentication no\nKbdInteractiveAuthentication no\nChallengeResponseAuthentication no\nPermitEmptyPasswords no\n"
	if b.user != "" {
		sshConfig = "PermitRootLogin no\n" + sshConfig
	}
	if b.sshPort != 22 {
		sshConfig = "Port " + strconv.Itoa(b.sshPort) + "\n" + sshConfig
	}
	if _, err := sshRunner.Run(ctx, "hardening sshd", fmt.Sprintf(`
install -d -m 0755 /etc/ssh/sshd_config.d

cat <<'EOF' | tee /etc/ssh/sshd_config.d/99-cadock-hardening.conf >/dev/null
%sEOF

sshd -t
		`, sshConfig)); err != nil {
		return err
	}

	b.reporter.Step("Configure firewall")
	allowedPorts := []int{b.sshPort}
	if !b.skipCaddy {
		allowedPorts = append(allowedPorts, 80, 443)
	}
	portRules := make([]string, 0, len(allowedPorts))
	for _, port := range allowedPorts {
		portRules = append(portRules, fmt.Sprintf("ufw allow %d/tcp", port))
	}

	if _, err := sshRunner.Run(ctx, "hardening firewall", fmt.Sprintf(`
ufw --force reset
ufw default deny incoming
ufw default allow outgoing
%s
ufw --force enable
		`, strings.Join(portRules, "\n"))); err != nil {
		return err
	}

	b.reporter.Step("Configure fail2ban")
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
		`, b.sshPort)); err != nil {
		return err
	}

	b.reporter.Step("Enable unattended upgrades")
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

	b.reporter.Step("Enable time sync")
	if _, err := sshRunner.Run(ctx, "hardening timesync", `
if systemctl list-unit-files systemd-timesyncd.service >/dev/null 2>&1; then
	systemctl enable --now systemd-timesyncd
fi
		`); err != nil {
		return err
	}

	b.reporter.Step("Restart SSH")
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

	return nil
}

func (b *bootstrap) selectAdminPublicKey(ctx context.Context, home string, existingAuthorizedKeys map[string]struct{}) (string, string, error) {
	keyPaths, err := filepath.Glob(filepath.Join(home, ".ssh", "*.pub"))
	if err != nil {
		return "", "", err
	}

	type keyCandidate struct {
		path string
		text string
	}

	candidates := make([]keyCandidate, 0, len(keyPaths))
	for _, path := range keyPaths {
		content, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		text := strings.TrimSpace(string(content))
		if text == "" {
			return "", "", fmt.Errorf("SSH public key %q is empty", path)
		}
		candidates = append(candidates, keyCandidate{path: path, text: text})
	}

	switch len(candidates) {
	case 0:
		return "", "", nil
	case 1:
		return candidates[0].path, candidates[0].text, nil
	}

	options := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		label := filepath.Base(candidate.path)
		if _, ok := existingAuthorizedKeys[candidate.text]; ok {
			label += " (already authorized)"
		}
		options = append(options, label)
	}
	idx, err := ui.Select(ctx, fmt.Sprintf("Select the SSH public key to use for user %q", b.user), options)
	if err != nil {
		return "", "", err
	}
	return candidates[idx].path, candidates[idx].text, nil
}
