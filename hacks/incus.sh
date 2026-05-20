#!/usr/bin/env bash
set -euo pipefail

IMAGE="${IMAGE:-images:debian/12/cloud}"
VM="${VM:-cadock-vm-$(date +%s)}"
CPU="${CPU:-2}"
MEMORY="${MEMORY:-4GiB}"
DISK="${DISK:-40GiB}"
INCUS_NETWORK="${INCUS_NETWORK:-cadock}"

fail() {
	echo "error: $*" >&2
	exit 1
}

require() {
	command -v "$1" >/dev/null 2>&1 || fail "$1 is required"
}

ensure_network() {
	if ! incus network show "$INCUS_NETWORK" >/dev/null 2>&1; then
		incus network create "$INCUS_NETWORK" \
			ipv4.address=10.42.0.1/24 \
			ipv4.nat=true \
			ipv4.dhcp=true \
			ipv6.address=none
	fi

	if ! incus profile show cadock >/dev/null 2>&1; then
		incus profile copy default cadock
	fi

	if incus profile device get cadock eth0 network >/dev/null 2>&1; then
		incus profile device set cadock eth0 network="$INCUS_NETWORK"
	else
		incus profile device add cadock eth0 nic network="$INCUS_NETWORK" name=eth0
	fi
}

start_vm() {
	if [[ ! -f ~/.ssh/id_ed25519.pub ]]; then
		ssh-keygen -t ed25519 -N "" -f ~/.ssh/id_ed25519
	fi

	local pubkey cloud
	pubkey="$(cat ~/.ssh/id_ed25519.pub)"
	cloud="$(mktemp)"

	cat >"$cloud" <<EOF
#cloud-config
disable_root: false
ssh_pwauth: false

write_files:
  - path: /root/.ssh/authorized_keys
    owner: root:root
    permissions: '0600'
    content: |
      $pubkey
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
  - ca-certificates

runcmd:
  - chmod 700 /root/.ssh
  - systemctl enable --now ssh || systemctl enable --now sshd
EOF

	ensure_network

	incus launch "$IMAGE" "$VM" \
		--vm \
		--ephemeral \
		--profile cadock \
		-c limits.cpu="$CPU" \
		-c limits.memory="$MEMORY" \
		-d root,size="$DISK" \
		-c cloud-init.user-data="$(cat "$cloud")"

	rm -f "$cloud"

	echo "Waiting for VM..."
	until incus exec "$VM" -- true >/dev/null 2>&1; do
		sleep 2
	done
	incus exec "$VM" -- cloud-init status --wait

	local ip
	ip="$(incus list "$VM" -c 4 --format csv | grep -oE '([0-9]{1,3}\.){3}[0-9]{1,3}' | head -n1 || true)"

	echo
	echo "VM:    $VM"
	echo "Image: $IMAGE"
	echo
	echo "Shell:"
	echo "  incus shell $VM"
	echo
	echo "SSH:"
	echo "  ssh root@${ip:-NO_IP_YET}"
}

stop_vm() {
	incus list -c n --format csv | grep '^cadock-vm-' | xargs -r -n1 incus stop --force
}

prune_vm() {
	incus list -c n --format csv | grep '^cadock-vm-' | xargs -r -n1 incus delete --force
}

main() {
	require incus
	require ssh

	case "${1:-start}" in
	start)
		start_vm
		;;
	stop)
		stop_vm
		;;
	prune)
		prune_vm
		;;
	*)
		echo "usage: $0 [start|stop|prune]" >&2
		exit 1
		;;
	esac
}

main "$@"
