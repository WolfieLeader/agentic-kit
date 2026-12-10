#!/bin/sh
# Installs the tools on macOS: Homebrew formulae from Brewfile, plus direct
# checksum-verified GitHub releases for tools not in Homebrew core (squawk).
#
#   sh tools/macos.sh                      installs direct binaries into $HOME/.local/bin
#   PREFIX=/usr/local sh tools/macos.sh
set -eu

here="$(dirname "$0")"
prefix="${PREFIX:-$HOME/.local}"

brew bundle --file "$here/Brewfile"

case "$(uname -m)" in
arm64)
	squawk_url="https://github.com/sbdchd/squawk/releases/download/v2.75.0/squawk-darwin-arm64"
	squawk_sum="7bf59e81ba20e523cf31bfad4cb2664fec300456bf9014b35cba6d49e5d5c5aa"
	;;
x86_64)
	squawk_url="https://github.com/sbdchd/squawk/releases/download/v2.75.0/squawk-darwin-x64"
	squawk_sum="d688d4940b29f08a138ffe5a133e781593d790c2b5f8f301865ddbcc4c90fc2f"
	;;
*)
	echo "macos.sh: unsupported architecture $(uname -m)" >&2
	exit 2
	;;
esac

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
mkdir -p "$prefix/bin"

curl --fail --silent --show-error --location --max-time 300 --output "$work/squawk" "$squawk_url"
if ! echo "$squawk_sum  $work/squawk" | shasum -a 256 --check --status; then
	echo "macos.sh: squawk v2.75.0: the download does not match its pinned sha256" >&2
	exit 1
fi

install -m 0755 "$work/squawk" "$prefix/bin/squawk"
echo "squawk v2.75.0 -> $prefix/bin/squawk"
