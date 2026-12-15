// A failing case from https://github.com/oxc-project/oxc/blob/oxlint_v1.98.0/crates/oxc_linter/src/rules/react/use_memo.rs
import {useMemo} from 'react';
function Component({a}) {
  const x = useMemo(async () => {
    await a;
  }, [a]);
  return <div>{x}</div>;
}
