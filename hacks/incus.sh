#!/usr/bin/env bash

set -e

IMAGE="${IMAGE:-images:debian/12/cloud}"
VM="${VM:-cadock-vm-$(date +%s)}"
CPU="${CPU:-2}"
MEMORY="${MEMORY:-4GiB}"
DISK="${DISK:-40GiB}"
SSH_KEY="${SSH_KEY:-$HOME/.ssh/id_ed25519}"

fail() {
	echo "error: $*" >&2
	exit 1
}

require() {
	command -v "$1" >/dev/null 2>&1 || fail "$1 is required"
}

vm_ip() {
	incus exec "$VM" -- bash -lc "hostname -I | awk '{print \$1}'" 2>/dev/null | tr -d '\r' || true
}

launch() {
	if [[ ! -f "$SSH_KEY.pub" ]]; then
		ssh-keygen -t ed25519 -N "" -f "$SSH_KEY" >/dev/null
	fi

	local pubkey cloud ip
	pubkey="$(cat "$SSH_KEY.pub")"
	cloud="$(mktemp)"
	trap 'rm -f "$cloud"' EXIT

	cat >"$cloud" <<EOF
#cloud-config
disable_root: false
ssh_pwauth: false

users:
  - name: root
    lock_passwd: true
    ssh_authorized_keys:
      - ${pubkey}

package_update: true
packages:
  - openssh-server

write_files:
  - path: /etc/ssh/sshd_config.d/99-cadock.conf
    owner: root:root
    permissions: '0644'
    content: |
      PermitRootLogin prohibit-password
      PasswordAuthentication no
      PubkeyAuthentication yes

runcmd:
  - systemctl enable --now ssh || systemctl enable --now sshd
EOF

	incus launch "$IMAGE" "$VM" \
		--vm \
		--ephemeral \
		-c limits.cpu="$CPU" \
		-c limits.memory="$MEMORY" \
		-d root,size="$DISK" \
		-c cloud-init.user-data="$(cat "$cloud")"

	rm -f "$cloud"
	trap - EXIT

	echo "Waiting for VM..."
	for _ in $(seq 1 90); do
		if incus exec "$VM" -- true >/dev/null 2>&1; then
			break
		fi
		sleep 2
	done

	echo "Waiting for SSH..."
	for _ in $(seq 1 90); do
		ip="$(vm_ip)"
		if [[ -n "$ip" ]] && ssh \
			-i "$SSH_KEY" \
			-o BatchMode=yes \
			-o ConnectTimeout=5 \
			-o StrictHostKeyChecking=no \
			-o UserKnownHostsFile=/dev/null \
			root@"$ip" true >/dev/null 2>&1; then
			printf '\nVM: %s\nIP: %s\nSSH: ssh -i %q root@%s\n' "$VM" "$ip" "$SSH_KEY" "$ip"
			return
		fi
		sleep 2
	done

	fail "SSH did not become ready"
}

stop_vms() {
	incus list -c n --format csv | sed -n '/^cadock-vm-/p' | xargs -r -n1 incus stop --force
}

prune_vms() {
	incus list -c n --format csv | sed -n '/^cadock-vm-/p' | xargs -r -n1 incus delete --force
}

main() {
	require incus
	require ssh

	case "${1:-start}" in
	start)
		launch
		;;
	stop)
		stop_vms
		;;
	prune)
		prune_vms
		;;
	*)
		echo "usage: $0 [start|stop|prune]" >&2
		exit 1
		;;
	esac
}

main "$@"
