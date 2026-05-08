# cadock

Caddy-native Docker deployment CLI for VPS-hosted container apps.

## What it does

- Deploys Docker images to one or more VPS servers.
- Uses the Docker API directly, not `docker` shell commands.
- Uses Caddy Admin API for route creation and blue/green traffic switching.
- Uses age-encrypted dotenv files for secrets.
- Generates a JSON Schema for `deploy.yaml` autocomplete.
- Keeps YAML focused on deployment topology, not application lifecycle scripting.

## Current opinionated model

- `targets`: production, staging, etc.
- `servers`: keyed VPS definitions.
- `services`: release-managed containers deployed on every release.
- `accessories`: persistent support containers changed rarely.
- `env_file`: non-secret dotenv config.
- target `secrets`: age-encrypted dotenv config.
- routable services use exactly two published ports for blue/green deploys.

## Quick start

```bash
task build
bin/cadock bootstrap local myproject
bin/cadock schema > deploy.schema.json
bin/cadock config print production
bin/cadock deploy production --dry-run
```

Bootstrap a VPS:

```bash
bin/cadock bootstrap vps > bootstrap-vps.sh
scp bootstrap-vps.sh root@your-vps:/tmp/bootstrap-vps.sh
ssh root@your-vps 'bash /tmp/bootstrap-vps.sh'
```

## Caddy Admin API note

By default Caddy's Admin API listens on `localhost:2019` on the VPS. If you run cadock from your laptop against remote servers, set `caddy_admin` to an address reachable from your machine, preferably over a private network such as Tailscale or WireGuard.

```yaml
servers:
  web-1:
    host: 100.64.0.10
    caddy_admin: http://100.64.0.10:2019
```

## Registry password resolution

Sensitive references such as:

```yaml
registry:
  password: GHCR_TOKEN
```

are resolved as:

1. decrypted target secrets key `GHCR_TOKEN`
2. local environment variable `GHCR_TOKEN`
3. error

Raw password fallback is intentionally not supported.
