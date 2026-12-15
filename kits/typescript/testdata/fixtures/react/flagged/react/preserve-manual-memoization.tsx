// A failing case from https://github.com/oxc-project/oxc/blob/oxlint_v1.98.0/crates/oxc_linter/src/rules/react/preserve_manual_memoization.rs
import {useCallback} from 'react';
function useFoo(props) {
  const x = [];
  useHook();
  x.push(props);
  return useCallback(() => {
    doSomething();
    doSomethingElse();
    return [x];
  }, [x]);
}
