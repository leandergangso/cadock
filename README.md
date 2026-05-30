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

1. Create a starter project:

   ```bash
   cadock init
   ```

1. Edit `deploy.yaml`, then add recipients and secrets:

   ```bash
   cadock secret add REGISTRY_TOKEN=supersecret
    # optionally add other recipients
   cadock recipient add age1...
   ```

1. Validate the config:

   ```bash
   cadock config validate
   ```

1. Bootstrap each target server before deploys or tunnels:

   ```bash
   cadock bootstrap <ssh-target> --user <admin-user>
   ```

1. Deploys:

   ```bash
   cadock deploy
   ```

1. Deploy previous versions:

   ```bash
   cadock deploy --tag <image-tag>
   ```

`cadock deploy` and `cadock tunnel` expect Docker and Caddy to already be installed and reachable on the server. Use `cadock bootstrap` first to provision them.
