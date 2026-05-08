package bootstrap

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/leandergangso/cadock/internal/caddy"
	"github.com/leandergangso/cadock/internal/sshx"
)

func Local(project string) error {
	files := map[string]string{
		"deploy.yaml":                    example(project),
		".env.example":                   "APP_ENV=production\nLOG_LEVEL=info\nPORT=3000\n",
		".deploy/production.env.example": "DATABASE_URL=postgres://user:password@host:5432/db\nSECRET_KEY=replace-me\nGHCR_TOKEN=replace-me\n",
		".deploy/production.recipients":  "# age recipients, one per line\n# age1...\n",
	}
	for p, c := range files {
		if err := writeNew(p, c); err != nil {
			return err
		}
	}
	return nil
}

type VPSOptions struct {
	Host          string
	User          string
	Port          int
	IdentityFile  string
	DeployUser    string
	Email         string
	InstallCaddy  bool
	InstallDocker bool
}

func VPS(ctx context.Context, opts VPSOptions) error {
	if opts.Host == "" {
		return fmt.Errorf("--host is required")
	}
	if opts.User == "" {
		opts.User = "root"
	}
	if opts.Port == 0 {
		opts.Port = 22
	}
	if opts.DeployUser == "" {
		opts.DeployUser = "deploy"
	}
	if !opts.InstallCaddy && !opts.InstallDocker {
		opts.InstallCaddy = true
		opts.InstallDocker = true
	}
	script := VPSScript(opts.DeployUser, opts.Email, opts.InstallDocker, opts.InstallCaddy)
	client := sshx.Client{Host: opts.Host, User: opts.User, Port: opts.Port, IdentityFile: opts.IdentityFile}
	out, err := client.RunScript(ctx, script)
	if out != "" {
		fmt.Print(out)
	}
	if err != nil {
		return fmt.Errorf("bootstrap %s: %w", opts.Host, err)
	}
	return nil
}

func VPSScript(deployUser, email string, installDocker, installCaddy bool) string {
	if deployUser == "" {
		deployUser = "deploy"
	}
	baseJSON := string(caddy.BaseHTTPConfigJSON(email))
	return fmt.Sprintf(`#!/usr/bin/env bash
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
DEPLOY_USER=%q
CADDY_BASE_JSON=%q

need_cmd() { command -v "$1" >/dev/null 2>&1; }

if ! id "$DEPLOY_USER" >/dev/null 2>&1; then
  useradd --create-home --shell /bin/bash "$DEPLOY_USER"
fi
mkdir -p /home/$DEPLOY_USER/.ssh
if [ -n "${SUDO_USER:-}" ] && [ -f "/home/$SUDO_USER/.ssh/authorized_keys" ]; then
  cp "/home/$SUDO_USER/.ssh/authorized_keys" "/home/$DEPLOY_USER/.ssh/authorized_keys"
elif [ -f "$HOME/.ssh/authorized_keys" ]; then
  cp "$HOME/.ssh/authorized_keys" "/home/$DEPLOY_USER/.ssh/authorized_keys"
fi
chown -R "$DEPLOY_USER:$DEPLOY_USER" "/home/$DEPLOY_USER/.ssh"
chmod 700 "/home/$DEPLOY_USER/.ssh"
chmod 600 "/home/$DEPLOY_USER/.ssh/authorized_keys" 2>/dev/null || true

apt-get update
apt-get install -y ca-certificates curl gnupg lsb-release debian-keyring debian-archive-keyring apt-transport-https sudo

if %t; then
  if ! need_cmd docker; then
    curl -fsSL https://get.docker.com | sh
  fi
  usermod -aG docker "$DEPLOY_USER"
fi

if %t; then
  if ! need_cmd caddy; then
    curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
    curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' > /etc/apt/sources.list.d/caddy-stable.list
    apt-get update
    apt-get install -y caddy
  fi
  systemctl disable --now caddy || true
  systemctl enable --now caddy-api
  # Load a minimal API-native config owned by cadock. Later deploys add routes
  # and mutate reverse_proxy upstreams through @id endpoints.
  for i in $(seq 1 20); do
    if curl -fsS http://localhost:2019/config/ >/dev/null 2>&1; then
      break
    fi
    sleep 0.5
  done
  printf '%%s' "$CADDY_BASE_JSON" | curl -fsS -X POST -H 'Content-Type: application/json' --data-binary @- http://localhost:2019/load >/dev/null
fi

mkdir -p /opt/cadock
chown -R "$DEPLOY_USER:$DEPLOY_USER" /opt/cadock
cat >/etc/sudoers.d/cadock-$DEPLOY_USER <<EOF2
$DEPLOY_USER ALL=(root) NOPASSWD: /bin/systemctl reload caddy-api, /bin/systemctl restart caddy-api, /bin/systemctl status caddy-api, /usr/bin/systemctl reload caddy-api, /usr/bin/systemctl restart caddy-api, /usr/bin/systemctl status caddy-api
EOF2
chmod 0440 /etc/sudoers.d/cadock-$DEPLOY_USER

printf 'cadock VPS bootstrap complete. Deploy user: %%s\n' "$DEPLOY_USER"
`, deployUser, baseJSON, installDocker, installCaddy)
}

func writeNew(path, content string) error {
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%s already exists", path)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func example(project string) string {
	if project == "" {
		project = "myproject"
	}
	return fmt.Sprintf(`$schema: ./deploy.schema.json
name: %s

registry:
  server: ghcr.io
  username: leander
  password: GHCR_TOKEN

deploy:
  order: one_by_one
  timeout: 120s
  drain_timeout: 30s
  retain: 3
  rollback: true

targets:
  production:
    secrets:
      file: .deploy/production.env.age
      recipients_file: .deploy/production.recipients
    servers:
      web-1:
        host: services
        user: deploy
    services:
      web:
        image: ghcr.io/leander/%s:latest
        servers: [web-1]
        port: 3000
        ports: [3001, 3002]
        domains:
          - app.example.com
        env_file: .env.production
        healthcheck:
          path: /health
`, project, project)
}

func LegacyScript() string { return strings.TrimSpace(VPSScript("deploy", "", true, true)) + "\n" }
