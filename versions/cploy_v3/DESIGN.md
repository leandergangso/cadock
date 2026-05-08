# cadock design notes

## Non-goals

- No Docker Compose support in v1.
- No generic lifecycle hooks.
- No framework-specific release/migration commands.
- No pluggable proxy abstraction. Caddy only.
- No plaintext secret literals for sensitive fields.

## Schema rules

- YAML describes deployment topology.
- Application config belongs in dotenv files.
- Secret config belongs in age-encrypted dotenv files.
- `services` are deployed every release.
- `accessories` are persistent support containers, updated manually or rarely.
- Services with `domains` must define exactly two host `ports` for blue/green switching.

## Deploy algorithm

For each service/server pair:

1. Resolve target secrets.
2. Resolve registry credentials.
3. Pull the image through Docker API.
4. Choose inactive color: blue or green.
5. Remove stale inactive container.
6. Create and start new container on the inactive host port.
7. Wait for healthcheck.
8. Upsert Caddy route through Admin API.
9. Drain.
10. Remove old active container.

## Caddy Admin API

cadock uses Caddy JSON config and stable `@id` route IDs.

Route IDs use:

```text
cadock-<project>-<target>-<service>
```

## Secrets

`registry.password: GHCR_TOKEN` means:

1. find `GHCR_TOKEN` in decrypted target secrets
2. else find `GHCR_TOKEN` in local environment
3. else fail

No raw secret fallback.
