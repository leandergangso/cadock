#!/usr/bin/env bash

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
IMAGE="${IMAGE:-images:debian/12/cloud}"
VM="${VM:-cadock-smoke-$(date +%s)}"
APP_DOMAIN="${APP_DOMAIN:-app.test}"
REGISTRY_PORT="${REGISTRY_PORT:-5000}"
REGISTRY_USER="${REGISTRY_USER:-cadock}"
REGISTRY_PASSWORD="${REGISTRY_PASSWORD:-cadock}"
INCUS_NETWORK="${INCUS_NETWORK:-default}"
WORKDIR="$(mktemp -d)"
SSH_KEY="$WORKDIR/id_ed25519"
SSH_OPTS=(
  -i "$SSH_KEY"
  -o BatchMode=yes
  -o StrictHostKeyChecking=no
  -o UserKnownHostsFile=/dev/null
  -o ConnectTimeout=10
)

cleanup() {
  set +e
  if [ -n "${TUNNEL_PID:-}" ]; then
    kill "$TUNNEL_PID" >/dev/null 2>&1 || true
  fi
  if incus info "$VM" >/dev/null 2>&1; then
    incus delete --force "$VM" >/dev/null 2>&1 || true
  fi
  rm -rf "$WORKDIR"
}

fail() {
  echo "error: $*" >&2
  exit 1
}

wait_for_vm() {
  echo "Waiting for VM..."
  for _ in $(seq 1 90); do
    if incus exec "$VM" -- true >/dev/null 2>&1; then
      return 0
    fi
    sleep 2
  done
  fail "VM did not become ready"
}

vm_ip() {
  incus list "$VM" -c 4 --format csv | grep -oE '([0-9]{1,3}\.){3}[0-9]{1,3}' | head -n1
}

ssh_vm() {
  local ip
  ip="$(vm_ip)"
  ssh "${SSH_OPTS[@]}" "root@$ip" "$@"
}

retry() {
  local tries="$1"
  local delay="$2"
  shift 2

  for _ in $(seq 1 "$tries"); do
    if "$@"; then
      return 0
    fi
    sleep "$delay"
  done

  return 1
}

ensure_network() {
  if ! incus network show "$INCUS_NETWORK" >/dev/null 2>&1; then
    incus network create "$INCUS_NETWORK" \
      ipv4.address=10.42.0.1/24 \
      ipv4.nat=true \
      ipv4.dhcp=true \
      ipv6.address=none
  fi

  if ! incus profile device set default eth0 network "$INCUS_NETWORK" >/dev/null 2>&1; then
    incus profile device add default eth0 nic network="$INCUS_NETWORK" name=eth0
  fi
}

start_vm() {
  if [ ! -f "$SSH_KEY.pub" ]; then
    ssh-keygen -t ed25519 -N "" -f "$SSH_KEY" >/dev/null
  fi

  pubkey="$(cat "$SSH_KEY.pub")"
  cloud="$WORKDIR/cloud-init.yaml"

  cat >"$cloud" <<EOF
#cloud-config
disable_root: false
ssh_pwauth: false

users:
  - name: root
    lock_passwd: true
    ssh_authorized_keys:
      - $pubkey

package_update: true
packages:
  - openssh-server
  - curl
  - git
  - ca-certificates
  - apache2-utils

runcmd:
  - [sh, -lc, "mkdir -p /root/.ssh && chmod 700 /root/.ssh"]
  - [sh, -lc, "chmod 600 /root/.ssh/authorized_keys || true"]
  - [sh, -lc, "systemctl enable --now ssh || systemctl enable --now sshd"]
EOF

  ensure_network

  incus launch "$IMAGE" "$VM" \
    --vm \
    --ephemeral \
    -c limits.cpu=2 \
    -c limits.memory=4GiB \
    -d root,size=40GiB \
    -c cloud-init.user-data="$(cat "$cloud")"

  wait_for_vm
  incus exec "$VM" -- cloud-init status --wait >/dev/null 2>&1 || true
}

install_docker() {
  ssh_vm bash -lc '
    export DEBIAN_FRONTEND=noninteractive
    apt-get update
    apt-get install -y docker.io
    systemctl enable --now docker
    docker info >/dev/null
  '
}

install_caddy() {
  ssh_vm bash -lc '
    export DEBIAN_FRONTEND=noninteractive
    apt-get update
    apt-get install -y debian-keyring debian-archive-keyring apt-transport-https curl gpg
    curl -1sLf https://dl.cloudsmith.io/public/caddy/stable/gpg.key | gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
    curl -1sLf https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt | tee /etc/apt/sources.list.d/caddy-stable.list >/dev/null
    chmod o+r /usr/share/keyrings/caddy-stable-archive-keyring.gpg
    chmod o+r /etc/apt/sources.list.d/caddy-stable.list
    apt-get update
    apt-get install -y caddy
    systemctl disable --now caddy >/dev/null 2>&1 || true
    systemctl enable caddy-api
    systemctl restart caddy-api
    curl -fsS http://127.0.0.1:2019/config/ >/dev/null
  '
}

start_registry() {
  ssh_vm bash -lc "
    set -euo pipefail
    docker rm -f cadock-registry >/dev/null 2>&1 || true
    mkdir -p /root/registry-auth
    htpasswd -Bbn '$REGISTRY_USER' '$REGISTRY_PASSWORD' >/root/registry-auth/htpasswd
    docker run -d --restart unless-stopped --name cadock-registry \
      -p 127.0.0.1:${REGISTRY_PORT}:5000 \
      -v /root/registry-auth:/auth \
      -e REGISTRY_AUTH=htpasswd \
      -e REGISTRY_AUTH_HTPASSWD_REALM='Registry Realm' \
      -e REGISTRY_AUTH_HTPASSWD_PATH=/auth/htpasswd \
      registry:2
  "
}

start_tunnel() {
  local ip
  ip="$(vm_ip)"
  ssh "${SSH_OPTS[@]}" -N -L "${REGISTRY_PORT}:127.0.0.1:${REGISTRY_PORT}" "root@$ip" >/dev/null 2>&1 &
  TUNNEL_PID=$!
}

wait_for_registry() {
  retry 30 2 curl -fsS -u "${REGISTRY_USER}:${REGISTRY_PASSWORD}" "http://127.0.0.1:${REGISTRY_PORT}/v2/" >/dev/null
}

prepare_app() {
  local appdir="$WORKDIR/app"
  mkdir -p "$appdir"

  cat >"$appdir/Dockerfile" <<EOF
FROM nginx:alpine
COPY index.html /usr/share/nginx/html/index.html
EOF
  printf '%s\n' "$1" >"$appdir/index.html"
}

write_config() {
  local config="$WORKDIR/deploy.yaml"
  local ip
  ip="$(vm_ip)"

  cat >"$config" <<EOF
# yaml-language-server: \$schema=.cadock/schema.json
name: cadock-smoke
registry:
  server: localhost:${REGISTRY_PORT}
  username: ${REGISTRY_USER}
  password: REGISTRY_PASSWORD
servers:
  smoke:
    host: ${ip}
    user: root
services:
  app:
    image: smoke/app
    build:
      context: ${WORKDIR}/app
    servers:
      - smoke
    caddy:
      domains:
        - ${APP_DOMAIN}
      upstream_port: 80
      https_redirect: false
      healthcheck:
        path: /
EOF
}

build_cadock() {
  (cd "$ROOT" && go build -trimpath -o "$WORKDIR/cadock" ./cmd/cli)
}

deploy_version() {
  local label="$1"
  "$WORKDIR/cadock" deploy --dirty --config "$WORKDIR/deploy.yaml" app >/dev/null
  echo "Deployed ${label}"
}

fetch_app() {
  local ip
  ip="$(vm_ip)"
  curl -fsS --resolve "${APP_DOMAIN}:80:${ip}" "http://${APP_DOMAIN}/"
}

app_has_version() {
  local expected="$1"
  [ "$(fetch_app)" = "$expected" ]
}

main() {
  command -v incus >/dev/null 2>&1 || fail "incus is required"
  command -v ssh >/dev/null 2>&1 || fail "ssh is required"
  command -v curl >/dev/null 2>&1 || fail "curl is required"

  trap cleanup EXIT

  start_vm
  install_docker
  install_caddy
  start_registry
  start_tunnel
  wait_for_registry
  build_cadock

  prepare_app "v1"
  write_config
  deploy_version "v1"
  retry 30 2 app_has_version v1

  prepare_app "v2"
  deploy_version "v2"
  retry 30 2 app_has_version v2
  echo "smoke test completed"
}

main "$@"
