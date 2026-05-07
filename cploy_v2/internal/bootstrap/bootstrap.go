package bootstrap

import (
	"fmt"
	"os"
	"path/filepath"
)

func Local(project string) error {
	files := map[string]string{
		"deploy.yaml":                    exampleDeploy(project),
		".env.example":                   "APP_ENV=production\nLOG_LEVEL=info\nPORT=3000\n",
		".deploy/production.env.example": "DATABASE_URL=postgres://user:password@host:5432/db\nSECRET_KEY=replace-me\nGHCR_TOKEN=replace-me\n",
	}
	for path, content := range files {
		if err := writeNew(path, content); err != nil {
			return err
		}
	}
	return nil
}

func VPS() string {
	return `#!/usr/bin/env bash
set -euo pipefail

sudo apt-get update
sudo apt-get install -y ca-certificates curl gnupg

# Docker
curl -fsSL https://get.docker.com | sudo sh
sudo usermod -aG docker "$USER"

# Caddy with API-first service name. Adjust for your distro if needed.
sudo apt-get install -y debian-keyring debian-archive-keyring apt-transport-https
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | sudo gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | sudo tee /etc/apt/sources.list.d/caddy-stable.list
sudo apt-get update
sudo apt-get install -y caddy
sudo systemctl disable --now caddy || true
sudo systemctl enable --now caddy-api

sudo mkdir -p /opt
`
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

func exampleDeploy(project string) string {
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
      recipients:
        - age1exampleexampleexampleexampleexampleexampleexampleexample

    servers:
      web-1:
        host: 203.0.113.10
        user: deploy

    services:
      web:
        image: ghcr.io/leander/%s:latest
        servers: [web-1]
        port: 3000
        domains:
          - app.example.com
        env_file: .env.production
        healthcheck:
          path: /health

    accessories:
      redis:
        image: redis:7
        server: web-1
        protected: true
        command: redis-server --appendonly yes
        volumes:
          - /opt/%s/redis:/data
`, project, project, project)
}
