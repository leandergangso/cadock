#!/usr/bin/env bash

IMAGE="${IMAGE:-images:debian/12/cloud}"
VM="${VM:-vps-$(date +%s)}"
CPU="${CPU:-2}"
MEMORY="${MEMORY:-4GiB}"
DISK="${DISK:-40GiB}"

SSH_KEY="${SSH_KEY:-$HOME/.ssh/id_ed25519}"

fail() {
    echo "error: $*" >&2
    exit 1
}

wait_for_vm() {
    echo "Waiting for VM..."

    i=0
    until incus exec "$VM" -- true >/dev/null 2>&1; do
        i=$((i + 1))

        if [ "$i" -gt 90 ]; then
            fail "VM did not become ready for incus exec"
        fi

        sleep 2
    done
}

wait_for_cloud_init() {
    echo "Waiting for cloud-init..."

    incus exec "$VM" -- cloud-init status --wait --long
    rc=$?

    if [ "$rc" -eq 0 ]; then
        return 0
    fi

    echo
    echo "cloud-init returned status $rc"
    echo "Continuing to SSH check anyway."
    echo

    incus exec "$VM" -- bash -lc '
        echo "== cloud-init status =="
        cloud-init status --long || true

        echo
        echo "== cloud-init result =="
        cat /run/cloud-init/result.json || true

        echo
        echo "== cloud-init output =="
        tail -120 /var/log/cloud-init-output.log || true

        echo
        echo "== cloud-init errors =="
        grep -nEi "error|failed|exception|traceback|apt|package|openssh|network|resolve|timeout" \
            /var/log/cloud-init.log 2>/dev/null | tail -120 || true
    '

    return 0
}

ensure_ssh() {
    echo "Checking SSH..."

    incus exec "$VM" -- bash -lc '
        export DEBIAN_FRONTEND=noninteractive

        mkdir -p /etc/apt/apt.conf.d

        cat >/etc/apt/apt.conf.d/99force-ipv4 <<EOF
Acquire::ForceIPv4 "true";
EOF

        if ! command -v sshd >/dev/null 2>&1; then
            echo "openssh-server is missing; installing it now..."

            ok=0
            for i in 1 2 3 4 5; do
                if apt-get update; then
                    ok=1
                    break
                fi

                echo "apt-get update failed, retrying..."
                sleep 3
            done

            if [ "$ok" != "1" ]; then
                echo "apt-get update failed"
                exit 1
            fi

            apt-get install -y openssh-server curl git vim ca-certificates || exit 1
        fi

        mkdir -p /root/.ssh
        chmod 700 /root/.ssh
        chmod 600 /root/.ssh/authorized_keys 2>/dev/null || true

        mkdir -p /etc/ssh/sshd_config.d

        cat >/etc/ssh/sshd_config.d/99-root.conf <<EOF
PermitRootLogin prohibit-password
PasswordAuthentication no
KbdInteractiveAuthentication no
PubkeyAuthentication yes
EOF

        systemctl enable --now ssh.service >/dev/null 2>&1 || systemctl enable --now sshd.service >/dev/null 2>&1
        systemctl restart ssh.service >/dev/null 2>&1 || systemctl restart sshd.service >/dev/null 2>&1

        ss -tlnp | grep ":22"
    '

    rc=$?

    if [ "$rc" -ne 0 ]; then
        echo
        echo "SSH is not listening."
        echo
        echo "Diagnostics:"
        echo

        incus exec "$VM" -- bash -lc '
            echo "== network =="
            ip addr || true
            ip route || true

            echo
            echo "== DNS =="
            getent hosts deb.debian.org || true

            echo
            echo "== apt connectivity =="
            timeout 8 bash -lc "cat </dev/null >/dev/tcp/deb.debian.org/80" \
                && echo "deb.debian.org:80 reachable" \
                || echo "deb.debian.org:80 unreachable"

            echo
            echo "== openssh packages =="
            dpkg-query -l "openssh*" 2>/dev/null || true

            echo
            echo "== ssh units =="
            systemctl status ssh.service sshd.service --no-pager || true

            echo
            echo "== recent cloud-init output =="
            tail -80 /var/log/cloud-init-output.log 2>/dev/null || true
        '

        echo
        echo "Use:"
        echo "  incus shell $VM"

        exit 1
    fi
}

get_ip() {
    incus list "$VM" -c 4 --format csv |
        grep -oE '([0-9]{1,3}\.){3}[0-9]{1,3}' |
        head -n1
}

start_vm() {
    if [ ! -f "$SSH_KEY.pub" ]; then
        ssh-keygen -t ed25519 -N "" -f "$SSH_KEY" || fail "could not create SSH key"
    fi

    PUBKEY="$(cat "$SSH_KEY.pub")"
    CLOUD="$(mktemp)"

    if [ -z "$CLOUD" ]; then
        fail "could not create temporary cloud-init file"
    fi

    cat >"$CLOUD" <<EOF
#cloud-config
disable_root: false
ssh_pwauth: false

users:
  - name: root
    lock_passwd: true
    ssh_authorized_keys:
      - $PUBKEY

write_files:
  - path: /etc/apt/apt.conf.d/99force-ipv4
    owner: root:root
    permissions: '0644'
    content: |
      Acquire::ForceIPv4 "true";

  - path: /etc/ssh/sshd_config.d/99-root.conf
    owner: root:root
    permissions: '0644'
    content: |
      PermitRootLogin prohibit-password
      PasswordAuthentication no
      KbdInteractiveAuthentication no
      PubkeyAuthentication yes

package_update: true
packages:
  - openssh-server
  - curl
  - git
  - vim
  - ca-certificates

runcmd:
  - [sh, -lc, "mkdir -p /root/.ssh && chmod 700 /root/.ssh"]
  - [sh, -lc, "chmod 600 /root/.ssh/authorized_keys || true"]
  - [sh, -lc, "systemctl enable --now ssh.service || systemctl enable --now sshd.service"]
EOF

    incus launch "$IMAGE" "$VM" \
        --vm \
        --ephemeral \
        -c limits.cpu="$CPU" \
        -c limits.memory="$MEMORY" \
        -d root,size="$DISK" \
        -c cloud-init.user-data="$(cat "$CLOUD")"

    rc=$?
    rm -f "$CLOUD"

    if [ "$rc" -ne 0 ]; then
        fail "failed to launch VM"
    fi

    wait_for_vm
    wait_for_cloud_init
    ensure_ssh

    IP=""

    for _ in 1 2 3 4 5 6 7 8 9 10 \
             11 12 13 14 15 16 17 18 19 20 \
             21 22 23 24 25 26 27 28 29 30 \
             31 32 33 34 35 36 37 38 39 40 \
             41 42 43 44 45 46 47 48 49 50 \
             51 52 53 54 55 56 57 58 59 60; do
        IP="$(get_ip)"

        if [ -n "$IP" ]; then
            break
        fi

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
    incus list -c n --format csv |
        grep '^vps-' |
        xargs -r -n1 incus stop --force

    echo "done"
}

prune_vm() {
    incus list -c n --format csv |
        grep '^vps-' |
        xargs -r -n1 incus delete --force

    incus image list -c f --format csv |
        xargs -r -n1 incus image delete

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
