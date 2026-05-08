# Architecture

Cadock keeps the implementation concrete and boring.

## Packages

- `internal/cmd`: Cobra commands and CLI flags.
- `internal/deploy`: `deploy.yaml` structs, loading, validation, and JSON Schema.
- `internal/run`: one command execution package with `Local` and `SSH` runners.
- `internal/plan`: sequential plans, steps, conditions, optional steps, cleanup, and rollback.
- `internal/ui`: terminal reporting and minimal prompts.
- `internal/docker`: Docker CLI helpers over `run.Runner`.
- `internal/caddy`: Caddy Admin API helpers over `run.Runner`.
- `internal/engine`: readable orchestration code that creates and executes plans.
- `internal/secret`: age/dotenv/secret resolution helpers.
- `internal/git`: small git wrapper using `run.Local`.
- `internal/system`: bootstrap scripts for Docker and Caddy.

## Design choices

The project intentionally avoids factories, plugin systems, generic config packages, and broad interfaces.

The two main seams are:

- `run.Runner`, because commands can run locally or over SSH.
- `plan.Reporter`, because plan execution should not know about terminal rendering.

Everything else is mostly concrete structs and functions.
