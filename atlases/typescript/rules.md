# oxlint rules

The 889 built-in rules of oxlint v1.97.0, by plugin and category, the 62 type-aware rules, and the typescript-eslint rules that oxlint does not have. Read from source on 2026-12-13. Snapshot basis and method: [README.md](README.md).

## Method

- Source: the oxc repository at tag [`oxlint_v1.97.0`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/) (commit `574b02ecbd6084c438b4b07d73afa7cae43c514c`). No binary was run.
- The rule list is the `pub mod` entries per plugin in [`crates/oxc_linter/src/rules.rs`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules.rs). Plugin, category, fix kind, the `recommended` flag and the type-aware marker `(tsgolint)` come from each rule's `declare_oxc_lint!` or `declare_react_compiler_lint!` macro.
- Cross-checks. The generated table `RULE_NAMES: [&str; 889usize]` ([`generated/rules_enum.rs:2700`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/generated/rules_enum.rs#L2700)) has 889 entries. The rules page of the oxlint docs ([oxc.rs/docs/guide/usage/linter/rules](https://oxc.rs/docs/guide/usage/linter/rules.html), read 2026-12-13) states "Total number of rules: 889", "Rules turned on by default: 111" and "Rules with fixes available: 353". The counts below match all three.
- "On by default" follows the logic in [`apps/oxlint/src/output_formatter/json.rs:37-46`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/apps/oxlint/src/output_formatter/json.rs#L37-L46): category `correctness` in the plugins `eslint`, `unicorn`, `typescript` and `oxc`.
- "Fixable" counts rules whose macro declares a fix, suggestion or dangerous fix. Rules marked `pending` or `none`, or with no fix token, are not fixable.
- typescript-eslint rules come from [`packages/eslint-plugin/src/rules/index.ts`](https://github.com/typescript-eslint/typescript-eslint/blob/v8.75.0/packages/eslint-plugin/src/rules/index.ts) at tag `v8.75.0`. "Type-checked" means the rule's `meta.docs.requiresTypeChecking` is `true`.

## Totals

| Count | What was counted |
| ---: | --- |
| 889 | Rules registered in `rules.rs`, across 15 plugins. |
| 62 | Type-aware rules (macro name marked `(tsgolint)`). All are in the `typescript` plugin. |
| 111 | Rules on by default. 15 of them are type-aware and run only when type-aware linting is on. |
| 353 | Rules with an automatic fix or a suggestion. |
| 76 | Rules whose fix is marked `pending`. |
| 418 | Rules with the `recommended` flag (`RuleFlags::IS_RECOMMENDED`, [`rule.rs:444`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rule.rs#L444)). The flag is reported as `recommended` in `oxlint --rules -f json` ([`json.rs:59`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/apps/oxlint/src/output_formatter/json.rs#L59)). |
| 11 | Rules in the `nursery` category. |

## Categories

oxlint's own descriptions, from [`crates/oxc_linter/src/rule.rs:480-492`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rule.rs#L480-L492). The source comment on `Restriction` ([`rule.rs:469-473`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rule.rs#L469-L473)) adds: "The restriction category should, emphatically, not be enabled as a whole."

| Category | Description | Rules |
| --- | --- | ---: |
| `correctness` | Code that is outright wrong or useless. | 272 |
| `suspicious` | code that is most likely wrong or useless. | 69 |
| `pedantic` | Lints which are rather strict or have occasional false positives. | 126 |
| `perf` | Code that can be written to run faster. | 15 |
| `style` | Code that should be written in a more idiomatic way. | 295 |
| `restriction` | Lints which prevent the use of language and library features. Must not be enabled as a whole, should be considered on a case-by-case basis before enabling. | 101 |
| `nursery` | New lints that are still under development. | 11 |

## Rules by plugin and category

| Plugin | Rules | correctness | suspicious | pedantic | perf | style | restriction | nursery | Type-aware | On by default | Fixable |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `eslint` | 187 | 57 | 13 | 33 | 2 | 54 | 24 | 4 | 0 | 57 | 60 |
| `unicorn` | 138 | 13 | 11 | 48 | 3 | 49 | 13 | 1 | 0 | 13 | 97 |
| `typescript` | 113 | 27 | 16 | 26 | 0 | 25 | 17 | 2 | 62 | 27 | 60 |
| `react` | 85 | 31 | 11 | 6 | 4 | 14 | 18 | 1 | 0 | 0 | 12 |
| `vitest` | 79 | 17 | 1 | 1 | 0 | 59 | 1 | 0 | 0 | 0 | 45 |
| `jest` | 66 | 12 | 1 | 1 | 0 | 52 | 0 | 0 | 0 | 0 | 36 |
| `vue` | 46 | 31 | 2 | 0 | 0 | 10 | 3 | 0 | 0 | 0 | 9 |
| `jsx-a11y` | 36 | 35 | 0 | 0 | 0 | 0 | 1 | 0 | 0 | 0 | 10 |
| `import` | 33 | 2 | 6 | 1 | 0 | 13 | 9 | 2 | 0 | 0 | 4 |
| `oxc` | 27 | 14 | 4 | 1 | 2 | 0 | 6 | 0 | 0 | 14 | 10 |
| `jsdoc` | 27 | 9 | 0 | 9 | 0 | 7 | 2 | 0 | 0 | 0 | 6 |
| `nextjs` | 21 | 21 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 1 |
| `promise` | 16 | 3 | 3 | 0 | 0 | 7 | 2 | 1 | 0 | 0 | 2 |
| `node` | 11 | 0 | 1 | 0 | 0 | 5 | 5 | 0 | 0 | 0 | 1 |
| `react-perf` | 4 | 0 | 0 | 0 | 4 | 0 | 0 | 0 | 0 | 0 | 0 |
| **All** | **889** | **272** | **69** | **126** | **15** | **295** | **101** | **11** | **62** | **111** | **353** |

## Fix kinds

The fix token each macro declares. `none` counts 445 rules that declare no token and 15 that declare `none`. The source defines the terms ([`rule.rs:541-552`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rule.rs#L541-L552), [`fixer/fix.rs:24-36`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/fixer/fix.rs#L24-L36)): `pending` is "An auto-fix could be implemented, but it has not been yet."; `conditional` is "An auto-fix is available for some violations, but not all."; a suggestion "may change the meaning of the code"; dangerous fixes and suggestions "may break the code".

| Fix token | Rules |
| --- | ---: |
| `none` | 460 |
| `fix` | 139 |
| `suggestion` | 99 |
| `pending` | 76 |
| `conditional_fix` | 43 |
| `conditional_suggestion` | 19 |
| `conditional_fix_suggestion` | 11 |
| `fix_dangerous` | 10 |
| `fix_suggestion` | 8 |
| `dangerous_fix` | 6 |
| `dangerous_suggestion` | 5 |
| `conditional_fix_dangerous` | 3 |
| `fix_or_suggestion` | 3 |
| `dangerous_fix_suggestion` | 3 |
| `conditional_dangerous_fix` | 2 |
| `conditional_fix_or_conditional_suggestion` | 1 |
| `conditional_dangerous_fix_or_suggestion` | 1 |

## Type-aware rules

All 62 rules marked `(tsgolint)`. They run through `oxlint-tsgolint` and only when type-aware linting is on (`--type-aware` or `options.typeAware`). Without it, oxlint drops them from the rule set ([`config_store.rs:380-390`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/config/config_store.rs#L380-L390)) and its native pass skips them ([`lib.rs:407`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/lib.rs#L407)).

- **Default**: on by default once type-aware linting is on (category `correctness`).
- **Since**: the oxlint version in the macro's `version` field.
- **Description**: the macro's `short_description`, verbatim.

| Rule | Category | Default | Fix | Since | Description |
| --- | --- | --- | --- | --- | --- |
| [`typescript/await-thenable`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/await_thenable.rs#L20) | correctness | yes | `suggestion` | 1.12.0 | This rule disallows awaiting a value that is not a Thenable. |
| [`typescript/consistent-return`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/consistent_return.rs#L18) | suspicious | — | `none` | 0.0.8 | Enforce consistent return behavior in functions. |
| [`typescript/consistent-type-exports`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/consistent_type_exports.rs#L18) | style | — | `fix` | 0.0.8 | Enforce using `export type` for exports that are only used as types. |
| [`typescript/dot-notation`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/dot_notation.rs#L39) | style | — | `conditional_fix` | 1.49.0 | Enforce dot notation whenever property access can be written safely as `obj.prop`. |
| [`typescript/no-array-delete`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_array_delete.rs#L8) | correctness | yes | `suggestion` | 1.12.0 | This rule disallows using the delete operator on array values. |
| [`typescript/no-base-to-string`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_base_to_string.rs#L39) | correctness | yes | `none` | 1.12.0 | This rule requires `toString()` and `toLocaleString()` calls to only be called on objects which provide useful information when stringified. |
| [`typescript/no-confusing-void-expression`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_confusing_void_expression.rs#L25) | pedantic | — | `fix_suggestion` | 1.12.0 | This rule forbids using void expressions in confusing locations such as arrow function returns. |
| [`typescript/no-deprecated`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_deprecated.rs#L22) | pedantic | — | `none` | 1.26.0 | Disallow using code marked as `@deprecated`. |
| [`typescript/no-duplicate-type-constituents`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_duplicate_type_constituents.rs#L22) | correctness | yes | `fix` | 1.12.0 | This rule disallows duplicate constituents of union or intersection types. |
| [`typescript/no-floating-promises`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_floating_promises.rs#L42) | correctness | yes | `suggestion` | 1.11.0 | Require Promise-like statements to be handled appropriately. |
| [`typescript/no-for-in-array`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_for_in_array.rs#L8) | correctness | yes | `none` | 1.12.0 | This rule disallows iterating over an array with a for-in loop. |
| [`typescript/no-generated-empty-object-type`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_generated_empty_object_type.rs#L8) | suspicious | — | `none` | 1.86.0 | Disallow type operations that resolve to the empty object type. |
| [`typescript/no-implied-eval`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_implied_eval.rs#L8) | correctness | yes | `none` | 1.12.0 | This rule disallows the use of eval-like methods. |
| [`typescript/no-meaningless-void-operator`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_meaningless_void_operator.rs#L18) | correctness | yes | `fix_suggestion` | 1.12.0 | This rule disallows the void operator when its argument is already of type void or `undefined`. |
| [`typescript/no-misused-promises`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_misused_promises.rs#L105) | pedantic | — | `none` | 1.11.0 | Disallow Promises in places not designed to handle them. |
| [`typescript/no-misused-spread`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_misused_spread.rs#L22) | correctness | yes | `suggestion` | 1.12.0 | This rule disallows spreading syntax in places where it doesn't make sense or could cause runtime errors. |
| [`typescript/no-mixed-enums`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_mixed_enums.rs#L8) | pedantic | — | `none` | 1.12.0 | This rule disallows enums from having both string and numeric members. |
| [`typescript/no-redundant-type-constituents`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_redundant_type_constituents.rs#L8) | correctness | yes | `none` | 1.12.0 | This rule disallows type constituents of unions and intersections that are redundant. |
| [`typescript/no-unnecessary-boolean-literal-compare`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_unnecessary_boolean_literal_compare.rs#L31) | suspicious | — | `fix` | 1.12.0 | This rule disallows unnecessary equality comparisons with boolean literals. |
| [`typescript/no-unnecessary-condition`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_unnecessary_condition.rs#L64) | nursery | — | `conditional_suggestion` | 1.48.0 | Disallow conditions that are always truthy, always falsy, or always nullish based on TypeScript's type information. |
| [`typescript/no-unnecessary-qualifier`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_unnecessary_qualifier.rs#L8) | style | — | `none` | 1.49.0 | Disallow namespace qualifiers when the referenced name is already in scope. |
| [`typescript/no-unnecessary-template-expression`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_unnecessary_template_expression.rs#L8) | suspicious | — | `fix` | 1.12.0 | Disallows unnecessary template expressions (interpolations) that can be simplified. |
| [`typescript/no-unnecessary-type-arguments`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_unnecessary_type_arguments.rs#L8) | suspicious | — | `fix` | 1.12.0 | This rule disallows type arguments that are identical to the default type parameter. |
| [`typescript/no-unnecessary-type-assertion`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_unnecessary_type_assertion.rs#L25) | suspicious | — | `fix` | 1.12.0 | This rule disallows type assertions that do not change the type of an expression. |
| [`typescript/no-unnecessary-type-conversion`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_unnecessary_type_conversion.rs#L8) | suspicious | — | `suggestion` | 1.49.0 | Disallow unnecessary type conversion expressions. |
| [`typescript/no-unnecessary-type-parameters`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_unnecessary_type_parameters.rs#L8) | suspicious | — | `suggestion` | 1.49.0 | Disallow type parameters that are declared but not meaningfully used. |
| [`typescript/no-unsafe-argument`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_unsafe_argument.rs#L8) | pedantic | — | `none` | 1.12.0 | This rule disallows calling a function with an argument which is typed as `any`. |
| [`typescript/no-unsafe-assignment`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_unsafe_assignment.rs#L8) | pedantic | — | `none` | 1.12.0 | This rule disallows assigning a value with type `any` to variables and properties. |
| [`typescript/no-unsafe-call`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_unsafe_call.rs#L8) | pedantic | — | `none` | 1.12.0 | This rule disallows calling a value with type `any`. |
| [`typescript/no-unsafe-class-instance-assignment`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_unsafe_class_instance_assignment.rs#L8) | suspicious | — | `none` | 1.95.0 | Disallow using non-instance values where a class instance is expected. |
| [`typescript/no-unsafe-enum-assignment`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_unsafe_enum_assignment.rs#L8) | suspicious | — | `none` | 1.90.0 | Disallow unsafe enum assignments. |
| [`typescript/no-unsafe-enum-comparison`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_unsafe_enum_comparison.rs#L8) | suspicious | — | `suggestion` | 1.12.0 | This rule disallows comparing an enum value with a non-enum value. |
| [`typescript/no-unsafe-member-access`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_unsafe_member_access.rs#L20) | pedantic | — | `none` | 1.12.0 | This rule disallows member access on a value with type `any`. |
| [`typescript/no-unsafe-return`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_unsafe_return.rs#L8) | pedantic | — | `none` | 1.12.0 | This rule disallows returning a value with type `any` from a function. |
| [`typescript/no-unsafe-type-assertion`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_unsafe_type_assertion.rs#L8) | suspicious | — | `none` | 1.12.0 | Disallows unsafe type assertions that narrow a type. |
| [`typescript/no-unsafe-unary-minus`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_unsafe_unary_minus.rs#L8) | correctness | yes | `none` | 1.12.0 | This rule disallows using the unary minus operator on a value which is not of type 'number' \| 'bigint'. |
| [`typescript/no-useless-default-assignment`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/no_useless_default_assignment.rs#L8) | correctness | yes | `none` | 1.49.0 | Disallow default assignments that can never be used. |
| [`typescript/non-nullable-type-assertion-style`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/non_nullable_type_assertion_style.rs#L8) | restriction | — | `suggestion` | 1.12.0 | This rule prefers a non-null assertion over an explicit type cast for non-nullable types. |
| [`typescript/only-throw-error`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/only_throw_error.rs#L39) | pedantic | — | `none` | 1.12.0 | This rule disallows throwing non-Error values. |
| [`typescript/prefer-find`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/prefer_find.rs#L8) | style | — | `suggestion` | 1.49.0 | Prefer `.find(...)` over `.filter(...)[0]` for retrieving a single element. |
| [`typescript/prefer-includes`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/prefer_includes.rs#L8) | pedantic | — | `fix` | 1.29.0 | Enforce using `.includes()` instead of `.indexOf() !== -1` or `/regex/.test()`. |
| [`typescript/prefer-nullish-coalescing`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/prefer_nullish_coalescing.rs#L78) | pedantic | — | `fix` | 1.33.0 | Enforce using the nullish coalescing operator (`??`) instead of logical OR (`\|\|`) or conditional expressions when the left operand might be `null` or `undefined`. |
| [`typescript/prefer-optional-chain`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/prefer_optional_chain.rs#L56) | nursery | — | `dangerous_fix_suggestion` | 1.39.0 | Enforce using concise optional chain (`?.`) expressions. |
| [`typescript/prefer-promise-reject-errors`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/prefer_promise_reject_errors.rs#L28) | pedantic | — | `none` | 1.12.0 | This rule enforces passing an Error object to `Promise.reject()`. |
| [`typescript/prefer-readonly`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/prefer_readonly.rs#L18) | style | — | `fix` | 0.0.8 | Require class members that are never reassigned to be marked `readonly`. |
| [`typescript/prefer-readonly-parameter-types`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/prefer_readonly_parameter_types.rs#L38) | pedantic | — | `none` | 1.49.0 | Require function and method parameters to use readonly-compatible types. |
| [`typescript/prefer-reduce-type-parameter`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/prefer_reduce_type_parameter.rs#L8) | style | — | `fix` | 1.12.0 | This rule prefers using a type parameter for the accumulator in `Array#reduce()` instead of casting. |
| [`typescript/prefer-regexp-exec`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/prefer_regexp_exec.rs#L8) | style | — | `none` | 1.49.0 | Prefer `RegExp#exec()` over `String#match()` when extracting a regex match. |
| [`typescript/prefer-return-this-type`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/prefer_return_this_type.rs#L8) | style | — | `fix` | 1.12.0 | This rule enforces using `this` types for return types when possible. |
| [`typescript/prefer-string-starts-ends-with`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/prefer_string_starts_ends_with.rs#L28) | style | — | `conditional_fix` | 0.0.8 | Prefer `startsWith` and `endsWith` over manual string boundary checks. |
| [`typescript/promise-function-async`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/promise_function_async.rs#L42) | restriction | — | `conditional_fix` | 1.12.0 | This rule requires any function or method that returns a Promise to be marked as async. |
| [`typescript/related-getter-setter-pairs`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/related_getter_setter_pairs.rs#L8) | pedantic | — | `none` | 1.12.0 | This rule enforces that getters and setters for the same property are defined together and have related types. |
| [`typescript/require-array-sort-compare`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/require_array_sort_compare.rs#L24) | correctness | yes | `none` | 1.12.0 | This rule requires `Array#sort()` to be called with a comparison function. |
| [`typescript/require-await`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/require_await.rs#L8) | pedantic | — | `suggestion` | 1.12.0 | This rule disallows async functions which do not have an await expression. |
| [`typescript/restrict-plus-operands`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/restrict_plus_operands.rs#L41) | pedantic | — | `none` | 1.12.0 | This rule requires both operands of addition to be the same type and be number, string, or any. |
| [`typescript/restrict-template-expressions`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/restrict_template_expressions.rs#L63) | correctness | yes | `none` | 1.12.0 | This rule restricts the types allowed in template literal expressions. |
| [`typescript/return-await`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/return_await.rs#L35) | pedantic | — | `fix_suggestion` | 1.12.0 | This rule enforces consistent returning of awaited values from async functions. |
| [`typescript/strict-boolean-expressions`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/strict_boolean_expressions.rs#L47) | pedantic | — | `pending` | 1.25.0 | Disallow certain types in boolean expressions. |
| [`typescript/strict-void-return`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/strict_void_return.rs#L18) | pedantic | — | `none` | 0.0.8 | Disallow returning non-void values where a `void` return is expected. |
| [`typescript/switch-exhaustiveness-check`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/switch_exhaustiveness_check.rs#L44) | pedantic | — | `conditional_suggestion` | 1.12.0 | This rule requires switch statements to be exhaustive when switching on union types. |
| [`typescript/unbound-method`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/unbound_method.rs#L19) | correctness | yes | `none` | 1.12.0 | This rule enforces that unbound methods are called with their expected scope. |
| [`typescript/use-unknown-in-catch-callback-variable`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/use_unknown_in_catch_callback_variable.rs#L8) | restriction | — | `suggestion` | 1.12.0 | This rule enforces using `unknown` for catch clause variables instead of `any`. |

By category: pedantic 21, correctness 15, suspicious 12, style 9, restriction 3, nursery 2. 15 are on by default once type-aware linting is on; 31 are fixable.

### Coverage against typescript-eslint and tsgolint

- typescript-eslint v8.75.0 has 64 type-checked rules. oxlint has 62 of them as type-aware rules. The two it lacks are `naming-convention` and `prefer-destructuring`. oxlint has a non-type-aware `eslint/prefer-destructuring`.
- The oxlint-tsgolint README at [`v7.0.2009`](https://github.com/oxc-project/tsgolint/blob/v7.0.2009/README.md#L169-L237) checks 62 rules as done and leaves `naming-convention` and `prefer-destructuring` open. Its text says "61 of the 63 targeted rules are implemented" ([line 171](https://github.com/oxc-project/tsgolint/blob/v7.0.2009/README.md#L171)) and "61/63 targeted `typescript-eslint` type-aware rules implemented" ([line 23](https://github.com/oxc-project/tsgolint/blob/v7.0.2009/README.md#L23)). The 62 checked names are the same 62 that oxlint v1.97.0 registers as type-aware.

## typescript-eslint rules that oxlint does not have

typescript-eslint v8.75.0 exports 136 rules from `index.ts`. The rule file `typedef.ts` is in the folder but not in `index.ts`.

| Count | What was counted |
| ---: | --- |
| 112 | typescript-eslint rules with the same name in oxlint's `typescript` plugin. |
| 17 | typescript-eslint extension rules that oxlint covers through its `eslint` plugin. oxlint lists 18 such names in `TYPESCRIPT_COMPATIBLE_ESLINT_RULES` ([`crates/oxc_linter/src/utils/mod.rs:47-65`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/utils/mod.rs#L47-L65)); the source comment calls them "Eslint rules that have TypeScript equivalents". 17 of the 18 exist in oxlint's `eslint` plugin; `no-invalid-this` does not. |
| 7 | typescript-eslint rules with no rule of the same name in oxlint's `typescript` plugin and no entry in the compatibility list. Listed below. |
| 1 | oxlint `typescript` rule not in typescript-eslint v8.75.0: `ban-types` ([source](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/crates/oxc_linter/src/rules/typescript/ban_types.rs#L78)). |

| typescript-eslint rule | Type-checked | Description | Note |
| --- | --- | --- | --- |
| [`member-ordering`](https://github.com/typescript-eslint/typescript-eslint/blob/v8.75.0/packages/eslint-plugin/src/rules/member-ordering.ts) | no | Require a consistent member declaration order | — |
| [`naming-convention`](https://github.com/typescript-eslint/typescript-eslint/blob/v8.75.0/packages/eslint-plugin/src/rules/naming-convention.ts) | yes | Enforce naming conventions for everything across a codebase | Open item in the tsgolint README. |
| [`no-invalid-this`](https://github.com/typescript-eslint/typescript-eslint/blob/v8.75.0/packages/eslint-plugin/src/rules/no-invalid-this.ts) | no | Disallow `this` keywords outside of classes or class-like objects | In oxlint's compatibility list, but oxlint has no `eslint/no-invalid-this`. |
| [`no-type-alias`](https://github.com/typescript-eslint/typescript-eslint/blob/v8.75.0/packages/eslint-plugin/src/rules/no-type-alias.ts) | no | Disallow type aliases | Deprecated in typescript-eslint since 6.0.0. |
| [`no-unused-private-class-members`](https://github.com/typescript-eslint/typescript-eslint/blob/v8.75.0/packages/eslint-plugin/src/rules/no-unused-private-class-members.ts) | no | Disallow unused private class members | oxlint has `eslint/no-unused-private-class-members`, which is not in the compatibility list. |
| [`prefer-destructuring`](https://github.com/typescript-eslint/typescript-eslint/blob/v8.75.0/packages/eslint-plugin/src/rules/prefer-destructuring.ts) | yes | Require destructuring from arrays and/or objects | oxlint has `eslint/prefer-destructuring`, which is not in the compatibility list and is not type-aware. |
| [`sort-type-constituents`](https://github.com/typescript-eslint/typescript-eslint/blob/v8.75.0/packages/eslint-plugin/src/rules/sort-type-constituents.ts) | no | Enforce constituents of a type union/intersection to be sorted alphabetically | Deprecated in typescript-eslint since 7.13.0; replaced by `perfectionist/sort-intersection-types` and `perfectionist/sort-union-types`. |

Descriptions are typescript-eslint's `meta.docs.description`, verbatim.

## All rules by plugin

Rule names per plugin and category. **TA** marks a type-aware rule and **D** a rule on by default. Each rule's page is `https://oxc.rs/docs/guide/usage/linter/rules/<plugin>/<rule>.html` ([`json.rs:60-64`](https://github.com/oxc-project/oxc/blob/oxlint_v1.97.0/apps/oxlint/src/output_formatter/json.rs#L60-L64)).

### `eslint` (187)

- **correctness** (57): `constructor-super` (D), `for-direction` (D), `getter-return` (D), `no-async-promise-executor` (D), `no-caller` (D), `no-class-assign` (D), `no-compare-neg-zero` (D), `no-cond-assign` (D), `no-const-assign` (D), `no-constant-binary-expression` (D), `no-constant-condition` (D), `no-control-regex` (D), `no-debugger` (D), `no-delete-var` (D), `no-dupe-class-members` (D), `no-dupe-else-if` (D), `no-dupe-keys` (D), `no-duplicate-case` (D), `no-empty-character-class` (D), `no-empty-pattern` (D), `no-empty-static-block` (D), `no-eval` (D), `no-ex-assign` (D), `no-extra-boolean-cast` (D), `no-func-assign` (D), `no-global-assign` (D), `no-import-assign` (D), `no-invalid-regexp` (D), `no-irregular-whitespace` (D), `no-iterator` (D), `no-loss-of-precision` (D), `no-misleading-character-class` (D), `no-new-native-nonconstructor` (D), `no-nonoctal-decimal-escape` (D), `no-obj-calls` (D), `no-self-assign` (D), `no-setter-return` (D), `no-shadow-restricted-names` (D), `no-sparse-arrays` (D), `no-this-before-super` (D), `no-unassigned-vars` (D), `no-unreachable` (D), `no-unsafe-finally` (D), `no-unsafe-negation` (D), `no-unsafe-optional-chaining` (D), `no-unused-expressions` (D), `no-unused-labels` (D), `no-unused-private-class-members` (D), `no-unused-vars` (D), `no-useless-backreference` (D), `no-useless-catch` (D), `no-useless-escape` (D), `no-useless-rename` (D), `no-with` (D), `require-yield` (D), `use-isnan` (D), `valid-typeof` (D)
- **suspicious** (13): `block-scoped-var`, `no-extend-native`, `no-extra-bind`, `no-implied-eval`, `no-new`, `no-shadow`, `no-underscore-dangle`, `no-unexpected-multiline`, `no-unmodified-loop-condition`, `no-unneeded-ternary`, `no-useless-concat`, `no-useless-constructor`, `preserve-caught-error`
- **pedantic** (33): `accessor-pairs`, `array-callback-return`, `eqeqeq`, `max-classes-per-file`, `max-depth`, `max-lines`, `max-lines-per-function`, `max-nested-callbacks`, `no-array-constructor`, `no-case-declarations`, `no-constructor-return`, `no-else-return`, `no-fallthrough`, `no-inline-comments`, `no-inner-declarations`, `no-lonely-if`, `no-loop-func`, `no-negated-condition`, `no-new-wrappers`, `no-object-constructor`, `no-promise-executor-return`, `no-prototype-builtins`, `no-redeclare`, `no-self-compare`, `no-throw-literal`, `no-useless-return`, `no-warning-comments`, `prefer-promise-reject-errors`, `radix`, `require-await`, `require-unicode-regexp`, `sort-vars`, `symbol-description`
- **perf** (2): `no-await-in-loop`, `no-useless-call`
- **style** (54): `arrow-body-style`, `capitalized-comments`, `curly`, `default-case-last`, `default-param-last`, `func-name-matching`, `func-names`, `func-style`, `grouped-accessor-pairs`, `guard-for-in`, `id-denylist`, `id-length`, `id-match`, `init-declarations`, `logical-assignment-operators`, `max-params`, `max-statements`, `new-cap`, `no-continue`, `no-duplicate-imports`, `no-extra-label`, `no-implicit-coercion`, `no-label-var`, `no-labels`, `no-lone-blocks`, `no-magic-numbers`, `no-multi-assign`, `no-multi-str`, `no-nested-ternary`, `no-new-func`, `no-return-assign`, `no-script-url`, `no-template-curly-in-string`, `no-ternary`, `no-useless-computed-key`, `object-shorthand`, `one-var`, `operator-assignment`, `prefer-arrow-callback`, `prefer-const`, `prefer-destructuring`, `prefer-exponentiation-operator`, `prefer-named-capture-group`, `prefer-numeric-literals`, `prefer-object-has-own`, `prefer-object-spread`, `prefer-regex-literals`, `prefer-rest-params`, `prefer-spread`, `prefer-template`, `sort-imports`, `sort-keys`, `vars-on-top`, `yoda`
- **restriction** (24): `class-methods-use-this`, `complexity`, `default-case`, `no-alert`, `no-bitwise`, `no-console`, `no-div-regex`, `no-empty`, `no-empty-function`, `no-eq-null`, `no-implicit-globals`, `no-param-reassign`, `no-plusplus`, `no-proto`, `no-regex-spaces`, `no-restricted-globals`, `no-restricted-imports`, `no-restricted-properties`, `no-sequences`, `no-undefined`, `no-use-before-define`, `no-var`, `no-void`, `unicode-bom`
- **nursery** (4): `no-restricted-exports`, `no-undef`, `no-unreachable-loop`, `no-useless-assignment`

### `unicorn` (138)

- **correctness** (13): `no-await-in-promise-methods` (D), `no-empty-file` (D), `no-invalid-fetch-options` (D), `no-invalid-remove-event-listener` (D), `no-new-array` (D), `no-single-promise-in-promise-methods` (D), `no-thenable` (D), `no-unnecessary-await` (D), `no-useless-fallback-in-spread` (D), `no-useless-length-check` (D), `no-useless-spread` (D), `prefer-set-size` (D), `prefer-string-starts-ends-with` (D)
- **suspicious** (11): `consistent-function-scoping`, `no-accessor-recursion`, `no-array-fill-with-reference-type`, `no-array-reverse`, `no-array-sort`, `no-confusing-array-with`, `no-instanceof-builtins`, `no-useless-error-capture-stack-trace`, `prefer-add-event-listener`, `require-module-specifiers`, `require-post-message-target-origin`
- **pedantic** (48): `consistent-assert`, `consistent-empty-array-spread`, `escape-case`, `explicit-length-check`, `new-for-builtins`, `no-array-callback-reference`, `no-hex-escape`, `no-immediate-mutation`, `no-instanceof-array`, `no-lonely-if`, `no-negated-condition`, `no-negation-in-equality-check`, `no-new-buffer`, `no-object-as-default-parameter`, `no-static-only-class`, `no-this-assignment`, `no-typeof-undefined`, `no-unnecessary-array-flat-depth`, `no-unnecessary-array-splice-count`, `no-unnecessary-slice-end`, `no-unreadable-iife`, `no-useless-promise-resolve-reject`, `no-useless-switch-case`, `no-useless-undefined`, `prefer-array-flat`, `prefer-array-some`, `prefer-at`, `prefer-blob-reading-methods`, `prefer-code-point`, `prefer-date-now`, `prefer-dom-node-append`, `prefer-dom-node-dataset`, `prefer-dom-node-remove`, `prefer-event-target`, `prefer-import-meta-properties`, `prefer-math-min-max`, `prefer-math-trunc`, `prefer-native-coercion-functions`, `prefer-number-coercion`, `prefer-prototype-methods`, `prefer-query-selector`, `prefer-regexp-test`, `prefer-single-call`, `prefer-string-replace-all`, `prefer-string-slice`, `prefer-top-level-await`, `prefer-type-error`, `require-number-to-fixed-digits-argument`
- **perf** (3): `prefer-array-find`, `prefer-array-flat-map`, `prefer-set-has`
- **style** (49): `catch-error-name`, `consistent-date-clone`, `consistent-existence-index-check`, `consistent-template-literal-escape`, `custom-error-definition`, `empty-brace-spaces`, `error-message`, `explicit-timer-delay`, `filename-case`, `max-nested-calls`, `no-array-method-this-argument`, `no-await-expression-member`, `no-console-spaces`, `no-nested-ternary`, `no-null`, `no-unreadable-array-destructuring`, `no-useless-collection-argument`, `no-zero-fractions`, `number-literal-case`, `numeric-separators-style`, `prefer-array-index-of`, `prefer-bigint-literals`, `prefer-class-fields`, `prefer-classlist-toggle`, `prefer-default-parameters`, `prefer-dom-node-text-content`, `prefer-export-from`, `prefer-global-this`, `prefer-includes`, `prefer-keyboard-event-key`, `prefer-logical-operator-over-ternary`, `prefer-modern-dom-apis`, `prefer-negative-index`, `prefer-object-from-entries`, `prefer-optional-catch-binding`, `prefer-reflect-apply`, `prefer-response-static-json`, `prefer-spread`, `prefer-string-raw`, `prefer-string-trim-start-end`, `prefer-structured-clone`, `prefer-ternary`, `relative-url-style`, `require-array-join-separator`, `require-module-attributes`, `switch-case-braces`, `switch-case-break-position`, `text-encoding-identifier-case`, `throw-new-error`
- **restriction** (13): `import-style`, `no-abusive-eslint-disable`, `no-anonymous-default-export`, `no-array-for-each`, `no-array-reduce`, `no-document-cookie`, `no-length-as-slice-end`, `no-magic-array-flat-depth`, `no-process-exit`, `prefer-modern-math-apis`, `prefer-module`, `prefer-node-protocol`, `prefer-number-properties`
- **nursery** (1): `no-useless-iterator-to-array`

### `typescript` (113)

- **correctness** (27): `await-thenable` (TA, D), `no-array-delete` (TA, D), `no-base-to-string` (TA, D), `no-duplicate-enum-values` (D), `no-duplicate-type-constituents` (TA, D), `no-extra-non-null-assertion` (D), `no-floating-promises` (TA, D), `no-for-in-array` (TA, D), `no-implied-eval` (TA, D), `no-meaningless-void-operator` (TA, D), `no-misused-new` (D), `no-misused-spread` (TA, D), `no-non-null-asserted-optional-chain` (D), `no-redundant-type-constituents` (TA, D), `no-this-alias` (D), `no-unnecessary-parameter-property-assignment` (D), `no-unsafe-declaration-merging` (D), `no-unsafe-unary-minus` (TA, D), `no-useless-default-assignment` (TA, D), `no-useless-empty-export` (D), `no-wrapper-object-types` (D), `prefer-as-const` (D), `prefer-namespace-keyword` (D), `require-array-sort-compare` (TA, D), `restrict-template-expressions` (TA, D), `triple-slash-reference` (D), `unbound-method` (TA, D)
- **suspicious** (16): `consistent-return` (TA), `no-confusing-non-null-assertion`, `no-extraneous-class`, `no-generated-empty-object-type` (TA), `no-non-null-asserted-nullish-coalescing`, `no-unnecessary-boolean-literal-compare` (TA), `no-unnecessary-template-expression` (TA), `no-unnecessary-type-arguments` (TA), `no-unnecessary-type-assertion` (TA), `no-unnecessary-type-constraint`, `no-unnecessary-type-conversion` (TA), `no-unnecessary-type-parameters` (TA), `no-unsafe-class-instance-assignment` (TA), `no-unsafe-enum-assignment` (TA), `no-unsafe-enum-comparison` (TA), `no-unsafe-type-assertion` (TA)
- **pedantic** (26): `ban-ts-comment`, `ban-types`, `no-confusing-void-expression` (TA), `no-deprecated` (TA), `no-misused-promises` (TA), `no-mixed-enums` (TA), `no-unsafe-argument` (TA), `no-unsafe-assignment` (TA), `no-unsafe-call` (TA), `no-unsafe-function-type`, `no-unsafe-member-access` (TA), `no-unsafe-return` (TA), `only-throw-error` (TA), `prefer-enum-initializers`, `prefer-includes` (TA), `prefer-nullish-coalescing` (TA), `prefer-promise-reject-errors` (TA), `prefer-readonly-parameter-types` (TA), `prefer-ts-expect-error`, `related-getter-setter-pairs` (TA), `require-await` (TA), `restrict-plus-operands` (TA), `return-await` (TA), `strict-boolean-expressions` (TA), `strict-void-return` (TA), `switch-exhaustiveness-check` (TA)
- **style** (25): `adjacent-overload-signatures`, `array-type`, `ban-tslint-comment`, `class-literal-property-style`, `consistent-generic-constructors`, `consistent-indexed-object-style`, `consistent-type-assertions`, `consistent-type-definitions`, `consistent-type-exports` (TA), `consistent-type-imports`, `dot-notation` (TA), `method-signature-style`, `no-empty-interface`, `no-inferrable-types`, `no-unnecessary-qualifier` (TA), `parameter-properties`, `prefer-find` (TA), `prefer-for-of`, `prefer-function-type`, `prefer-readonly` (TA), `prefer-reduce-type-parameter` (TA), `prefer-regexp-exec` (TA), `prefer-return-this-type` (TA), `prefer-string-starts-ends-with` (TA), `unified-signatures`
- **restriction** (17): `explicit-function-return-type`, `explicit-member-accessibility`, `explicit-module-boundary-types`, `no-dynamic-delete`, `no-empty-object-type`, `no-explicit-any`, `no-import-type-side-effects`, `no-invalid-void-type`, `no-namespace`, `no-non-null-assertion`, `no-require-imports`, `no-restricted-types`, `no-var-requires`, `non-nullable-type-assertion-style` (TA), `prefer-literal-enum-member`, `promise-function-async` (TA), `use-unknown-in-catch-callback-variable` (TA)
- **nursery** (2): `no-unnecessary-condition` (TA), `prefer-optional-chain` (TA)

### `react` (85)

- **correctness** (31): `error-boundaries`, `exhaustive-deps`, `forward-ref-uses-ref`, `globals`, `immutability`, `incompatible-library`, `jsx-key`, `jsx-no-duplicate-props`, `jsx-no-undef`, `jsx-props-no-spread-multi`, `no-children-prop`, `no-danger-with-children`, `no-did-mount-set-state`, `no-did-update-set-state`, `no-direct-mutation-state`, `no-find-dom-node`, `no-is-mounted`, `no-render-return-value`, `no-string-refs`, `no-this-in-sfc`, `no-unsafe`, `no-will-update-set-state`, `preserve-manual-memoization`, `purity`, `refs`, `set-state-in-effect`, `set-state-in-render`, `static-components`, `use-memo`, `void-dom-elements-no-children`, `void-use-memo`
- **suspicious** (11): `capitalized-calls`, `exhaustive-effect-dependencies`, `hooks`, `iframe-missing-sandbox`, `jsx-no-comment-textnodes`, `jsx-no-script-url`, `memo-dependencies`, `no-namespace`, `no-unstable-nested-components`, `react-in-jsx-scope`, `style-prop-object`
- **pedantic** (6): `checked-requires-onchange-or-readonly`, `display-name`, `jsx-no-target-blank`, `jsx-no-useless-fragment`, `no-unescaped-entities`, `rules-of-hooks`
- **perf** (4): `jsx-no-constructed-context-values`, `no-array-index-key`, `no-deriving-state-in-effects`, `no-object-type-as-default-prop`
- **style** (14): `function-component-definition`, `hook-use-state`, `jsx-boolean-value`, `jsx-curly-brace-presence`, `jsx-fragments`, `jsx-handler-names`, `jsx-max-depth`, `jsx-pascal-case`, `jsx-props-no-spreading`, `no-redundant-should-component-update`, `no-set-state`, `prefer-es6-class`, `self-closing-comp`, `state-in-constructor`
- **restriction** (18): `button-has-type`, `forbid-component-props`, `forbid-dom-props`, `forbid-elements`, `invariant`, `jsx-filename-extension`, `jsx-no-literals`, `no-clone-element`, `no-danger`, `no-multi-comp`, `no-react-children`, `no-unknown-property`, `only-export-components`, `prefer-function-component`, `rule-suppression`, `syntax`, `todo`, `unsupported-syntax`
- **nursery** (1): `require-render-return`

### `vitest` (79)

- **correctness** (17): `expect-expect`, `hoisted-apis-on-top`, `no-conditional-expect`, `no-conditional-tests`, `no-disabled-tests`, `no-focused-tests`, `no-standalone-expect`, `prefer-snapshot-hint`, `require-awaited-expect-poll`, `require-local-test-context-for-concurrent-snapshots`, `require-mock-type-parameters`, `require-to-throw-message`, `valid-describe-callback`, `valid-expect`, `valid-expect-in-promise`, `valid-title`, `warn-todo`
- **suspicious** (1): `no-commented-out-tests`
- **pedantic** (1): `no-conditional-in-test`
- **style** (59): `consistent-each-for`, `consistent-test-filename`, `consistent-test-it`, `consistent-vitest-vi`, `max-expects`, `max-nested-describe`, `no-alias-methods`, `no-duplicate-hooks`, `no-hooks`, `no-identical-title`, `no-import-node-test`, `no-importing-vitest-globals`, `no-interpolation-in-snapshots`, `no-large-snapshots`, `no-mocks-import`, `no-restricted-matchers`, `no-restricted-vi-methods`, `no-test-prefixes`, `no-test-return-statement`, `no-unneeded-async-expect-function`, `padding-around-after-all-blocks`, `padding-around-after-each-blocks`, `padding-around-all`, `padding-around-before-all-blocks`, `padding-around-before-each-blocks`, `padding-around-describe-blocks`, `padding-around-expect-groups`, `padding-around-test-blocks`, `prefer-called-exactly-once-with`, `prefer-called-once`, `prefer-called-times`, `prefer-called-with`, `prefer-comparison-matcher`, `prefer-describe-function-title`, `prefer-each`, `prefer-equality-matcher`, `prefer-expect-assertions`, `prefer-expect-resolves`, `prefer-expect-type-of`, `prefer-hooks-in-order`, `prefer-hooks-on-top`, `prefer-import-in-mock`, `prefer-importing-vitest-globals`, `prefer-lowercase-title`, `prefer-mock-promise-shorthand`, `prefer-mock-return-shorthand`, `prefer-spy-on`, `prefer-strict-boolean-matchers`, `prefer-strict-equal`, `prefer-to-be`, `prefer-to-be-falsy`, `prefer-to-be-object`, `prefer-to-be-truthy`, `prefer-to-contain`, `prefer-to-have-been-called-times`, `prefer-to-have-length`, `prefer-todo`, `require-hook`, `require-top-level-describe`
- **restriction** (1): `require-test-timeout`

### `jest` (66)

- **correctness** (12): `expect-expect`, `no-conditional-expect`, `no-disabled-tests`, `no-export`, `no-focused-tests`, `no-standalone-expect`, `prefer-snapshot-hint`, `require-to-throw-message`, `valid-describe-callback`, `valid-expect`, `valid-expect-in-promise`, `valid-title`
- **suspicious** (1): `no-commented-out-tests`
- **pedantic** (1): `no-conditional-in-test`
- **style** (52): `consistent-test-it`, `max-expects`, `max-nested-describe`, `no-alias-methods`, `no-confusing-set-timeout`, `no-deprecated-functions`, `no-done-callback`, `no-duplicate-hooks`, `no-hooks`, `no-identical-title`, `no-interpolation-in-snapshots`, `no-jasmine-globals`, `no-large-snapshots`, `no-mocks-import`, `no-restricted-jest-methods`, `no-restricted-matchers`, `no-test-prefixes`, `no-test-return-statement`, `no-unneeded-async-expect-function`, `no-untyped-mock-factory`, `padding-around-after-all-blocks`, `padding-around-after-each-blocks`, `padding-around-all`, `padding-around-before-all-blocks`, `padding-around-before-each-blocks`, `padding-around-describe-blocks`, `padding-around-expect-groups`, `padding-around-test-blocks`, `prefer-called-with`, `prefer-comparison-matcher`, `prefer-each`, `prefer-ending-with-an-expect`, `prefer-equality-matcher`, `prefer-expect-assertions`, `prefer-expect-resolves`, `prefer-hooks-in-order`, `prefer-hooks-on-top`, `prefer-importing-jest-globals`, `prefer-jest-mocked`, `prefer-lowercase-title`, `prefer-mock-promise-shorthand`, `prefer-mock-return-shorthand`, `prefer-spy-on`, `prefer-strict-equal`, `prefer-to-be`, `prefer-to-contain`, `prefer-to-have-been-called`, `prefer-to-have-been-called-times`, `prefer-to-have-length`, `prefer-todo`, `require-hook`, `require-top-level-describe`

### `vue` (46)

- **correctness** (31): `no-arrow-functions-in-watch`, `no-async-in-computed-properties`, `no-computed-properties-in-data`, `no-deprecated-data-object-declaration`, `no-deprecated-delete-set`, `no-deprecated-destroyed-lifecycle`, `no-deprecated-events-api`, `no-deprecated-model-definition`, `no-deprecated-props-default-this`, `no-deprecated-vue-config-keycodes`, `no-dupe-keys`, `no-export-in-script-setup`, `no-expose-after-await`, `no-lifecycle-after-await`, `no-reserved-component-names`, `no-reserved-keys`, `no-reserved-props`, `no-shared-component-data`, `no-side-effects-in-computed-properties`, `no-this-in-before-route-enter`, `no-watch-after-await`, `prefer-import-from-vue`, `require-prop-type-constructor`, `require-render-return`, `require-slots-as-functions`, `return-in-computed-property`, `return-in-emits-validator`, `valid-define-emits`, `valid-define-options`, `valid-define-props`, `valid-next-tick`
- **suspicious** (2): `no-required-prop-with-default`, `require-default-export`
- **style** (10): `component-definition-name-casing`, `define-emits-declaration`, `define-props-declaration`, `define-props-destructuring`, `next-tick-style`, `prop-name-casing`, `require-default-prop`, `require-direct-export`, `require-prop-types`, `require-typed-ref`
- **restriction** (3): `max-props`, `no-import-compiler-macros`, `no-multiple-slot-args`

### `jsx-a11y` (36)

- **correctness** (35): `alt-text`, `anchor-has-content`, `anchor-is-valid`, `aria-activedescendant-has-tabindex`, `aria-props`, `aria-proptypes`, `aria-role`, `aria-unsupported-elements`, `autocomplete-valid`, `click-events-have-key-events`, `control-has-associated-label`, `heading-has-content`, `html-has-lang`, `iframe-has-title`, `img-redundant-alt`, `interactive-supports-focus`, `label-has-associated-control`, `lang`, `media-has-caption`, `mouse-events-have-key-events`, `no-access-key`, `no-aria-hidden-on-focusable`, `no-autofocus`, `no-distracting-elements`, `no-interactive-element-to-noninteractive-role`, `no-noninteractive-element-interactions`, `no-noninteractive-element-to-interactive-role`, `no-noninteractive-tabindex`, `no-redundant-roles`, `no-static-element-interactions`, `prefer-tag-over-role`, `role-has-required-aria-props`, `role-supports-aria-props`, `scope`, `tabindex-no-positive`
- **restriction** (1): `anchor-ambiguous-text`

### `import` (33)

- **correctness** (2): `default`, `namespace`
- **suspicious** (6): `no-absolute-path`, `no-empty-named-blocks`, `no-named-as-default`, `no-named-as-default-member`, `no-self-import`, `no-unassigned-import`
- **pedantic** (1): `max-dependencies`
- **style** (13): `consistent-type-specifier-style`, `exports-last`, `first`, `group-exports`, `newline-after-import`, `no-anonymous-default-export`, `no-duplicates`, `no-mutable-exports`, `no-named-default`, `no-named-export`, `no-namespace`, `no-nodejs-modules`, `prefer-default-export`
- **restriction** (9): `extensions`, `no-amd`, `no-commonjs`, `no-cycle`, `no-default-export`, `no-dynamic-require`, `no-relative-parent-imports`, `no-webpack-loader-syntax`, `unambiguous`
- **nursery** (2): `export`, `named`

### `oxc` (27)

- **correctness** (14): `bad-array-method-on-arguments` (D), `bad-char-at-comparison` (D), `bad-comparison-sequence` (D), `bad-match-all-arg` (D), `bad-min-max-func` (D), `bad-object-literal-comparison` (D), `bad-replace-all-arg` (D), `const-comparisons` (D), `double-comparisons` (D), `erasing-op` (D), `missing-throw` (D), `number-arg-out-of-range` (D), `only-used-in-recursion` (D), `uninvoked-array-callback` (D)
- **suspicious** (4): `approx-constant`, `misrefactored-assign-op`, `no-async-endpoint-handlers`, `no-this-in-exported-function`
- **pedantic** (1): `branches-sharing-code`
- **perf** (2): `no-accumulating-spread`, `no-map-spread`
- **restriction** (6): `bad-bitwise-operator`, `no-async-await`, `no-barrel-file`, `no-const-enum`, `no-optional-chaining`, `no-rest-spread-properties`

### `jsdoc` (27)

- **correctness** (9): `check-property-names`, `check-tag-names`, `implements-on-classes`, `no-defaults`, `require-property`, `require-property-description`, `require-property-name`, `require-property-type`, `require-yields`
- **pedantic** (9): `require-param`, `require-param-description`, `require-param-name`, `require-param-type`, `require-returns`, `require-returns-description`, `require-returns-type`, `require-throws-type`, `require-yields-type`
- **style** (7): `no-bad-blocks`, `no-blank-blocks`, `require-asterisk-prefix`, `require-hyphen-before-param-description`, `require-template-description`, `require-throws-description`, `require-yields-description`
- **restriction** (2): `check-access`, `empty-tags`

### `nextjs` (21)

- **correctness** (21): `google-font-display`, `google-font-preconnect`, `inline-script-id`, `next-script-for-ga`, `no-assign-module-variable`, `no-async-client-component`, `no-before-interactive-script-outside-document`, `no-css-tags`, `no-document-import-in-page`, `no-duplicate-head`, `no-head-element`, `no-head-import-in-document`, `no-html-link-for-pages`, `no-img-element`, `no-page-custom-font`, `no-script-component-in-head`, `no-styled-jsx-in-document`, `no-sync-scripts`, `no-title-in-document-head`, `no-typos`, `no-unwanted-polyfillio`

### `promise` (16)

- **correctness** (3): `no-callback-in-promise`, `no-new-statics`, `valid-params`
- **suspicious** (3): `always-return`, `no-multiple-resolved`, `no-promise-in-callback`
- **style** (7): `avoid-new`, `no-nesting`, `no-return-wrap`, `param-names`, `prefer-await-to-callbacks`, `prefer-await-to-then`, `prefer-catch`
- **restriction** (2): `catch-or-return`, `spec-only`
- **nursery** (1): `no-return-in-finally`

### `node` (11)

- **suspicious** (1): `no-exports-assign`
- **style** (5): `callback-return`, `exports-style`, `global-require`, `no-mixed-requires`, `no-sync`
- **restriction** (5): `handle-callback-err`, `no-new-require`, `no-path-concat`, `no-process-env`, `no-top-level-await`

### `react-perf` (4)

- **perf** (4): `jsx-no-jsx-as-prop`, `jsx-no-new-array-as-prop`, `jsx-no-new-function-as-prop`, `jsx-no-new-object-as-prop`
