// A failing case from https://github.com/oxc-project/oxc/blob/oxlint_v1.98.0/crates/oxc_linter/src/rules/react/incompatible_library.rs
import {useReactTable} from '@tanstack/react-table';
function Component({columns, data}) {
  const table = useReactTable({columns, data});
  return <div>{table.getRowModel().rows.length}</div>;
}
