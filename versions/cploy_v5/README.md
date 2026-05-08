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

## Remote execution model

`cadock deploy <target>` runs against the VPS over SSH. It does not talk to the local Docker daemon unless the configured server points to localhost.

The SSH layer intentionally shells out to the native `ssh` binary instead of reimplementing OpenSSH in Go. This gives cadock support for:

- `~/.ssh/config` host aliases
- `Host services` style aliases in `deploy.yaml`
- ssh-agent
- hardware keys
- `ProxyJump`
- `IdentityAgent`
- `AddKeysToAgent`
- custom OpenSSH options

Example:

```sshconfig
Host services
  HostName 203.0.113.10
  User deploy
  IdentityFile ~/.ssh/id_ed25519
  AddKeysToAgent yes
```

Then deploy YAML can simply use:

```yaml
servers:
  web-1:
    host: services
```

Deploy flow per routable service:

1. SSH to server.
2. `docker login` using the registry secret.
3. `docker pull` the configured image.
4. Detect active blue/green container using internal Docker labels.
5. Start the inactive slot on the inactive host port.
6. Healthcheck from inside the VPS against `127.0.0.1:<slot-port>`.
7. Load the Caddy JSON config into `http://localhost:2019/load` from inside the VPS.
8. Wait `drain_timeout`.
9. Remove the previous slot container.

Caddy Admin API remains bound to localhost on the VPS. cadock reaches it through SSH by executing `curl` on the server, not by exposing the API publicly.
