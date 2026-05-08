# cadock design notes

## SSH-first VPS automation

The local CLI is the control plane. It connects to each VPS over SSH using the user's existing SSH config, agent, known_hosts, and keys via the system `ssh` command for bootstrap tasks.

For Docker operations, cadock uses the Docker Go SDK. Remote Docker hosts are addressed as `ssh://user@host`, using Docker's SSH connection helper. This keeps container lifecycle code typed and avoids parsing `docker` CLI output.

## Bootstrap boundary

`cadock bootstrap vps` is allowed to run privileged setup:

- install Docker
- install Caddy
- enable `caddy-api`
- create deploy user
- add deploy user to the docker group
- create `/opt/cadock`
- configure narrow passwordless sudo for selected caddy-api systemctl commands

Regular deploys should not require root.

## Why Docker labels

Labels are cadock's durable state index. They avoid a central database and survive CLI crashes.

cadock uses labels for:

- project ownership
- target ownership
- service ownership
- server identity
- blue/green color
- active/inactive discovery

Labels should remain internal; users should not have to define them in `deploy.yaml`.

## Caddy Admin API

Caddy runs as `caddy-api` on each VPS. Deployments should talk to the local Caddy Admin API on the VPS. The safest long-term approach is to execute Caddy config updates through the SSH session or a localhost tunnel, not to expose port `2019` publicly.

## Schema philosophy

The YAML should define topology, not app behavior:

- servers
- services
- accessories
- ports
- domains
- env files
- encrypted secrets
- healthchecks

No arbitrary lifecycle hooks in v1.
