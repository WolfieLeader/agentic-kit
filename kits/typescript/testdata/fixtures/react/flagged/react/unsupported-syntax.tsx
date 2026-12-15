// A failing case from https://github.com/oxc-project/oxc/blob/oxlint_v1.98.0/crates/oxc_linter/src/rules/react/unsupported_syntax.rs
function Component(props) {
  eval('props.x = true');
  return <div />;
}
