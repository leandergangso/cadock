#!/usr/bin/env bash

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
VPS_SCRIPT="$ROOT/hacks/vps.sh"
CADOCK_BIN=""

SCRATCH="$(mktemp -d)"
VM_BASE="$SCRATCH/vms"
PROJECT_DIR="$SCRATCH/project"
REGISTRY_NAME="cadock-smoke-registry"
REGISTRY_PORT="5001"

cleanup() {
	set +e
	docker rm -f "$REGISTRY_NAME" >/dev/null 2>&1 || true
	BASE_DIR="$VM_BASE" "$VPS_SCRIPT" stop all >/dev/null 2>&1 || true
	rm -rf "$SCRATCH"
}

trap cleanup EXIT

require() {
	command -v "$1" >/dev/null 2>&1 || {
		echo "error: $1 is required" >&2
		exit 1
	}
}

vm_ports() {
	local file
	for file in "$VM_BASE"/instances/*/port; do
		[ -f "$file" ] || continue
		tr -d '\n' <"$file"
		printf '\n'
	done
}

ssh_cmd() {
	local port="$1"
	local cmd="${2:-}"
	ssh \
		-i "$HOME/.ssh/id_ed25519" \
		-o BatchMode=yes \
		-o ConnectTimeout=5 \
		-o StrictHostKeyChecking=no \
		-o UserKnownHostsFile=/dev/null \
		-p "$port" \
		"${USER}@127.0.0.1" \
		"$cmd"
}

check_caddy_config() {
	local port="$1"
	local expected="$2"
	ssh_cmd "$port" "curl -fsS http://localhost:2019/config/ | grep -Fq \"$expected\""
}

start_vm() {
	BASE_DIR="$VM_BASE" "$VPS_SCRIPT" start >/dev/null
}

require docker
require go
require ssh

echo "==> starting registry" >&2
docker run -d --rm --name "$REGISTRY_NAME" -p "127.0.0.1:$REGISTRY_PORT:5000" registry:2 >/dev/null

echo "==> starting VMs" >&2
start_vm
start_vm

mapfile -t VM_PORTS < <(vm_ports | sort -n)
if [ "${#VM_PORTS[@]}" -lt 2 ]; then
	echo "error: expected two VM ports" >&2
	exit 1
fi

echo "==> building cadock" >&2
CADOCK_BIN="$SCRATCH/cadock"
(cd "$ROOT" && go build -o "$CADOCK_BIN" ./cmd/cadock)

echo "==> preparing project" >&2
mkdir -p "$PROJECT_DIR"
cd "$PROJECT_DIR"

"$CADOCK_BIN" init --force >/dev/null
cat > Dockerfile <<'EOF'
FROM python:3.11-alpine
WORKDIR /app
COPY app.py /app/app.py
CMD ["python", "/app/app.py"]
EOF

cat > app.py <<'EOF'
from http.server import BaseHTTPRequestHandler, HTTPServer


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path == "/up":
            self.send_response(200)
            self.end_headers()
            self.wfile.write(b"ok\n")
            return
        if self.path == "/":
            self.send_response(200)
            self.end_headers()
            self.wfile.write(b"cadock smoke test\n")
            return
        self.send_response(404)
        self.end_headers()

    def log_message(self, *_args):
        pass


if __name__ == "__main__":
    HTTPServer(("0.0.0.0", 8080), Handler).serve_forever()
EOF

cat > deploy.yaml <<EOF
registry:
  server: 127.0.0.1:$REGISTRY_PORT
  username: smoke
  password: REGISTRY_TOKEN

caddy:
  on_demand_tls: {}

servers:
  vm1:
    host: 127.0.0.1
    port: ${VM_PORTS[0]}
    user: $USER
  vm2:
    host: 127.0.0.1
    port: ${VM_PORTS[1]}
    user: $USER

secrets:
  file: .cadock/secrets.env.age
  recipients: .cadock/recipients.txt

services:
  demo:
    image: demo/smoke
    build:
      context: .
      dockerfile: Dockerfile
    servers: [vm1, vm2]
    caddy:
      domains: [demo.localhost]
      upstream_port: 8080
      healthcheck:
        path: /up
EOF

echo "==> adding secret" >&2
"$CADOCK_BIN" secret add REGISTRY_TOKEN=smoke-token >/dev/null

echo "==> validating config" >&2
"$CADOCK_BIN" config validate >/dev/null

echo "==> listing recipients" >&2
"$CADOCK_BIN" recipient list >/dev/null

echo "==> deploying" >&2
"$CADOCK_BIN" deploy >/dev/null

echo "==> verifying caddy config on both VMs" >&2
check_caddy_config "${VM_PORTS[0]}" "demo.localhost"
check_caddy_config "${VM_PORTS[1]}" "demo.localhost"

echo "==> undeploying" >&2
"$CADOCK_BIN" undeploy >/dev/null

echo "==> verifying caddy config was removed" >&2
if ssh_cmd "${VM_PORTS[0]}" "curl -fsS http://localhost:2019/config/ | grep -Fq \"demo.localhost\""; then
	echo "error: route still present on first VM" >&2
	exit 1
fi
if ssh_cmd "${VM_PORTS[1]}" "curl -fsS http://localhost:2019/config/ | grep -Fq \"demo.localhost\""; then
	echo "error: route still present on second VM" >&2
	exit 1
fi

echo "==> smoke test complete" >&2
echo "VM ports: ${VM_PORTS[*]}"
echo "Manual alias check: ssh -i $HOME/.ssh/id_ed25519 -p ${VM_PORTS[0]} $USER@127.0.0.1"
echo "Then run: caddy-config"
