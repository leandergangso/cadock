# cadock design notes

## Remote-first execution

cadock is a local CLI. Deploys run over the native `ssh` binary, not through a server daemon or agent.

Remote operations are kept in small Docker and Caddy wrappers. Workflow code should call those wrappers instead of assembling command details inline.

## Bootstrap boundary

Regular deploys should not need root. A prepared server needs:

- Docker available to the deploy user
- Caddy Admin API reachable at `127.0.0.1:2019`
- `curl` available remotely
- a working OpenSSH login from the local machine

## Caddy Admin API and `@id`

Caddy is the public proxy. The Admin API stays private on the VPS; cadock reaches it through SSH using remote `curl`.

cadock owns deterministic Caddy IDs:

- `cadock-<project>-<service>-route`
- `cadock-<project>-<service>-proxy`

First deploy appends the route under `/config/apps/http/servers/srv0/routes`.
Later deploys replace that route by ID and patch `/id/<proxy-id>/upstreams`.

## Deploy Model

Deploy is stateless from cadock's perspective. There are no mutable cadock state files on servers.

For a routable service:

1. build and push a tagged image locally
2. pull the image remotely
3. create a new labeled container
4. publish `caddy.upstream_port` on a random localhost host port
5. wait for the configured healthcheck
6. patch Caddy to the new upstream
7. stop older running containers with matching labels
8. prune retained old containers

Rollback starts the newest stopped labeled container and points Caddy back to its published localhost port.

## Labels

Docker labels are the source of truth for cadock ownership and discovery:

- `cadock.managed`
- `cadock.project`
- `cadock.service`
- `cadock.accessory`
- `cadock.server`
- `cadock.kind`
- `cadock.generation`
- `cadock.image`

## Output

Workflow code returns errors and emits high-level reporter steps. Normal output hides command noise; `--verbose` shows command output.

## Schema

The YAML defines deployment topology:

- registry
- servers
- services
- accessories
- Caddy domains/upstream port
- env files
- age-encrypted secrets
- healthchecks

No arbitrary lifecycle hooks in v1.
