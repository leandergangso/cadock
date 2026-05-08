# cadock

Caddy-native Docker deployment CLI for VPS-hosted container apps.

## What it does

- Deploys Docker images to one or more VPS servers over native SSH.
- Uses the remote `docker` CLI on the VPS; no public Docker socket and no local daemon dependency.
- Uses Caddy Admin API through localhost on the VPS.
- Uses stable Caddy `@id` values and `/id/<id>` paths for route/proxy updates.
- Uses age-encrypted dotenv files for secrets.
- Generates a JSON Schema for `deploy.yaml` autocomplete.
- Keeps YAML focused on deployment topology, not lifecycle scripting.

## Quick start

```bash
task build
bin/cadock bootstrap local myproject
bin/cadock schema > deploy.schema.json
bin/cadock config print production
bin/cadock deploy production --dry-run
```

Interactive target picker:

```bash
bin/cadock deploy
```

Direct flags for scripts/CI:

```bash
bin/cadock deploy --target production
bin/cadock logs --target production --service web --server web-1 --tail 200 --follow
bin/cadock status --target production --service web --server web-1
bin/cadock restart --target production --service web --server web-1
```

## Bootstrap a VPS

```bash
bin/cadock bootstrap vps --host 203.0.113.10 --user root --deploy-user deploy --email you@example.com
```

This SSHes to the server and:

- installs Docker
- installs Caddy
- enables `caddy-api`
- loads a minimal API-native Caddy JSON config
- creates/configures a deploy user
- adds the deploy user to the Docker group
- creates `/opt/cadock`
- installs narrow passwordless sudo rules for `caddy-api` service management

To only print the script:

```bash
bin/cadock bootstrap vps --print > bootstrap-vps.sh
```

## Remote execution model

`cadock deploy <target>` connects to every configured VPS using the native `ssh` binary.
That means `~/.ssh/config`, host aliases, ssh-agent, hardware keys, ProxyJump, and OpenSSH options work without reimplementation.

Example SSH config:

```sshconfig
Host services
  HostName 203.0.113.10
  User deploy
  IdentityFile ~/.ssh/id_ed25519
  AddKeysToAgent yes
```

Then `deploy.yaml` can use:

```yaml
servers:
  web-1:
    host: services
```

## Zero downtime deploys

For routable services, cadock uses two localhost host ports:

```yaml
services:
  web:
    port: 3000
    ports: [3001, 3002]
```

Deploy flow:

1. Pull image on the VPS.
2. Discover active blue/green slot using internal Docker labels.
3. Start inactive slot on the inactive host port.
4. Wait for healthcheck.
5. Patch Caddy using `@id` endpoints.
6. Wait `drain_timeout`.
7. Remove old slot.

Caddy is the only public proxy.

## Caddy `@id` convention

cadock creates deterministic IDs:

```text
cadock-<project>-<target>-<service>-route
cadock-<project>-<target>-<service>-proxy
```

The route owns domains and the proxy owns upstreams. Normal deploys mutate:

```text
/id/cadock-myproject-production-web-proxy/upstreams
```

not the whole Caddy config.

## Why labels exist

cadock applies internal Docker labels to managed containers. They are not user-facing config.

They are used to discover state safely:

- which containers belong to a project/target/service/server
- which color is currently active during blue/green deploys
- which old containers can be cleaned up
- which containers must not be touched

Container names alone are not enough once you have retries, rollback, retained containers, and multiple targets. Labels are the simplest durable state store Docker already provides.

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
