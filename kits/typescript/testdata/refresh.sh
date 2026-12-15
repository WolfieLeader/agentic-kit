#!/bin/sh
# Rewrites oxlint-rules.jsonl from the oxlint pinned in toolchain.yaml, one rule per line. Run it after a bump,
# then decide every rule the completeness test names.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
version=$(sed -n '/- name: oxlint$/{n;s/.*version: //p;}' "$here/../toolchain.yaml")
work=$(mktemp -d)
trap 'rm -r "$work"' EXIT
cd "$work"
pnpm dlx "oxlint@$version" --rules -f json |
	jq -c '[.[] | {scope, value, category, type_aware}] | sort_by(.scope, .value) | .[]' >"$here/oxlint-rules.jsonl"
