# cadock design notes

## SSH-first VPS automation

The local CLI is the control plane. It connects to each VPS over SSH using the user's existing SSH config, agent, known_hosts, and keys via the system `ssh` command for bootstrap tasks.

For Docker operations, cadock uses the Docker Go SDK. Remote Docker hosts are addressed as `ssh://user@host`, using Docker's SSH connection helper. This keeps container lifecycle code typed and avoids parsing `docker` CLI output.

## Bootstrap boundary

`cadock bootstrap vps` is allowed to run privileged setup:

- install Docker
- install Caddy
- enable `caddy-api`
- create deploy user
- add deploy user to the docker group
- create `/opt/cadock`
- configure narrow passwordless sudo for selected caddy-api systemctl commands

Regular deploys should not require root.

## Why Docker labels

Labels are cadock's durable state index. They avoid a central database and survive CLI crashes.

cadock uses labels for:

- project ownership
- target ownership
- service ownership
- server identity
- blue/green color
- active/inactive discovery

Labels should remain internal; users should not have to define them in `deploy.yaml`.

## Caddy Admin API

Caddy runs as `caddy-api` on each VPS. Deployments should talk to the local Caddy Admin API on the VPS. The safest long-term approach is to execute Caddy config updates through the SSH session or a localhost tunnel, not to expose port `2019` publicly.

## Schema philosophy

The YAML should define topology, not app behavior:

- servers
- services
- accessories
- ports
- domains
- env files
- encrypted secrets
- healthchecks

No arbitrary lifecycle hooks in v1.

## Remote execution model

`cadock deploy <target>` runs against the VPS over SSH. It does not talk to the local Docker daemon unless the configured server points to localhost.

The SSH layer intentionally shells out to the native `ssh` binary instead of reimplementing OpenSSH in Go. This gives cadock support for:

- `~/.ssh/config` host aliases
- `Host services` style aliases in `deploy.yaml`
- ssh-agent
- hardware keys
- `ProxyJump`
- `IdentityAgent`
- `AddKeysToAgent`
- custom OpenSSH options

Example:

```sshconfig
Host services
  HostName 203.0.113.10
  User deploy
  IdentityFile ~/.ssh/id_ed25519
  AddKeysToAgent yes
```

Then deploy YAML can simply use:

```yaml
servers:
  web-1:
    host: services
```

Deploy flow per routable service:

1. SSH to server.
2. `docker login` using the registry secret.
3. `docker pull` the configured image.
4. Detect active blue/green container using internal Docker labels.
5. Start the inactive slot on the inactive host port.
6. Healthcheck from inside the VPS against `127.0.0.1:<slot-port>`.
7. Load the Caddy JSON config into `http://localhost:2019/load` from inside the VPS.
8. Wait `drain_timeout`.
9. Remove the previous slot container.

Caddy Admin API remains bound to localhost on the VPS. cadock reaches it through SSH by executing `curl` on the server, not by exposing the API publicly.
