# cadock design notes

## SSH-first VPS automation

The local CLI is the control plane. It connects to each VPS over SSH using the user's existing SSH config, agent, known_hosts, and keys via the system `ssh` command.

Docker operations are executed with the remote `docker` CLI through the SSH session. This avoids exposing the Docker socket and avoids Docker SDK transport/version complexity. Command construction is centralized in `internal/remote` so shelling out does not leak across the codebase.

## Bootstrap boundary

`cadock bootstrap vps` is allowed to run privileged setup:

- install Docker
- install Caddy
- enable `caddy-api`
- load a minimal API-native Caddy config
- create deploy user
- add deploy user to the docker group
- create `/opt/cadock`
- configure narrow passwordless sudo for selected caddy-api systemctl commands

Regular deploys should not require root.

## Caddy Admin API and @id

Caddy runs as `caddy-api` on each VPS. Deployments talk to the local Caddy Admin API on the VPS by executing `curl` through SSH. The admin API is not exposed publicly.

cadock owns deterministic Caddy objects:

- `cadock-<project>-<target>-<service>-route`
- `cadock-<project>-<target>-<service>-proxy`

First deploy inserts the route under `/config/apps/http/servers/srv0/routes`.
Subsequent deploys patch `/id/<proxy-id>/upstreams` to switch traffic.

## Output model

The deploy engine emits coarse, durable steps:

- docker login
- pull image
- discover active slot
- start inactive slot
- wait healthy
- switch Caddy upstream
- drain old slot

Warnings and errors are persisted at the bottom of the terminal output. Verbose mode shows remote command output.

## Why Docker labels

Labels are cadock's durable state index. They avoid a central database and survive CLI crashes.

cadock uses labels for:

- project ownership
- target ownership
- service ownership
- server identity
- blue/green color
- active/inactive discovery

Labels remain internal; users do not define them in `deploy.yaml`.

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
