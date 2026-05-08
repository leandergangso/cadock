# cadock design notes

## Remote-first execution

`cadock` is a local CLI. Deploys run against VPS hosts over the native `ssh` binary, not against local Docker.

This deliberately preserves OpenSSH behavior: `~/.ssh/config` aliases, ssh-agent, ProxyJump, hardware keys, known_hosts and user-specific SSH options all work without reimplementation.

Remote Docker and Caddy operations are centralized in `internal/remote`. The deploy engine never builds raw shell commands directly.

## Bootstrap boundary

`cadock bootstrap vps` is the only command expected to need elevated privileges. It should be run as a sudo-capable account and prepares the host for future passwordless deploys:

- install Docker
- install Caddy
- enable `caddy-api`
- load a minimal JSON Caddy config
- create/configure the deploy user
- add deploy user to the `docker` group
- create `/opt/<project>` and `.cadock` state directory
- configure narrow passwordless sudo for selected Caddy service commands

Regular deploys should run as the deploy user and should not require root.

## Caddy Admin API and `@id`

Caddy is the only public proxy. The Admin API stays private on the VPS at `localhost:2019`; `cadock` calls it through SSH using remote `curl`.

cadock owns deterministic Caddy objects:

- `cadock-<project>-<target>-<service>-route`
- `cadock-<project>-<target>-<service>-proxy`

First deploy inserts the route under `/config/apps/http/servers/srv0/routes`.
Subsequent deploys patch `/id/<proxy-id>/upstreams` to switch traffic without reloading or rewriting the entire Caddy config.

## Zero-downtime deployment

For routable services, each service defines two host ports:

```yaml
ports: [3001, 3002]
```

Deploy flow:

1. read remote deploy state
2. pick inactive slot
3. pull image
4. start new container on inactive port
5. wait for healthcheck
6. patch Caddy upstream by `@id`
7. write remote state
8. drain old container
9. clean up retained containers

The old container is not stopped until the new container is healthy and Caddy has switched traffic.

## State model

State is split deliberately:

- Docker labels are immutable ownership/index metadata.
- A small remote JSON state file is mutable deployment state.

Labels identify containers that cadock owns:

- `cadock.managed`
- `cadock.project`
- `cadock.target`
- `cadock.service`
- `cadock.server`
- `cadock.slot`
- `cadock.generation`
- `cadock.image`

The remote state file stores the current active container per target/service/server:

```text
/opt/<project>/.cadock/state-<target>.json
```

This avoids pretending Docker labels are mutable while still keeping the CLI stateless from the local machine's perspective.

## Output model

The deploy engine emits durable high-level steps. Normal output hides command noise; warnings/errors are persisted at the end. `--verbose` shows remote command output.

The UI layer lives in `internal/ui`. Deploy logic returns structured errors and should not depend on terminal rendering details.

## Schema philosophy

The YAML defines deployment topology, not application behavior:

- targets
- servers
- services
- accessories
- ports
- domains
- env files
- age-encrypted secrets
- healthchecks

No arbitrary lifecycle hooks in v1.
