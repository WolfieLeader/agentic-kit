// A failing case from https://github.com/oxc-project/oxc/blob/oxlint_v1.98.0/crates/oxc_linter/src/rules/react/globals.rs
let someGlobal = false;
function Component() {
  const setGlobal = () => {
    someGlobal = true;
  };
  setGlobal();
  return <div>{String(someGlobal)}</div>;
}
