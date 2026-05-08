# Architecture

Cadock keeps the internal architecture intentionally small.

```text
cmd      Cobra commands and flags
engine   command logic and plan construction
plan     sequential step execution with undo support
run      local and SSH script execution
docker   thin Docker CLI helpers over run.Runner
caddy    thin Caddy Admin API helpers over run.Runner
deploy   deploy.yaml schema/load/defaults/validate/schema
secret   age and dotenv helpers
ui       user-facing output and plan reporter
```

## Execution model

Commands build a plan and execute it through `plan.Executor`.

The plan package owns step lifecycle:

- start
- output
- warning
- success
- failure
- undo on failure

The UI package owns terminal rendering.

## Runners

The `run` package has one small interface:

```go
type Runner interface {
    Run(ctx context.Context, script string, opts ...Option) (Result, error)
}
```

`run.Local` executes locally. `run.SSH` executes through the native OpenSSH binary so
`~/.ssh/config`, ssh-agent, hardware keys, ProxyJump, and ControlMaster work naturally.

## Caddy

Caddy is assumed to run as the `caddy-api` systemd service. Cadock talks to the local
Admin API on each host over SSH.

Caddy route objects should use stable `@id` values. Cadock should patch owned upstreams
instead of replacing entire configs.

## Ports

Public services expose their container port on localhost-only host ports managed by Cadock.
Caddy proxies to `127.0.0.1:<port>`. Background workers do not publish ports.

## Secrets

Age-encrypted secrets live in Git. Plaintext secrets should only exist transiently during
deploy or inside Docker container runtime config.
