#!/usr/bin/env bash

VM="${VM:-debian-vps}"
CPU="${CPU:-2}"
MEMORY="${MEMORY:-4096}"
DISK_SIZE="${DISK_SIZE:-40G}"
SSH_PORT="${SSH_PORT:-2222}"
SSH_KEY="${SSH_KEY:-$HOME/.ssh/id_ed25519}"

BASE_DIR="${BASE_DIR:-$HOME/.cache/local-vps}"
IMAGE_DIR="$BASE_DIR/images"
VM_DIR="$BASE_DIR/run"

PIDFILE="$VM_DIR/qemu.pid"
SERIAL_LOG="$VM_DIR/serial.log"

DEBIAN_VERSION="${DEBIAN_VERSION:-12}"
DEBIAN_SUITE="bookworm"
IMAGE_NAME="debian-12-genericcloud-amd64.qcow2"

IMAGE_URL="${IMAGE_URL:-https://cloud.debian.org/images/cloud/$DEBIAN_SUITE/latest/$IMAGE_NAME}"
BASE_IMAGE="$IMAGE_DIR/$IMAGE_NAME"

DISK="$VM_DIR/disk.qcow2"
SEED="$VM_DIR/seed.iso"
USER_DATA="$VM_DIR/user-data"
META_DATA="$VM_DIR/meta-data"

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

is_running() {
	if [ -f "$PIDFILE" ]; then
		PID="$(cat "$PIDFILE")"
		kill -0 "$PID" >/dev/null 2>&1
		return $?
	fi

	return 1
}

check_kvm() {
	[ -e /dev/kvm ] || fail "/dev/kvm does not exist. Enable virtualization in BIOS/UEFI."
	[ -r /dev/kvm ] || fail "no read access to /dev/kvm. Add your user to the kvm group and re-login."
	[ -w /dev/kvm ] || fail "no write access to /dev/kvm. Add your user to the kvm group and re-login."
}

check_port() {
	if command -v ss >/dev/null 2>&1; then
		ss -lnt | grep -q ":$SSH_PORT " && fail "port $SSH_PORT is already in use"
	fi
}

ensure_key() {
	mkdir -p "$(dirname "$SSH_KEY")" || fail "could not create SSH key directory"

	if [ ! -f "$SSH_KEY.pub" ]; then
		info "Creating SSH key..."
		ssh-keygen -t ed25519 -N "" -f "$SSH_KEY" || fail "could not create SSH key"
	fi
}

download_image() {
	mkdir -p "$IMAGE_DIR" || fail "could not create image directory"

	if [ ! -f "$BASE_IMAGE" ]; then
		info "Downloading Debian cloud image..."
		curl -fL "$IMAGE_URL" -o "$BASE_IMAGE" || fail "could not download Debian image"
	fi
}

make_seed() {
	mkdir -p "$VM_DIR" || fail "could not create VM directory"

	PUBKEY="$(cat "$SSH_KEY.pub")"

	{
		printf '%s\n' "#cloud-config"
		printf '%s\n' "hostname: $VM"
		printf '%s\n' "preserve_hostname: false"
		printf '%s\n' "manage_etc_hosts: true"
		printf '%s\n' "disable_root: false"
		printf '%s\n' "ssh_pwauth: false"
		printf '%s\n' "timezone: Europe/Oslo"
		printf '%s\n' ""
		printf '%s\n' "users:"
		printf '%s\n' "  - default"
		printf '%s\n' "  - name: root"
		printf '%s\n' "    lock_passwd: true"
		printf '%s\n' "    shell: /bin/bash"
		printf '%s\n' "    ssh_authorized_keys:"
		printf '      - %s\n' "$PUBKEY"
		printf '%s\n' ""
		printf '%s\n' "package_update: false"
		printf '%s\n' ""
		printf '%s\n' "write_files:"
		printf '%s\n' "  - path: /etc/ssh/sshd_config.d/99-local-vps.conf"
		printf '%s\n' "    owner: root:root"
		printf '%s\n' "    permissions: '0644'"
		printf '%s\n' "    content: |"
		printf '%s\n' "      PermitRootLogin prohibit-password"
		printf '%s\n' "      PasswordAuthentication no"
		printf '%s\n' "      PubkeyAuthentication yes"
		printf '%s\n' ""
		printf '%s\n' "runcmd:"
		printf '%s\n' "  - ssh-keygen -A || true"
		printf '%s\n' "  - systemctl restart ssh || systemctl restart sshd || true"
	} > "$USER_DATA"

	{
		printf '%s\n' "instance-id: $VM"
		printf '%s\n' "local-hostname: $VM"
	} > "$META_DATA"

	rm -f "$SEED"

	xorriso \
		-as mkisofs \
		-output "$SEED" \
		-volid cidata \
		-joliet \
		-rock \
		"$USER_DATA" \
		"$META_DATA" >/dev/null 2>&1 || fail "could not create cloud-init seed ISO"
}

create_disk() {
	info "Creating disposable Debian disk..."

	qemu-img create \
		-f qcow2 \
		-F qcow2 \
		-b "$BASE_IMAGE" \
		"$DISK" \
		"$DISK_SIZE" || fail "could not create VM disk"
}

known_host_target() {
	printf '[127.0.0.1]:%s\n' "$SSH_PORT"
}

reset_known_host() {
	require ssh-keygen

	mkdir -p "$HOME/.ssh"
	touch "$HOME/.ssh/known_hosts"

	ssh-keygen -R "$(known_host_target)" >/dev/null 2>&1
}

register_known_host() {
	require ssh-keyscan

	mkdir -p "$HOME/.ssh"
	touch "$HOME/.ssh/known_hosts"

	info "Registering SSH host key..."

	for i in $(seq 1 60); do
		KEYS="$(ssh-keyscan -p "$SSH_PORT" -H 127.0.0.1 2>/dev/null)"

		if [ -n "$KEYS" ]; then
			printf '%s\n' "$KEYS" >> "$HOME/.ssh/known_hosts"
			return
		fi

		sleep 1
	done

	fail "could not scan SSH host key"
}

ssh_check_user() {
	SSH_USER="$1"

	ssh \
		-i "$SSH_KEY" \
		-o BatchMode=yes \
		-o ConnectTimeout=2 \
		-p "$SSH_PORT" \
		"$SSH_USER@127.0.0.1" true >/dev/null 2>&1
}

detect_ssh_user() {
	if ssh_check_user root; then
		printf '%s\n' root
		return
	fi

	if ssh_check_user debian; then
		printf '%s\n' debian
		return
	fi
}

wait_for_ssh() {
	info "Waiting for SSH..."

	for i in $(seq 1 180); do
		FOUND_USER="$(detect_ssh_user)"

		if [ -n "$FOUND_USER" ]; then
			printf '%s\n' "$FOUND_USER"
			return
		fi

		sleep 2
	done

	echo "serial log:" >&2
	tail -n 120 "$SERIAL_LOG" 2>/dev/null >&2
	fail "SSH did not become ready"
}

stop_vm() {
	if ! is_running; then
		echo "No VM running."
		rm -f "$PIDFILE"
		return
	fi

	PID="$(cat "$PIDFILE")"

	info "Stopping VM PID $PID..."

	SSH_USER="$(detect_ssh_user)"

	if [ -n "$SSH_USER" ]; then
		ssh \
			-i "$SSH_KEY" \
			-o BatchMode=yes \
			-o ConnectTimeout=2 \
			-p "$SSH_PORT" \
			"$SSH_USER@127.0.0.1" "poweroff" >/dev/null 2>&1
	fi

	for i in $(seq 1 30); do
		if ! kill -0 "$PID" >/dev/null 2>&1; then
			break
		fi
		sleep 1
	done

	if kill -0 "$PID" >/dev/null 2>&1; then
		kill "$PID" >/dev/null 2>&1
		sleep 2
	fi

	if kill -0 "$PID" >/dev/null 2>&1; then
		kill -9 "$PID" >/dev/null 2>&1
	fi

	rm -f "$PIDFILE"
	echo "Stopped."
}

start_vm() {
	require qemu-system-x86_64
	require qemu-img
	require xorriso
	require curl
	require ssh
	require ssh-keygen
	require ssh-keyscan

	if is_running; then
		info "Existing VM is running. Stopping it first..."
		stop_vm
	fi

	rm -rf "$VM_DIR"

	check_kvm
	check_port
	ensure_key
	download_image
	make_seed
	create_disk
	reset_known_host

	rm -f "$SERIAL_LOG"

	info "Starting fresh Debian VPS..."
	info "Local SSH endpoint: 127.0.0.1:$SSH_PORT"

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
		-pidfile "$PIDFILE" || fail "could not start VM"

	register_known_host

	SSH_USER="$(wait_for_ssh)"

	echo
	echo "VM ready."
	echo
	echo "SSH:"
	echo "  ssh -i $SSH_KEY -p $SSH_PORT $SSH_USER@127.0.0.1"
	echo
	echo "Deploy env:"
	echo "  VPS_HOST=127.0.0.1"
	echo "  VPS_PORT=$SSH_PORT"
	echo "  VPS_USER=$SSH_USER"
	echo "  VPS_KEY=$SSH_KEY"
}

clean_all() {
	stop_vm
	rm -rf "$BASE_DIR"
	reset_known_host
	echo "Cleaned all data:"
	echo "  $BASE_DIR"
}

list_status() {
	echo "Local Debian VPS status"
	echo

	if is_running; then
		PID="$(cat "$PIDFILE")"
		echo "Status: running"
		echo "PID:    $PID"
	else
		echo "Status: stopped"
	fi

	echo
	echo "Config:"
	echo "  VM:        $VM"
	echo "  Debian:    $DEBIAN_VERSION"
	echo "  CPU:       $CPU"
	echo "  Memory:    ${MEMORY}M"
	echo "  Disk size: $DISK_SIZE"
	echo "  SSH port:  $SSH_PORT"
	echo "  SSH key:   $SSH_KEY"

	echo
	echo "Paths:"
	echo "  Base:      $BASE_DIR"
	echo "  Image dir: $IMAGE_DIR"
	echo "  Run dir:   $VM_DIR"
	echo "  Disk:      $DISK"
	echo "  Log:       $SERIAL_LOG"

	echo
	echo "Disk usage:"
	if [ -d "$BASE_DIR" ]; then
		du -sh "$BASE_DIR" 2>/dev/null
	else
		echo "  none"
	fi

	echo
	echo "Known host:"
	ssh-keygen -F "$(known_host_target)" 2>/dev/null || echo "  none"

	if is_running; then
		SSH_USER="$(detect_ssh_user)"

		if [ -n "$SSH_USER" ]; then
			echo
			echo "SSH:"
			echo "  ssh -i $SSH_KEY -p $SSH_PORT $SSH_USER@127.0.0.1"
		fi
	fi
}

menu() {
	echo "Local Debian VPS"
	echo
	echo "1) Start new VM"
	echo "2) Stop VM"
	echo "3) Clean all data"
	echo "4) List/status"
	echo
	read -r -p "Choose: " choice

	case "$choice" in
		1)
			start_vm
			;;
		2)
			stop_vm
			;;
		3)
			clean_all
			;;
		4)
			list_status
			;;
		*)
			echo "Invalid choice"
			exit 1
			;;
	esac
}

menu
