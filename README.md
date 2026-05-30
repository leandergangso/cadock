# cadock

Cadock is a CLI for deploying Docker containers to remote VPS hosts over SSH, with Caddy handling public routing on the server.

## Install

Install the CLI with Go:

```bash
go install github.com/leandergangso/cadock/cmd/cadock@latest
```

Or build it locally from a checkout:

```bash
task build
```

## Getting Started

1. Create a starter project.

   ```bash
   cadock init
   ```

1. Add secrets and recipients.

   ```bash
   cadock secret add REGISTRY_TOKEN=supersecret
   cadock recipient add age1...
   ```

1. Validate the config.

   ```bash
   cadock config validate
   ```

1. Bootstrap each server once before `deploy` or `tunnel`.

   ```bash
   cadock bootstrap <ssh-target> --user <admin-user>
   ```

1. Deploy the current image set.

   ```bash
   cadock deploy
   ```

1. Deploy an existing image tag.

   ```bash
   cadock deploy --tag <image-tag>
   ```

1. Expose a local app through a temporary tunnel.

   ```bash
   cadock tunnel <ssh-target> --domain example.com --local 3000 --remote 8080
   ```

`cadock deploy` and `cadock tunnel` expect Docker and Caddy to already be installed and reachable on the server. Run `cadock bootstrap` first to provision them.
