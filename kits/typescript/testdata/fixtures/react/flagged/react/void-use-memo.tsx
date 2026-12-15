// A failing case from https://github.com/oxc-project/oxc/blob/oxlint_v1.98.0/crates/oxc_linter/src/rules/react/void_use_memo.rs
import {useMemo} from 'react';
function Component() {
  const value = useMemo(() => {}, []);
  return <div>{value}</div>;
}
