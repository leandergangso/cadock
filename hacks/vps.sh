#!/usr/bin/env bash

# pacman -Syu --needed qemu-full curl openssh cloud-image-utils

VM_PREFIX="debian-vps"
CPU=2
MEMORY=2048
DISK_SIZE=20G
SSH_PORT_BASE=2222
SSH_KEY="$HOME/.ssh/id_ed25519"
SSH_USER="$USER"
BASE_DIR="$HOME/.cache/local-vps"
IMAGE_URL="https://cloud.debian.org/images/cloud/bookworm/latest/debian-12-genericcloud-amd64.qcow2"
IMAGE_DIR="$BASE_DIR/images"
INSTANCES_DIR="$BASE_DIR/instances"
BASE_IMAGE="$IMAGE_DIR/debian-12-genericcloud-amd64.qcow2"

fail() {
    echo "error: $*" >&2
    exit 1
}

info() {
    echo "==> $*" >&2
}

require() {
    command -v "$1" >/dev/null 2>&1 || fail "$1 is required"
}

validate_instance_name() {
    case "$1" in
    "" | *[!A-Za-z0-9._-]*)
        return 1
        ;;
    *)
        return 0
        ;;
    esac
}

default_instance_name() {
    printf '%s-%s-%s' "$VM_PREFIX" "$(date +%Y%m%d-%H%M%S)" "$$"
}

instance_dir() {
    printf '%s/%s' "$INSTANCES_DIR" "$1"
}

check_kvm() {
    [ -r /dev/kvm ] || fail "no read access to /dev/kvm"
    [ -w /dev/kvm ] || fail "no write access to /dev/kvm"
}

check_port() {
    local port="$1"
    if command -v ss >/dev/null 2>&1 && ss -lnt | grep -q ":$port "; then
        fail "port $port is already in use"
    fi
}

pick_port() {
    local port="$SSH_PORT_BASE"
    while :; do
        if command -v ss >/dev/null 2>&1 && ss -lnt | grep -q ":$port "; then
            port=$((port + 1))
            continue
        fi
        printf '%s\n' "$port"
        return 0
    done
}

ensure_key() {
    if [ ! -f "$SSH_KEY.pub" ]; then
        ssh-keygen -t ed25519 -N "" -f "$SSH_KEY" >/dev/null || fail "could not create SSH key"
    fi
}

download_image() {
    mkdir -p "$IMAGE_DIR"
    if [ ! -f "$BASE_IMAGE" ]; then
        curl -fL "$IMAGE_URL" -o "$BASE_IMAGE" >/dev/null || fail "could not download Debian image"
    fi
}

write_cloud_init() {
    local name="$1"
    local run_dir
    run_dir="$(instance_dir "$name")/run"
    mkdir -p "$run_dir"

    cat >"$run_dir/user-data" <<EOF
#cloud-config
hostname: $name
disable_root: false
ssh_pwauth: false
users:
  - default
  - name: root
    lock_passwd: true
    shell: /bin/bash
    ssh_authorized_keys:
      - $(cat "$SSH_KEY.pub")
  - name: $SSH_USER
    groups: adm
    shell: /bin/bash
    ssh_authorized_keys:
      - $(cat "$SSH_KEY.pub")
package_update: true
packages:
  - openssh-server
  - sudo
  - jq
write_files:
  - path: /etc/profile.d/cadock.sh
    permissions: '0644'
    owner: root:root
    content: |
      caddycfg() {
        local path="${1:-}"
        path="${path#/}"
        if [ -n "$path" ]; then
          curl -fsS "http://localhost:2019/config/${path}"
        else
          curl -fsS "http://localhost:2019/config/"
        fi
      }
runcmd:
  - ssh-keygen -A || true
  - systemctl enable --now ssh || systemctl enable --now sshd || true
EOF

    cat >"$run_dir/meta-data" <<EOF
instance-id: $name
local-hostname: $name
EOF

    cloud-localds "$run_dir/seed.iso" "$run_dir/user-data" "$run_dir/meta-data" >/dev/null 2>&1 ||
        fail "could not create cloud-init seed"
}

create_disk() {
    local name="$1"
    qemu-img create -f qcow2 -F qcow2 -b "$BASE_IMAGE" "$(instance_dir "$name")/run/disk.qcow2" "$DISK_SIZE" >/dev/null ||
        fail "could not create VM disk"
}

ssh_ok() {
    local port="$1"
    ssh \
        -i "$SSH_KEY" \
        -o BatchMode=yes \
        -o ConnectTimeout=2 \
        -o StrictHostKeyChecking=no \
        -o UserKnownHostsFile=/dev/null \
        -p "$port" \
        root@127.0.0.1 \
        true >/dev/null 2>&1
}

wait_for_ssh() {
    local port="$1"
    for _ in $(seq 1 180); do
        if ssh_ok "$port"; then
            return 0
        fi
        sleep 2
    done

    return 1
}

start_vm() {
    local requested_port="${1:-}"
    local requested_name
    if [ -z "$requested_port" ]; then
        requested_port="$(pick_port)"
    fi
    if ! printf '%s\n' "$requested_port" | grep -Eq '^[0-9]+$'; then
        fail "invalid SSH port: $requested_port"
    fi
    requested_name="$(default_instance_name)"
    local instance_dir
    local pidfile
    local serial_log
    local disk
    local seed
    instance_dir="$(instance_dir "$requested_name")"
    pidfile="$instance_dir/run/qemu.pid"
    serial_log="$instance_dir/run/serial.log"
    disk="$instance_dir/run/disk.qcow2"
    seed="$instance_dir/run/seed.iso"

    info "Checking prerequisites"
    require qemu-system-x86_64
    require qemu-img
    require cloud-localds
    require curl
    require ssh
    require ssh-keygen

    if [ -d "$instance_dir" ] && [ -f "$pidfile" ] && kill -0 "$(cat "$pidfile")" >/dev/null 2>&1; then
        fail "instance $requested_name is already running"
    fi

    info "Preparing instance directory: $requested_name"
    rm -rf "$instance_dir"
    mkdir -p "$instance_dir"
    info "Checking host KVM access"
    check_kvm
    info "Checking SSH port $requested_port"
    check_port "$requested_port"
    info "Ensuring SSH key exists"
    ensure_key
    info "Downloading Debian cloud image if needed"
    download_image
    info "Writing cloud-init seed"
    write_cloud_init "$requested_name"
    info "Creating VM disk"
    create_disk "$requested_name"

    rm -f "$serial_log"
    ssh-keygen -R "[127.0.0.1]:$requested_port" >/dev/null 2>&1 || true

    info "Starting VM $requested_name on port $requested_port"
    qemu-system-x86_64 \
        -enable-kvm \
        -machine type=q35,accel=kvm \
        -cpu host \
        -smp "$CPU" \
        -m "$MEMORY" \
        -drive file="$disk",format=qcow2,if=virtio \
        -drive file="$seed",format=raw,if=virtio,media=cdrom,readonly=on \
        -netdev user,id=net0,hostfwd=tcp:127.0.0.1:"$requested_port"-:22 \
        -device virtio-net-pci,netdev=net0 \
        -device virtio-rng-pci \
        -display none \
        -serial "file:$serial_log" \
        -monitor none \
        -daemonize \
        -pidfile "$pidfile" ||
        fail "could not start VM"

    printf '%s\n' "$requested_port" >"$instance_dir/port"

    info "Waiting for SSH on 127.0.0.1:$requested_port"
    if ! wait_for_ssh "$requested_port"; then
        info "SSH did not come up; last serial log lines:"
        tail -n 80 "$serial_log" >&2 || true
        fail "SSH did not become ready"
    fi

    info "Checking internet connectivity inside the VM"
    ssh \
        -i "$SSH_KEY" \
        -o BatchMode=yes \
        -o ConnectTimeout=5 \
        -o StrictHostKeyChecking=no \
        -o UserKnownHostsFile=/dev/null \
        -p "$requested_port" \
        root@127.0.0.1 \
        'ping -4 -c 1 -W 5 google.com >/dev/null' >/dev/null 2>&1 ||
        fail "VM has no internet access"

    ssh-keyscan -p "$requested_port" -H 127.0.0.1 >>"$HOME/.ssh/known_hosts" 2>/dev/null || true

    info "VM ready: $requested_name"
    echo "ssh -i $SSH_KEY -p $requested_port root@127.0.0.1"
    echo "ssh -i $SSH_KEY -p $requested_port $SSH_USER@127.0.0.1"
}
run_menu() {
    echo "Select an action:"
    echo "  1) start"
    echo "  2) list"
    echo "  3) stop"
    echo "  4) clean"
    printf "Enter number [1]: "
    read -r choice

    case "${choice:-1}" in
    1)
        start_vm ""
        ;;
    2)
        list_instances
        ;;
    3)
        printf "Instance name, pid, or all [all]: "
        read -r ref
        if [ -z "${ref:-}" ]; then
            stop_all_instances
        else
            stop_instance_by_ref "$ref"
        fi
        ;;
    4)
        clean_vm
        ;;
    *)
        fail "invalid selection: $choice"
        ;;
    esac
}

list_instances() {
    local dir
    local name
    local port
    local pid
    local state
    local found=0

    printf '%-32s %-10s %-6s %s\n' "NAME" "STATE" "PORT" "PID"
    for dir in "$INSTANCES_DIR"/*; do
        [ -d "$dir" ] || continue
        found=1
        name="$(basename "$dir")"
        port=""
        pid=""
        state="stopped"
        if [ -r "$dir/port" ]; then
            port="$(tr -d '\n' <"$dir/port")"
        fi
        if [ -r "$dir/run/qemu.pid" ]; then
            pid="$(tr -d '\n' <"$dir/run/qemu.pid")"
            if kill -0 "$pid" >/dev/null 2>&1; then
                state="running"
            fi
        fi
        printf '%-32s %-10s %-6s %s\n' "$name" "$state" "${port:-?}" "${pid:-?}"
    done
    if [ "$found" -eq 0 ]; then
        echo "No VM instances found."
    fi
}

stop_instance() {
    local name="$1"
    local dir
    local pidfile
    local pid
    local port

    dir="$(instance_dir "$name")"
    if ! [ -d "$dir" ]; then
        fail "unknown instance: $name"
    fi

    trap 'rm -rf "$dir"' INT TERM

    pidfile="$dir/run/qemu.pid"
    if [ -r "$dir/port" ]; then
        port="$(tr -d '\n' <"$dir/port")"
    else
        port="$SSH_PORT_BASE"
    fi

    if [ -r "$pidfile" ]; then
        pid="$(tr -d '\n' <"$pidfile")"
    else
        pid=""
    fi

    if [ -z "$pid" ] || ! kill -0 "$pid" >/dev/null 2>&1; then
        rm -f "$pidfile"
        rm -rf "$dir"
        trap - INT TERM
        echo "No VM running for $name."
        return
    fi

    info "Stopping VM $name"
    if ssh \
        -i "$SSH_KEY" \
        -o BatchMode=yes \
        -o ConnectTimeout=2 \
        -o StrictHostKeyChecking=no \
        -o UserKnownHostsFile=/dev/null \
        -p "$port" \
        root@127.0.0.1 \
        poweroff >/dev/null 2>&1; then
        info "Sent poweroff over SSH"
    fi

    for _ in $(seq 1 15); do
        if ! kill -0 "$pid" >/dev/null 2>&1; then
            break
        fi
        sleep 1
    done

    if kill -0 "$pid" >/dev/null 2>&1; then
        info "Stopping VM process"
        kill "$pid" >/dev/null 2>&1 || true
        sleep 2
    fi

    if kill -0 "$pid" >/dev/null 2>&1; then
        info "Force killing VM process"
        kill -9 "$pid" >/dev/null 2>&1 || true
    fi

    rm -f "$pidfile"
    rm -rf "$dir"
    trap - INT TERM
    info "Stopped $name"
}

stop_all_instances() {
    local dir
    local found=0
    for dir in "$INSTANCES_DIR"/*; do
        [ -d "$dir" ] || continue
        found=1
        stop_instance "$(basename "$dir")" || true
    done
    if [ "$found" -eq 0 ]; then
        echo "No VM instances found."
    fi
}

stop_instance_by_ref() {
    local ref="$1"
    local dir
    local pid
    if [ -z "$ref" ] || [ "$ref" = "all" ] || [ "$ref" = "*" ]; then
        stop_all_instances
        return
    fi

    if validate_instance_name "$ref" && [ -d "$(instance_dir "$ref")" ]; then
        stop_instance "$ref"
        return
    fi

    for dir in "$INSTANCES_DIR"/*; do
        [ -d "$dir" ] || continue
        pid=""
        if [ -r "$dir/run/qemu.pid" ]; then
            pid="$(tr -d '\n' <"$dir/run/qemu.pid")"
        fi
        if [ "$pid" = "$ref" ]; then
            stop_instance "$(basename "$dir")"
            return
        fi
    done

    fail "unknown instance or pid: $ref"
}

clean_vm() {
    info "Cleaning all VM files"
    stop_all_instances
    rm -rf "$BASE_DIR"
    info "Cleaned $BASE_DIR"
}

case "${1:-}" in
start)
    start_vm "${2:-}"
    ;;
list)
    list_instances
    ;;
stop)
    stop_instance_by_ref "${2:-all}"
    ;;
clean)
    clean_vm
    ;;
"" | menu)
    run_menu
    ;;
*)
    fail "unknown action: $1"
    ;;
esac
