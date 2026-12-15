// A failing case from https://github.com/oxc-project/oxc/blob/oxlint_v1.98.0/crates/oxc_linter/src/rules/react/no_direct_mutation_state.rs
var Hello = createReactClass({
  render: function() {
    this.state.person.name= "bar"
    return <div>Hello {this.props.name}</div>;
  }
});
