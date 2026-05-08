# cadock

Caddy-native Docker deployment CLI for VPS-hosted container apps.

## What it does

- Deploys Docker images to one or more VPS servers.
- Connects to servers over SSH.
- Uses Docker API for container lifecycle; remote Docker uses Docker's SSH connection helper.
- Uses Caddy Admin API for route creation and blue/green traffic switching.
- Uses age-encrypted dotenv files for secrets.
- Generates a JSON Schema for `deploy.yaml` autocomplete.
- Keeps YAML focused on deployment topology, not lifecycle scripting.

## Why labels exist

cadock applies internal Docker labels to managed containers. They are not user-facing config.

They are used to discover state safely:

- which containers belong to a project/target/service/server
- which color is currently active during blue/green deploys
- which old containers can be cleaned up
- which containers must not be touched

Container names alone are not enough once you have retries, rollback, retained containers, and multiple targets. Labels are the simplest durable state store Docker already provides.

## Quick start

```bash
task build
bin/cadock bootstrap local myproject
bin/cadock schema > deploy.schema.json
bin/cadock config print production
bin/cadock deploy production --dry-run
```

Bootstrap a VPS directly over SSH:

```bash
bin/cadock bootstrap vps --host 203.0.113.10 --user root --deploy-user deploy
```

This installs Docker and Caddy, enables `caddy-api`, creates a deploy user, gives the deploy user Docker access, creates `/opt/cadock`, and installs a narrow sudoers file for restarting/statusing `caddy-api`.

To only print the script:

```bash
bin/cadock bootstrap vps --print > bootstrap-vps.sh
```

## Current model

- `targets`: production, staging, etc.
- `servers`: keyed VPS definitions.
- `services`: release-managed containers deployed every release.
- `accessories`: persistent support containers changed rarely.
- `env_file`: non-secret dotenv config.
- target `secrets`: age-encrypted dotenv config.
- routable services use exactly two published localhost ports for blue/green deploys.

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
