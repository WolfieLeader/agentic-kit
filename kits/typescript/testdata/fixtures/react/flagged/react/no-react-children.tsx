// A failing case from https://github.com/oxc-project/oxc/blob/oxlint_v1.98.0/crates/oxc_linter/src/rules/react/no_react_children.rs
import { Children as C } from 'react'; C.toArray(x)
