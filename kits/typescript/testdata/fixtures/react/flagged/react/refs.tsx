// A failing case from https://github.com/oxc-project/oxc/blob/oxlint_v1.98.0/crates/oxc_linter/src/rules/react/refs.rs
function Component() {
  const ref = useRef(null);
  ref.current = 1;
  return null;
}
