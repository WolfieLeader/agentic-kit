// A failing case from https://github.com/oxc-project/oxc/blob/oxlint_v1.98.0/crates/oxc_linter/src/rules/react/immutability.rs
function Component({model}) {
  model.value = 'next';
  return <div>{model.value}</div>;
}
