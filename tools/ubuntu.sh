#!/bin/sh
# Installs the tools of tools.tsv on Ubuntu (amd64 or arm64), each at its pinned release and
# checked against its pinned sha256 before anything is installed.
#
#   sh tools/ubuntu.sh            installs into /usr/local (run as root)
#   PREFIX="$HOME/.local" sh tools/ubuntu.sh
#
# It needs curl, tar, unzip and sha256sum, and installs nothing else.
set -eu

prefix="${PREFIX:-/usr/local}"
list="$(dirname "$0")/tools.tsv"

for need in curl tar unzip sha256sum; do
	if ! command -v "$need" >/dev/null 2>&1; then
		echo "ubuntu.sh: $need is missing: install it first (apt-get install -y curl tar unzip coreutils)" >&2
		exit 2
	fi
done

case "$(uname -m)" in
x86_64) arch=amd64 ;;
aarch64 | arm64) arch=arm64 ;;
*)
	echo "ubuntu.sh: unsupported architecture $(uname -m)" >&2
	exit 2
	;;
esac

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
mkdir -p "$prefix/bin"

tab="$(printf '\t')"
installed=0

while IFS="$tab" read -r name version for_arch url sum member; do
	case "$name" in '' | '#'*) continue ;; esac
	[ "$for_arch" = "$arch" ] || continue

	file="$work/$name"
	curl --fail --silent --show-error --location --max-time 300 --output "$file" "$url"

	if ! echo "$sum  $file" | sha256sum --check --status; then
		echo "ubuntu.sh: $name $version: the download does not match its pinned sha256" >&2
		exit 1
	fi

	if [ "$name" = go ]; then
		# The Go release is a tree, not one binary: it goes to $prefix/go, with links in bin.
		rm -rf "$prefix/go"
		tar -xzf "$file" -C "$prefix"
		ln -sf "$prefix/go/bin/go" "$prefix/bin/go"
		ln -sf "$prefix/go/bin/gofmt" "$prefix/bin/gofmt"
	elif [ "$name" = pnpm ]; then
		# pnpm's binary loads the dist folder beside it: the archive goes to $prefix/pnpm.
		rm -rf "$prefix/pnpm"
		mkdir -p "$prefix/pnpm"
		tar -xzf "$file" -C "$prefix/pnpm"
		ln -sf "$prefix/pnpm/pnpm" "$prefix/bin/pnpm"
	else
		bin="$(basename "${member:-$name}")"
		case "$url" in
		*.tar.gz) tar -xzf "$file" -C "$work" "$member" && mv "$work/$member" "$work/$bin.new" ;;
		*.zip) unzip -q -o "$file" "$member" -d "$work" && mv "$work/$member" "$work/$bin.new" ;;
		*) mv "$file" "$work/$name.new" && bin="$name" ;;
		esac
		install -m 0755 "$work/$bin.new" "$prefix/bin/$bin"
	fi

	echo "$name $version"
	installed=$((installed + 1))
done <"$list"

if [ "$installed" -eq 0 ]; then
	echo "ubuntu.sh: nothing in $list is for $arch" >&2
	exit 1
fi
