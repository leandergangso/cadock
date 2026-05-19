#!/bin/sh
set -eu

repo="leandergangso/cadock"
version="${CADOCK_VERSION:-latest}"
prefix="${CADOCK_INSTALL_DIR:-/usr/local/bin}"

usage() {
	cat <<'EOF'
install.sh [--version <tag>] [--prefix <dir>]

Defaults:
  version: latest
  prefix:  /usr/local/bin
EOF
}

while [ "$#" -gt 0 ]; do
	case "$1" in
		--version)
			shift
			[ "$#" -gt 0 ] || {
				echo "missing value for --version" >&2
				exit 1
			}
			version="$1"
			;;
		--prefix)
			shift
			[ "$#" -gt 0 ] || {
				echo "missing value for --prefix" >&2
				exit 1
			}
			prefix="$1"
			;;
		-h|--help)
			usage
			exit 0
			;;
		*)
			echo "unknown argument: $1" >&2
			usage >&2
			exit 1
			;;
	esac
	shift
done

os="$(uname -s | tr '[:upper:]' '[:lower:]')"
arch="$(uname -m)"

case "$os" in
	linux|darwin) ;;
	*)
		echo "unsupported operating system: $os" >&2
		exit 1
		;;
esac

case "$arch" in
	x86_64|amd64) arch="amd64" ;;
	arm64|aarch64) arch="arm64" ;;
	*)
		echo "unsupported architecture: $arch" >&2
		exit 1
		;;
esac

if [ "$version" = "latest" ]; then
	base_url="https://github.com/$repo/releases/latest/download"
else
	base_url="https://github.com/$repo/releases/download/$version"
fi

asset="cadock_${os}_${arch}.tar.gz"
tmp_dir="$(mktemp -d)"
trap 'rm -rf "$tmp_dir"' 0 1 2 15

tmp_tar="$tmp_dir/$asset"
tmp_extract="$tmp_dir/extract"
mkdir -p "$tmp_extract"

curl -fsSL "$base_url/$asset" -o "$tmp_tar"
tar -xzf "$tmp_tar" -C "$tmp_extract"

binary="$tmp_extract/cadock"
if [ ! -f "$binary" ]; then
	echo "cadock binary not found in archive" >&2
	exit 1
fi

mkdir -p "$prefix"
target="$prefix/cadock"

if [ -w "$prefix" ]; then
	install -m 0755 "$binary" "$target"
else
	if command -v sudo >/dev/null 2>&1; then
		sudo install -m 0755 "$binary" "$target"
	else
		echo "cannot write to $prefix and sudo is unavailable" >&2
		exit 1
	fi
fi

echo "installed cadock to $target"
