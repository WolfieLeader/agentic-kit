// A failing case from https://github.com/oxc-project/oxc/blob/oxlint_v1.98.0/crates/oxc_linter/src/rules/react/no_clone_element.rs
import React from 'react'; const clonedElement = React.cloneElement(<div />);
