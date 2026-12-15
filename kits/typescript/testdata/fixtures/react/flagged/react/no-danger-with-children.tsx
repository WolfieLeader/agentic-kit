// A failing case from https://github.com/oxc-project/oxc/blob/oxlint_v1.98.0/crates/oxc_linter/src/rules/react/no_danger_with_children.rs
const props = { dangerouslySetInnerHTML: { __html: "HTML" } };
<div {...props}>Children</div>
