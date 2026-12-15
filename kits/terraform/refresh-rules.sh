#!/bin/sh
# Writes testdata/rules/<ruleset>.txt from the TFLint and ruleset binaries on PATH: the bundled
# terraform ruleset from tflint itself, the others from tflint-ruleset-<name>. Run it after a pin
# moves, then decide every rule the tests name as new or gone in rules/<ruleset>.yaml.
set -eu

here="$(cd "$(dirname "$0")" && pwd)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

(cd "$here/testdata/rulenames" && go build -o "$work/rulenames" .)

"$work/rulenames" "$(command -v tflint)" --act-as-bundled-plugin >"$here/testdata/rules/terraform.txt"
for name in aws azurerm google; do
	"$work/rulenames" "$(command -v "tflint-ruleset-$name")" >"$here/testdata/rules/$name.txt"
done

echo "refresh-rules.sh: wrote $here/testdata/rules"
