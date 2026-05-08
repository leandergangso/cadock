# Cadock

Cadock is a Caddy-native Docker deployment CLI for VPSes.

The project intentionally keeps the internal system simple:

- `internal/run` executes local or SSH scripts.
- `internal/plan` runs ordered steps with cleanup and rollback.
- `internal/docker` wraps Docker CLI commands.
- `internal/caddy` wraps the Caddy Admin API using stable `@id` routes.
- `internal/engine` builds readable deployment/bootstrap/demo plans.
- `internal/ui` renders plan execution.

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
    build: .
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
    image: postgres:16
    hosts: [web]
    ports:
      - 127.0.0.1:5432:5432
    volumes:
      - postgres-data:/var/lib/postgresql/data
```

## Commands

```text
cadock init
cadock bootstrap
cadock deploy [service]
cadock demo plan [--fail-at <step>] [--warn]
cadock config validate
cadock config schema --output .cadock/schema.json
```

## Development

```bash
go mod tidy
task check
```
