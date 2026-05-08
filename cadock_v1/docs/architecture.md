# Architecture

Cadock keeps the internals rigid but simple.

```text
cmd      parses CLI flags and calls engine
engine   builds plans for deploy/bootstrap/status/etc
plan     executes steps with cleanup, rollback, and reporter events
ui       renders plan events and interactive prompts
remote   runs scripts locally or over native SSH
docker   builds Docker commands on top of remote.Runner
caddy    calls Caddy Admin API on top of remote.Runner
deploy   owns deploy.yaml structs, loading, validation, and JSON Schema
secret   owns age/dotenv loading and secret reference resolution
git      owns git SHA and dirty-tree detection
system   owns VPS bootstrap steps
```

## Important boundaries

- `remote` knows how to run scripts. It does not know Docker or Caddy.
- `docker` knows Docker commands. It does not know SSH details.
- `caddy` knows Caddy Admin API JSON and `@id` paths. It does not know deploy flow.
- `engine` decides which steps exist and how they fit together.
- `plan` decides how steps are executed and how cleanup/rollback works.
- `ui` decides how execution looks in the terminal.

## Secrets

Secrets are decrypted locally and sent to the VPS through SSH stdin. Cadock should not put secret values in command arguments, logs, Caddy config, or persistent state files.

## State

Cadock is intended to be mostly stateless on the VPS. It derives active state from Caddy upstreams and Docker names/labels.

Persistent VPS state should be limited to:

- Docker containers
- Docker images
- Docker volumes
- Docker networks
- Caddy JSON config

Temporary env files are written under `${XDG_RUNTIME_DIR:-/tmp}/cadock` and removed immediately after container creation.
