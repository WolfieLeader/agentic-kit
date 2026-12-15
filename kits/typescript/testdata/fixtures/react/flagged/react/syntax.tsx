// A failing case from https://github.com/oxc-project/oxc/blob/oxlint_v1.98.0/crates/oxc_linter/src/rules/react/syntax.rs
function Component() {
  const x = 0;
  x = 1;
  return <div>{x}</div>;
}
