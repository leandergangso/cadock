# deploy.yaml

Cadock's deploy file should feel like a Caddyfile for containers: small common case, good defaults, and advanced options only when needed.

## Minimal service

```yaml
name: myapp

registry:
  server: ghcr.io
  username: leandergangso
  password: REGISTRY_PASSWORD

servers:
  web:
    hosts: [services]

secrets:
  file: .cadock/production.env.age

services:
  api:
    image: leandergangso/my-api
    build: .
    hosts: [web]
    port: 8080
    caddy:
      domains: [api.example.com]
```

## Rules

- `name` is required and becomes the stable project identity.
- `services` are release-managed containers.
- `accessories` are persistent support containers and are not touched by normal deploy.
- `service.port` is the container port. Cadock does not expose blue/green ports in YAML.
- `service.caddy` exists only for public HTTP services.
- `secrets.file` is one age-encrypted dotenv file per deploy file.
- `service.secrets` is the allowlist of secret keys injected into that service.
- Relative host volume paths are rejected.
