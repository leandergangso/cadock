#!/usr/bin/env bash

# pacman -Syu --needed qemu-full curl openssh cloud-image-utils

VM="${VM:-debian-vps}"
CPU="${CPU:-2}"
MEMORY="${MEMORY:-4096}"
DISK_SIZE="${DISK_SIZE:-40G}"
SSH_PORT="${SSH_PORT:-2222}"
SSH_KEY="${SSH_KEY:-$HOME/.ssh/id_ed25519}"
SSH_USER="${SSH_USER:-$USER}"
BASE_DIR="${BASE_DIR:-$HOME/.cache/local-vps}"
IMAGE_URL="${IMAGE_URL:-https://cloud.debian.org/images/cloud/bookworm/latest/debian-12-genericcloud-amd64.qcow2}"

IMAGE_DIR="$BASE_DIR/images"
RUN_DIR="$BASE_DIR/run"
PIDFILE="$RUN_DIR/qemu.pid"
SERIAL_LOG="$RUN_DIR/serial.log"
BASE_IMAGE="$IMAGE_DIR/debian-12-genericcloud-amd64.qcow2"
DISK="$RUN_DIR/disk.qcow2"
SEED="$RUN_DIR/seed.iso"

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

running() {
	[ -f "$PIDFILE" ] || return 1
	kill -0 "$(cat "$PIDFILE")" >/dev/null 2>&1
}

check_kvm() {
	[ -r /dev/kvm ] || fail "no read access to /dev/kvm"
	[ -w /dev/kvm ] || fail "no write access to /dev/kvm"
}

check_port() {
	if command -v ss >/dev/null 2>&1 && ss -lnt | grep -q ":$SSH_PORT "; then
		fail "port $SSH_PORT is already in use"
	fi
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
	mkdir -p "$RUN_DIR"

	cat >"$RUN_DIR/user-data" <<EOF
#cloud-config
hostname: $VM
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
    groups: adm,sudo
    shell: /bin/bash
    sudo: ALL=(ALL) NOPASSWD:ALL
    ssh_authorized_keys:
      - $(cat "$SSH_KEY.pub")
package_update: true
packages:
  - openssh-server
  - sudo
  - jq
runcmd:
  - ssh-keygen -A || true
  - systemctl enable --now ssh || systemctl enable --now sshd || true
EOF

	cat >"$RUN_DIR/meta-data" <<EOF
instance-id: $VM
local-hostname: $VM
EOF

	cloud-localds "$SEED" "$RUN_DIR/user-data" "$RUN_DIR/meta-data" >/dev/null 2>&1 \
		|| fail "could not create cloud-init seed"
}

create_disk() {
	qemu-img create -f qcow2 -F qcow2 -b "$BASE_IMAGE" "$DISK" "$DISK_SIZE" >/dev/null \
		|| fail "could not create VM disk"
}

ssh_ok() {
	ssh \
		-i "$SSH_KEY" \
		-o BatchMode=yes \
		-o ConnectTimeout=2 \
		-o StrictHostKeyChecking=no \
		-o UserKnownHostsFile=/dev/null \
		-p "$SSH_PORT" \
		root@127.0.0.1 \
		true >/dev/null 2>&1
}

wait_for_ssh() {
	for _ in $(seq 1 180); do
		if ssh_ok; then
			return 0
		fi
		sleep 2
	done

	return 1
}

start_vm() {
	info "Checking prerequisites"
	require qemu-system-x86_64
	require qemu-img
	require cloud-localds
	require curl
	require ssh
	require ssh-keygen

	if running; then
		info "A VM is already running; stopping it first"
		stop_vm
	fi

	info "Preparing run directory"
	rm -rf "$RUN_DIR"
	info "Checking host KVM access"
	check_kvm
	info "Checking SSH port $SSH_PORT"
	check_port
	info "Ensuring SSH key exists"
	ensure_key
	info "Downloading Debian cloud image if needed"
	download_image
	info "Writing cloud-init seed"
	write_cloud_init
	info "Creating VM disk"
	create_disk

	rm -f "$SERIAL_LOG"
	ssh-keygen -R "[127.0.0.1]:$SSH_PORT" >/dev/null 2>&1 || true

	info "Starting VM"
	qemu-system-x86_64 \
		-enable-kvm \
		-machine type=q35,accel=kvm \
		-cpu host \
		-smp "$CPU" \
		-m "$MEMORY" \
		-drive file="$DISK",format=qcow2,if=virtio \
		-drive file="$SEED",format=raw,if=virtio,media=cdrom,readonly=on \
		-netdev user,id=net0,hostfwd=tcp:127.0.0.1:"$SSH_PORT"-:22 \
		-device virtio-net-pci,netdev=net0 \
		-device virtio-rng-pci \
		-display none \
		-serial "file:$SERIAL_LOG" \
		-monitor none \
		-daemonize \
		-pidfile "$PIDFILE" \
		|| fail "could not start VM"

	info "Waiting for SSH on 127.0.0.1:$SSH_PORT"
	if ! wait_for_ssh; then
		info "SSH did not come up; last serial log lines:"
		tail -n 80 "$SERIAL_LOG" >&2 || true
		fail "SSH did not become ready"
	fi

	info "Checking internet connectivity inside the VM"
	ssh \
		-i "$SSH_KEY" \
		-o BatchMode=yes \
		-o ConnectTimeout=5 \
		-o StrictHostKeyChecking=no \
		-o UserKnownHostsFile=/dev/null \
		-p "$SSH_PORT" \
		root@127.0.0.1 \
		'ping -4 -c 1 -W 5 google.com >/dev/null' >/dev/null 2>&1 \
		|| fail "VM has no internet access"

	ssh-keyscan -p "$SSH_PORT" -H 127.0.0.1 >>"$HOME/.ssh/known_hosts" 2>/dev/null || true

	info "VM ready"
	echo "ssh -i $SSH_KEY -p $SSH_PORT root@127.0.0.1"
	echo "ssh -i $SSH_KEY -p $SSH_PORT $SSH_USER@127.0.0.1"
}

stop_vm() {
	if ! running; then
		rm -f "$PIDFILE"
		echo "No VM running."
		return
	fi

	PID="$(cat "$PIDFILE")"
	info "Stopping VM"

	if ssh_ok; then
		info "Sending poweroff over SSH"
		ssh \
			-i "$SSH_KEY" \
			-o BatchMode=yes \
			-o ConnectTimeout=2 \
			-o StrictHostKeyChecking=no \
			-o UserKnownHostsFile=/dev/null \
			-p "$SSH_PORT" \
			root@127.0.0.1 \
			poweroff >/dev/null 2>&1 || true
	fi

	for _ in $(seq 1 15); do
		if ! kill -0 "$PID" >/dev/null 2>&1; then
			break
		fi
		sleep 1
	done

	if kill -0 "$PID" >/dev/null 2>&1; then
		info "Stopping VM process"
		kill "$PID" >/dev/null 2>&1 || true
		sleep 2
	fi

	if kill -0 "$PID" >/dev/null 2>&1; then
		info "Force killing VM process"
		kill -9 "$PID" >/dev/null 2>&1 || true
	fi

	rm -f "$PIDFILE"
	info "Stopped"
}

clean_vm() {
	info "Cleaning all VM files"
	stop_vm
	rm -rf "$BASE_DIR"
	info "Cleaned $BASE_DIR"
}

show_caddy_config() {
	if ! running; then
		fail "VM is not running"
	fi

	info "Showing Caddy config"
	ssh \
		-i "$SSH_KEY" \
		-o BatchMode=yes \
		-o ConnectTimeout=5 \
		-o StrictHostKeyChecking=no \
		-o UserKnownHostsFile=/dev/null \
		-p "$SSH_PORT" \
		root@127.0.0.1 \
		'curl -fsS http://localhost:2019/config/ | jq'
}

run_menu() {
	echo "Select an action:"
	echo "  1) start"
	echo "  2) stop"
	echo "  3) clean"
	echo "  4) caddy config"
	printf "Enter number [1]: "
	read -r choice

	case "${choice:-1}" in
		1)
			start_vm
			;;
		2)
			stop_vm
			;;
		3)
			clean_vm
			;;
		4)
			show_caddy_config
			;;
		*)
			fail "invalid selection: $choice"
			;;
	esac
}

case "${1:-}" in
	start)
		start_vm
		;;
	stop)
		stop_vm
		;;
	clean)
		clean_vm
		;;
	config|caddy-config)
		show_caddy_config
		;;
	""|menu)
		run_menu
		;;
	*)
		fail "unknown action: $1"
		;;
esac
