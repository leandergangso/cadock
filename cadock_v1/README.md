# Cadock

Cadock is a Caddy-native Docker deployment CLI for VPS servers.

It is designed around a small `deploy.yaml`, native SSH, age-encrypted GitOps secrets, Docker containers, and Caddy's Admin API with stable `@id` values.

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

caddy:
  email: leander@example.com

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
cadock rollback [service] [--host <ssh-host>] [--group <server-group>] [-y|--yes]
cadock status [service] [--host <ssh-host>] [--group <server-group>] [--json]
cadock logs [service] [--host <ssh-host>] [--group <server-group>] [--tail <lines>] [-f|--follow] [--since <duration>]
cadock restart <service|--all> [--host <ssh-host>] [--group <server-group>] [-y|--yes]
cadock stop <service|--all> [--host <ssh-host>] [--group <server-group>] [-y|--yes]
cadock remove <service|--all> [--host <ssh-host>] [--group <server-group>] [--volumes] [-y|--yes]
cadock accessory start <name> [--host <ssh-host>] [--group <server-group>] [-y|--yes]
cadock accessory stop <name> [--host <ssh-host>] [--group <server-group>] [-y|--yes]
cadock accessory restart <name> [--host <ssh-host>] [--group <server-group>] [-y|--yes]
cadock accessory status [name] [--host <ssh-host>] [--group <server-group>] [--json]
cadock accessory logs <name> [--host <ssh-host>] [--group <server-group>] [--tail <lines>] [-f|--follow] [--since <duration>]
cadock accessory remove <name> [--host <ssh-host>] [--group <server-group>] [--volumes] [-y|--yes]
cadock config render [--service <name>] [--redact] [--json]
cadock config validate [--strict]
cadock config schema [--output <path>]
cadock caddy status [--host <ssh-host>] [--group <server-group>] [--json]
cadock caddy routes [--host <ssh-host>] [--group <server-group>] [--json]
cadock caddy reload [--host <ssh-host>] [--group <server-group>] [-y|--yes]
cadock caddy remove <service> [--host <ssh-host>] [--group <server-group>] [-y|--yes]
cadock docker ps [--host <ssh-host>] [--group <server-group>] [-a|--all] [--json]
cadock docker images [--host <ssh-host>] [--group <server-group>] [--json]
cadock docker cleanup [--host <ssh-host>] [--group <server-group>] [--containers] [--images] [--volumes] [-y|--yes]
cadock doctor [--host <ssh-host>] [--group <server-group>] [--local] [--remote] [--json]
```

Global flags:

```text
cadock [-f|--file <path>] [-v|--verbose] [--no-color] <command>
```

## Notes

- Cadock uses native `ssh`, so `~/.ssh/config`, ssh-agent, ProxyJump, and hardware keys work out of the box.
- Cadock keeps deployment discovery mostly stateless by deriving active containers from Caddy upstreams and Docker labels/names.
- Secrets are decrypted locally and passed over SSH through stdin. They are never passed as shell arguments.
- Caddy Admin API must stay bound to localhost on the VPS.
