// A failing case from https://github.com/oxc-project/oxc/blob/oxlint_v1.98.0/crates/oxc_linter/src/rules/react/set_state_in_effect.rs
import {useEffect, useState} from 'react';
function Component() {
  const [state, setState] = useState(0);
  useEffect(() => {
    setState(s => s + 1);
  });
  return state;
}
