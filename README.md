# cadock

Caddy-native Docker deployment CLI for small VPS setups.

cadock is intentionally narrow:

- Docker containers only
- Caddy Admin API only
- remote VPS execution over native SSH
- age-encrypted dotenv secrets
- blue/green service deploys
- no daemon, no agent, no Compose compatibility
- no mutable cadock state files on servers

## Commands

```bash
cadock init
cadock config validate
cadock deploy
cadock deploy web --dirty
cadock status web --server web-1
cadock logs web --server web-1 --tail 200 -f
cadock restart web --server web-1
cadock rollback web --server web-1
cadock accessory status redis
cadock docker ps --server web-1 -a
cadock caddy routes --server web-1
```

## Example deploy.yaml

See [`deploy.example.yaml`](deploy.example.yaml).

Use this schema directive at the top of `deploy.yaml`:

```yaml
# yaml-language-server: $schema=.cadock/schema.json
```

Routable services use `caddy.upstream_port`; cadock publishes that container port on a random localhost host port and points Caddy at it:

```yaml
services:
  web:
    image: ghcr.io/leander/myproject:latest
    servers: [web-1]
    caddy:
      upstream_port: 3000
      domains:
        - app.example.com
    env_file: .env.production
    healthcheck:
      path: /health
```

## State

cadock does not write deployment state files to servers. It discovers managed resources from Docker labels and reads the active upstream from Caddy.

## Secrets

Registry tokens and runtime secrets are references, not raw literals:

```yaml
registry:
  password: REGISTRY_TOKEN

secrets:
  file: .cadock/secrets.env.age
  recipients: .cadock/recipients.txt
```

Resolution order:

1. decrypted age secrets key
2. local environment variable
3. error

## SSH

Server `host` may be an IP, DNS name, or OpenSSH config alias:

```yaml
servers:
  web-1:
    host: services
```

cadock uses the native `ssh` binary, so `~/.ssh/config`, ssh-agent, hardware keys, ProxyJump, and known_hosts all work normally.

## Development

```bash
task tidy
task check
task build
```
