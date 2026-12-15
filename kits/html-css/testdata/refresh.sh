#!/bin/sh
# Rewrites the rule lists the completeness test reads, from the tools pinned in tools/package.json, one rule per
# line. Bump a tool there and in toolchain.yaml, run this, then decide every rule the test names.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
cd "$here/tools"
pnpm install --frozen-lockfile >/dev/null
node --input-type=module -e "import s from 'stylelint'; console.log(Object.keys(s.rules).sort().join('\n'))" >"$here/stylelint-rules.txt"
node --input-type=module -e "import p from 'stylelint-plugin-use-baseline'; console.log([p].flat().map((r) => r.ruleName).sort().join('\n'))" >"$here/use-baseline-rules.txt"
node --input-type=module -e "import { builtinRules } from 'html-validate'; console.log(Object.keys(builtinRules).sort().join('\n'))" >"$here/html-validate-rules.txt"
