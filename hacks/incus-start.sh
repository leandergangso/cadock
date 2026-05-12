#!/usr/bin/env bash
set -euo pipefail

VM_NAME="${VM_NAME:-cadock-dev}"
IMAGE="${IMAGE:-images:ubuntu/24.04}"
NETWORK_NAME="${NETWORK_NAME:-cadockbr-cadock}"

USER_NAME="${USER_NAME:-cadock}"
SSH_KEY_PATH="${SSH_KEY_PATH:-$HOME/.ssh/id_ed25519.pub}"

SSH_PORT="${SSH_PORT:-2222}"
HTTP_PORT="${HTTP_PORT:-18080}"
HTTPS_PORT="${HTTPS_PORT:-18443}"

if ! command -v incus >/dev/null 2>&1; then
    echo "incus is not installed" >&2
    exit 1
fi

if [[ ! -f "$SSH_KEY_PATH" ]]; then
    echo "missing SSH public key: $SSH_KEY_PATH" >&2
    exit 1
fi

SSH_PUBLIC_KEY="$(cat "$SSH_KEY_PATH")"

if incus info "$VM_NAME" >/dev/null 2>&1; then
    echo "VM already exists: $VM_NAME"
    echo "Delete it first:"
    echo "  ./scripts/dev-vm-cleanup.sh"
    exit 1
fi

if ! incus network show "$NETWORK_NAME" >/dev/null 2>&1; then
    echo "Creating Incus NAT network: $NETWORK_NAME"
    incus network create "$NETWORK_NAME" \
        ipv4.address=10.88.88.1/24 \
        ipv4.nat=true \
        ipv6.address=none
fi

echo "Launching VM: $VM_NAME"
incus launch "$IMAGE" "$VM_NAME" --vm --network "$NETWORK_NAME"

echo "Waiting for Incus VM agent..."
for i in {1..180}; do
    if incus exec "$VM_NAME" -- true >/dev/null 2>&1; then
        break
    fi

    if [[ "$i" == "180" ]]; then
        echo "VM agent did not become ready" >&2
        incus info "$VM_NAME" --show-log || true
        exit 1
    fi

    sleep 1
done

echo "Checking VM network..."
incus exec "$VM_NAME" -- bash -s <<'EOF'
set -euo pipefail

echo "Routes:"
ip route || true

echo
echo "IPv4 addresses:"
ip -4 addr || true

echo
echo "DNS:"
cat /etc/resolv.conf || true

# Make apt avoid broken IPv6 paths.
mkdir -p /etc/apt/apt.conf.d
cat > /etc/apt/apt.conf.d/99cadock-ipv4 <<'APTCONF'
Acquire::ForceIPv4 "true";
Acquire::Retries "5";
APTCONF

# Make DNS explicit for this disposable VM.
# This is intentionally blunt because this VM is only for testing Cadock.
rm -f /etc/resolv.conf
cat > /etc/resolv.conf <<'RESOLV'
nameserver 1.1.1.1
nameserver 8.8.8.8
RESOLV

# Verify outbound TCP before apt.
# archive.ubuntu.com sometimes resolves to several IPs; this tests actual apt target.
for i in 1 2 3; do
    if timeout 5 bash -c '</dev/tcp/archive.ubuntu.com/80' >/dev/null 2>&1; then
        echo "Outbound network OK"
        exit 0
    fi

    echo "Waiting for outbound network... ($i/3)"
    sleep 3
done

echo "No outbound network from VM." >&2
echo >&2
echo "Debug from VM:" >&2
ip route >&2 || true
ip -4 addr >&2 || true
cat /etc/resolv.conf >&2 || true
exit 1
EOF

echo "Provisioning VM..."
incus exec "$VM_NAME" -- bash -s <<EOF
set -euo pipefail

export DEBIAN_FRONTEND=noninteractive

apt_retry() {
    for i in 1 2 3 4 5; do
        if "\$@"; then
            return 0
        fi

        echo "apt failed, retrying in 5s... (\$i/5)" >&2
        sleep 5
    done

    return 1
}

rm -rf /var/lib/apt/lists/*

apt_retry apt-get update

apt_retry apt-get install -y --no-install-recommends \
    openssh-server \
    sudo \
    curl \
    ca-certificates \
    git \
    tar \
    unzip

if ! id "$USER_NAME" >/dev/null 2>&1; then
    useradd -m -s /bin/bash "$USER_NAME"
fi

usermod -aG sudo "$USER_NAME"

cat > /etc/sudoers.d/90-cadock-user <<SUDOERS
$USER_NAME ALL=(ALL) NOPASSWD:ALL
SUDOERS
chmod 0440 /etc/sudoers.d/90-cadock-user

mkdir -p /home/$USER_NAME/.ssh

cat > /home/$USER_NAME/.ssh/authorized_keys <<KEYS
$SSH_PUBLIC_KEY
KEYS

chown -R "$USER_NAME:$USER_NAME" /home/$USER_NAME/.ssh
chmod 700 /home/$USER_NAME/.ssh
chmod 600 /home/$USER_NAME/.ssh/authorized_keys

mkdir -p /etc/cadock /var/lib/cadock /var/log/cadock
chown -R "$USER_NAME:$USER_NAME" /var/lib/cadock /var/log/cadock

systemctl enable --now ssh
EOF

echo "Adding port forwards..."

incus config device add "$VM_NAME" ssh proxy \
    listen="tcp:127.0.0.1:$SSH_PORT" \
    connect="tcp:127.0.0.1:22"

incus config device add "$VM_NAME" http proxy \
    listen="tcp:127.0.0.1:$HTTP_PORT" \
    connect="tcp:127.0.0.1:80"

incus config device add "$VM_NAME" https proxy \
    listen="tcp:127.0.0.1:$HTTPS_PORT" \
    connect="tcp:127.0.0.1:443"

echo
echo "Ready."
echo
echo "SSH:"
echo "  ssh -p $SSH_PORT $USER_NAME@127.0.0.1"
echo
echo "Cadock target:"
echo "  host: 127.0.0.1"
echo "  port: $SSH_PORT"
echo "  user: $USER_NAME"
echo
echo "Forwarded ports:"
echo "  http:  http://127.0.0.1:$HTTP_PORT"
echo "  https: https://127.0.0.1:$HTTPS_PORT"
echo
echo "Cleanup:"
echo "  ./scripts/dev-vm-cleanup.sh"
