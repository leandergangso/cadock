#!/usr/bin/env bash

IMAGE="${IMAGE:-images:debian/12/cloud}"
VM="${VM:-vps-$(date +%s)}"
CPU="${CPU:-2}"
MEMORY="${MEMORY:-4GiB}"
DISK="${DISK:-40GiB}"
INCUS_NETWORK="${INCUS_NETWORK:-default}"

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
    [[ -f ~/.ssh/id_ed25519.pub ]] || ssh-keygen -t ed25519 -N "" -f ~/.ssh/id_ed25519

    PUBKEY="$(cat ~/.ssh/id_ed25519.pub)"
    CLOUD="$(mktemp)"

    cat >"$CLOUD" <<EOF
#cloud-config
disable_root: false
ssh_pwauth: false

write_files:
  - path: /root/.ssh/authorized_keys
    owner: root:root
    permissions: '0600'
    content: |
      $PUBKEY
  - path: /etc/ssh/sshd_config.d/99-root.conf
    owner: root:root
    permissions: '0644'
    content: |
      PermitRootLogin prohibit-password
      PasswordAuthentication no
      PubkeyAuthentication yes

package_update: true
packages:
  - openssh-server
  - curl
  - git
  - vim
  - ca-certificates

runcmd:
  - chmod 700 /root/.ssh
  - systemctl enable --now ssh || systemctl enable --now sshd
EOF

    ensure_network

    incus launch "$IMAGE" "$VM" \
        --vm \
        --ephemeral \
        -c limits.cpu="$CPU" \
        -c limits.memory="$MEMORY" \
        -d root,size="$DISK" \
        -c cloud-init.user-data="$(cat "$CLOUD")"

    rm -f "$CLOUD"

    echo "Waiting for VM..."
    until incus exec "$VM" -- true >/dev/null 2>&1; do
        sleep 2
    done

    echo "Waiting for cloud-init..."
    incus exec "$VM" -- cloud-init status --wait

    echo "Checking SSH..."
    incus exec "$VM" -- bash -lc '
        if ! systemctl restart ssh; then
            if ! systemctl restart sshd; then
                echo "warning: could not restart ssh or sshd" >&2
            fi
        fi
        ss -tlnp | grep ":22"
    ' || {
        echo "SSH is not listening."
        echo "warning: remote SSH service restart or listener check failed" >&2
        echo "Use:"
        echo "  incus shell $VM"
        exit 1
    }

    for _ in {1..60}; do
        IP=""
        if match="$(incus list "$VM" -c 4 --format csv | grep -oE '([0-9]{1,3}\.){3}[0-9]{1,3}' | head -n1)"; then
            IP="$match"
        fi
        [[ -n "${IP:-}" ]] && break
        sleep 2
    done

    echo
    echo "VM:    $VM"
    echo "Image: $IMAGE"
    echo
    echo "Shell:"
    echo "  incus shell $VM"
    echo
    echo "SSH:"
    echo "  ssh root@${IP:-NO_IP_YET}"
}

stop_vm() {
    incus list -c n --format csv | grep '^vps-' | xargs -r -n1 incus stop --force
    echo "done"
}

prune_vm() {
    incus list -c n --format csv | grep '^vps-' | xargs -r -n1 incus delete --force
    incus image list -c f --format csv | xargs -r -n1 incus image delete
    echo "done"
}

echo "Incus dev"
echo
echo "1) Start ephemeral VM"
echo "2) Stop dev VMs"
echo "3) Delete dev VMs + prune local images"
echo
read -rp "Choose: " choice

case "$choice" in
1) start_vm ;;
2) stop_vm ;;
3) prune_vm ;;
*)
    echo "Invalid choice"
    exit 1
    ;;
esac
