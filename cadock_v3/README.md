# Cadock

Cadock is an experimental Caddy-native Docker deployment CLI for VPS servers.

It is intentionally small:

- Docker containers only.
- Native SSH execution.
- Caddy Admin API with stable `@id` values.
- Age-encrypted GitOps secrets.
- Simple deploy files with good defaults.
- No daemon, no agent, no Kubernetes, no Compose compatibility.

## Example

```yaml
name: myapp

registry:
  server: ghcr.io
  username: leandergangso
  password: REGISTRY_PASSWORD

servers:
  web:
    hosts: [services]

secrets:
  file: .cadock/production.env.age
  recipients: .cadock/production.recipients

services:
  api:
    image: leandergangso/my-api
    build:
      context: .
      dockerfile: Dockerfile
    hosts: [web]
    port: 8080
    env_file: .env.production
    secrets:
      - DATABASE_URL
      - JWT_SECRET
    caddy:
      domains: [api.example.com]

accessories:
  postgres:
    image: postgres:18
    hosts: [web]
    ports:
      - 127.0.0.1:5432:5432
    volumes:
      - postgres-data:/var/lib/postgresql/data
```

## Commands

```text
cadock init [--name <name>] [--force] [-y|--yes]
cadock bootstrap [--host <ssh-host>] [--group <server-group>] [--caddy <auto|true|false>] [-y|--yes]
cadock deploy [service] [--tag <tag>] [--dirty] [--no-build] [--no-push] [--host <ssh-host>] [--group <server-group>] [--skip-healthcheck] [-y|--yes]
cadock demo plan [--fail-at <step>] [--warn]
cadock config schema [--output <path>]
cadock config validate
```

Global flags:

```text
-f, --file <path>   deploy.yaml
-v, --verbose       stream command output
--no-color          disable styled output
-y, --yes           skip confirmations where supported
```

## Development

```bash
go mod tidy
task check
```
