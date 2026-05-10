# cadock

## Notice

branching off to save reporter and plan logic, but i find it too burdensome to deal with atm.

---

Caddy-native Docker deployment CLI for small VPS setups.

cadock is intentionally narrow:

- Docker containers only
- Caddy Admin API only
- remote VPS execution over native SSH
- age-encrypted dotenv secrets
- zero-downtime blue/green deploys
- no daemon, no agent, no Compose compatibility

## Commands

```bash
cadock bootstrap vps --host root@203.0.113.10 --user deploy
cadock deploy production
cadock deploy --target production
cadock deploy              # interactive target picker
cadock status --target production --service web --server web-1
cadock logs --target production --service web --server web-1 --tail 200 -f
cadock restart --target production --service web --server web-1
cadock schema > deploy.schema.json
```

## Example deploy.yaml

See [`examples/deploy.yaml`](examples/deploy.yaml).

Important fields for routable services:

```yaml
services:
  web:
    image: ghcr.io/leander/myproject:latest
    servers: [web-1]
    port: 3000
    ports: [3001, 3002]
    domains:
      - app.example.com
    env_file: .env.production
    healthcheck:
      path: /health
```

`ports` are the two host ports used for blue/green switching. Caddy points at one of them and cadock switches the upstream using Caddy `@id` paths.

## Secrets

cadock expects target secrets as age-encrypted dotenv files:

```yaml
targets:
  production:
    secrets:
      file: .deploy/production.env.age
      recipients_file: .deploy/production.recipients
```

Registry passwords are references, not raw literals:

```yaml
registry:
  password: GHCR_TOKEN
```

Resolution order:

1. decrypted age secrets key
2. local environment variable
3. error

## SSH

Server `host` may be an IP, DNS name, or an OpenSSH config alias:

```yaml
servers:
  web-1:
    host: services
```

Because cadock uses the native `ssh` binary, this supports `~/.ssh/config`, ssh-agent, hardware keys, ProxyJump, and normal OpenSSH behavior.

## Development

```bash
task tidy
task check
task build
```

This scaffold may need `go mod tidy` locally to generate `go.sum`.
