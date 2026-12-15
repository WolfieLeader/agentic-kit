// A failing case from https://github.com/oxc-project/oxc/blob/oxlint_v1.98.0/crates/oxc_linter/src/rules/jsx_a11y/no_static_element_interactions.rs
<div onKeyUp={() => void 0} aria-hidden={false} />;
