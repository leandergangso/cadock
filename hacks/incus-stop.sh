#!/usr/bin/env bash
set -euo pipefail

VM_NAME="${VM_NAME:-cadock-dev}"

if ! command -v incus >/dev/null 2>&1; then
    echo "incus is not installed" >&2
    exit 1
fi

if ! incus info "$VM_NAME" >/dev/null 2>&1; then
    echo "VM does not exist: $VM_NAME"
    exit 0
fi

echo "Stopping VM: $VM_NAME"
incus stop "$VM_NAME" --force || true

echo "Deleting VM: $VM_NAME"
incus delete "$VM_NAME" --force

echo "Deleted $VM_NAME"
