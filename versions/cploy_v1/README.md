# caddydeploy

Caddy-native Docker deployment CLI scaffold.

## Current scope

- Cobra CLI
- `deploy.yaml` typed config loading
- target-based deployments
- age encrypted dotenv secret helpers
- Docker SDK wrapper
- JSON Schema generation for editor autocomplete

## Commands

```bash
go run . config print
go run . config print production
go run . schema > deploy.schema.json
go run . secrets encrypt .env.production .deploy/production.env.age --recipient age1...
go run . secrets decrypt .deploy/production.env.age
go run . deploy production
```

## Schema direction

- `services`: release-managed containers deployed every release.
- `accessories`: persistent support containers, updated manually/rarely.
- `targets`: production/staging split with separate servers and secret files.
- app config lives in env files, not inline YAML.
- secrets are age-encrypted dotenv files.
