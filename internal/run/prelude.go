package run

import "fmt"

func LinuxSudoPrelude(action string) string {
	return fmt.Sprintf(`
if [ ! -r /etc/os-release ]; then
	echo "cannot detect operating system: /etc/os-release not found" >&2
	exit 1
fi

. /etc/os-release

case "$ID" in
	ubuntu|debian)
		;;
	*)
		echo "unsupported operating system for %s: $ID" >&2
		exit 1
		;;
esac

if [ "$(id -u)" -ne 0 ]; then
	SUDO="sudo"
else
	SUDO=""
fi

if [ -n "$SUDO" ]; then
	if ! command -v sudo >/dev/null 2>&1; then
		echo "sudo is required for %s" >&2
		exit 1
	fi
	if ! sudo -n true >/dev/null 2>&1; then
		echo "passwordless sudo is required for %s" >&2
		exit 1
	fi
fi

export SUDO
`, action, action, action)
}
