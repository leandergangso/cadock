# cadock

Caddy-native Docker deployment CLI scaffold.

## Direction

- `cmd/cadock/main.go` is the binary entrypoint.
- Cobra commands live in `internal/cmd`.
- `internal/deploy` is the typed `deploy.yaml` package.
- `internal/config` is cadock's own CLI/runtime config loaded with `env/v11`.
- Secrets are age-encrypted dotenv files.
- Caddy is managed through the Admin API, not Caddyfile.
- Docker is accessed through the Go SDK, not shell commands.
- Taskfile is used instead of Make.

## Commands

```bash
task build
task schema
go run ./cmd/cadock bootstrap local myproject
go run ./cmd/cadock bootstrap vps > bootstrap-vps.sh
go run ./cmd/cadock config print production
go run ./cmd/cadock secrets encrypt-target production .deploy/production.env.example
go run ./cmd/cadock deploy production
```

## Config model

- `targets`: production/staging split.
- `servers`: keyed VPS definitions. Services target server keys.
- `services`: release-managed containers deployed every release.
- `accessories`: persistent support containers, changed rarely.
- `env_file`: non-secret dotenv config.
- `secrets.file`: age-encrypted dotenv secrets.

## Registry password resolution

Sensitive references such as `registry.password: GHCR_TOKEN` should resolve from:

1. decrypted target secrets
2. local environment
3. error

Raw password fallback is intentionally avoided.
