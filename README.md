# cadock

Cadock is a small CLI for deploying Docker containers to remote VPS hosts through SSH and the Caddy admin API.

It is intentionally narrow:

- Docker containers only
- Caddy Admin API only
- native SSH only
- age-encrypted secrets
- no daemon
- no agent
- no Compose compatibility
- no deployment state files on servers

## Quick Start

1. Create a starter project:

   ```bash
   cadock init --name myapp
   ```

2. Fill in `deploy.yaml` and create your recipients:

   ```bash
   cadock recipient add age1...
   cadock secret add REGISTRY_TOKEN=supersecret
   ```

3. Validate the config:

   ```bash
   cadock config validate
   ```

4. Deploy:

   ```bash
   cadock deploy
   ```

## Example Config

`cadock init` creates a starter `deploy.yaml`. A minimal hand-written example looks like this:

```yaml
# yaml-language-server: $schema=.cadock/schema.json

name: myapp

registry:
  server: ghcr.io
  username: your-username
  password: REGISTRY_TOKEN

servers:
  api:
    host: server-ip
  web:
    host: ssh-alias

secrets:
  file: .cadock/secrets.env.age
  recipients: .cadock/recipients.txt

services:
  myapi:
    image: namespace/image
    build:
      context: .
      dockerfile: Dockerfile
    servers: [api, web]
    caddy:
      domains: [api.example.com]
      upstream_port: 8080
      healthcheck:
        path: /up
```

Optional accessory containers can be added under `accessories`.

## How Deploy Works

Cadock deploys by discovering and managing resources directly:

- local build happens through Docker
- registry login uses a secret key, not a raw password literal
- remote hosts are reached through native `ssh`
- service containers are labeled and discovered from Docker
- public services are routed through Caddy on the remote host

For routable services, `caddy.upstream_port` is the container port Cadock exposes locally and points Caddy at.

## Secrets

Registry credentials and runtime secrets are references, not plaintext values:

```yaml
registry:
  password: REGISTRY_TOKEN

secrets:
  file: .cadock/secrets.env.age
  recipients: .cadock/recipients.txt
```

Resolution order:

1. decrypted age secrets file
2. local environment variable
3. error

`cadock init` seeds an empty `REGISTRY_TOKEN` entry in the encrypted secret file so the expected key is visible from the start.

## SSH

Server `host` may be an IP, DNS name, or OpenSSH config alias:

```yaml
servers:
  api:
    host: services
```

Cadock uses the native `ssh` binary, so `~/.ssh/config`, ssh-agent, hardware keys, ProxyJump, and known_hosts all work normally.

`cadock bootstrap` and `cadock tunnel` both accept `--ssh` and optional `--ssh-port`.

## Notes

- Cadock does not keep deployment state on the server.
- Redeploys are idempotent through Docker labels and the live Caddy config.
- `cadock logs` defaults to `--tail 200`.
- `cadock bootstrap` is intentionally minimal and does not try to be a general server-hardening tool.

## Development

```bash
task tidy
task check
task build
```
