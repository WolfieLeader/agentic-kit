# Validation in Go

Go libraries and approaches for validating request data, the behavior of go-playground/validator on malformed rules, standard-library behavior around missing, `null` and zero values, and how comparable TypeScript schema libraries work.

## Libraries and approaches

| Library or approach | Rules live in | Checked by the compiler | Version (date) | Stars | Notes |
| --- | --- | --- | --- | --- | --- |
| OpenAPI 3.1 spec + oapi-codegen + kin-openapi middleware | the spec file | no (runtime) | oapi-codegen v2.8.2 (2026-10-31), kin-openapi v0.152.0 (2026-10-22) | not recorded | Spec-first; both state 3.1 support. |
| huma v2 | struct tags (`minLength`, `maximum`) | no | v2.40.0 (2026-10-27) | 4.5k | Code-first; writes OpenAPI 3.1. |
| go-playground/validator | struct tags (`validate`) | no | v10.30.6 (last push 2026-11-02) | 20,216 | About 10 years old. |
| Zog | `z.Struct(z.Shape{"name": z.String().Min(3)})` | no: shape keys are strings that must match struct field names | v0.23.0 (2026-08-30) | 1.2k | Zod-inspired. Fields are optional by default, unlike Zod. Transform and refine exist. README: breaking changes in minor versions until v1. |
| valgo | Go code: `v.Is(v.String(in.Name, "name").Not().Blank())` | yes for values; the field name is a label string | v0.9.1 (2026-08-19) | 509 | Typed with generics, no reflection over tags. Validation only, no OpenAPI. |
| ozzo-validation | Go code: `validation.Field(&a.Name, validation.Required, ...)` | field pointers yes; rules are untyped | v4.5.0 (2026-10-27) | 4.2k | Code instead of tags. Validation only. |
| Hand-written `Validate()` / `IsValid()` methods with a small project-specific error type | plain if/else | yes | no dependency | n/a | Used by Mattermost, Teleport, Prometheus, Moov ACH, Formance and the OpenTelemetry collector. Kubernetes adds `field.ErrorList`; OpenTelemetry walks configs and joins errors with `errors.Join`. |
| Protobuf + protovalidate | `.proto` annotations | rules compiled at startup | protovalidate-go v1.4.0 (2026-09-01) | not recorded | CEL rules in the `.proto` file. |
| CUE | CUE schema files | no (separate language) | v0.17.1 (2026-07-16) | 6.3k | Validates and generates OpenAPI / JSON Schema. |

Versions, dates and stars were checked on 2026-11-03; the go-playground/validator figures on 2026-11-04. The Zog and valgo entries come from their READMEs only.

Go has method expressions (`T.Method`) but no field expressions. Code reaches a struct field only through a value (a pointer to the field) or through its name. A Go struct can hold only types and string tags.

## go-playground/validator

### Malformed tags

Behavior of go-playground/validator v10.30.6 on malformed `validate` tags. `go vet` passes all of them.

| Mistake | Result |
| --- | --- |
| `validate:"mn=1"` (rule typo) | panic on first validation: `Undefined validation function 'mn' on field 'A'` |
| `validate:"max=abc"` | panic: `strconv.ParseInt: parsing "abc": invalid syntax` |
| `validate:"min=1"` on a `bool` | panic: `Bad field type bool` |
| `validate:"email"` on an `int` | no config error; every request fails validation |
| `validate:"required_if=Typ card"` (field typo) | **silently passes**: `Type` is `card`, `B` is empty, no error |
| `validate:"gtfield=Mn"` (field typo) | every request fails with a `gtfield` error |
| `valdate:"required"` (tag key typo) | **silently validates nothing** |

### Linters for `validate` tags

golangci-lint v2.15 has `musttag` (checks that tags exist; can be pointed at `validate` for `Validate.Struct`), `tagliatelle` (tag naming) and `tagalign` (alignment). None checks what a `validate` rule says. No public linter that does was found (searched 2026-11-03).

### Presence, cross-field rules and tag grammar

- Presence is lost in decoding: validator cannot tell a missing key from a zero value or from `null` unless the field is a pointer. A missing boolean key passes as `false`.
- Cross-field rules are string rules, or a struct-level function registered separately. Field names inside them are unchecked strings (`required_if=Type card`).
- The tag grammar includes `dive`, `keys`/`endkeys`, `|` for "or", and escape codes for commas.

## When mistakes in rules are first caught

For each mistake, the table names what first catches it when the rules are go-playground/validator tags and when they are a hand-written `Validate()` method: the compiler, the first request, a test with a valid body, or never.

| Mistake | go-playground/validator tags | Hand-written `Validate()` |
| --- | --- | --- |
| Rule for the wrong type | first request | compiler |
| Rule that doesn't exist | first request (panic) | n/a |
| Bad rule parameter | first request (panic) | n/a |
| Key typo against the json tag | n/a | **never** |
| Forgot a field's rules | **never** | **never** |
| Same field given rules twice | harmless | harmless |
| Cross-field rule names a different field that exists | **never** | **never** |
| Typo in an enum value (string literal) | a test with a valid body | a test with a valid body |
| Forgot the whole schema | **never** | **never** |

## Missing, null and zero values in `encoding/json/v2`

JSON has no `undefined`. A key is missing, `null`, or a value, and Go's `nil` holds only one of those. Behavior of `encoding/json/v2` and `encoding/json/jsontext` on go1.27.3:

- json/v2 decodes `null` into the zero value of any type (`go doc encoding/json/v2`). The `json.Unmarshal` documentation says: "A JSON null may be decoded into every supported Go value where it is equivalent to storing the zero value".
- json/v2 has no required-field option and does not detect missing keys. Decoding into a plain struct cannot tell a missing field from a zero value.
- `[]` decodes to a non-nil empty slice.
- `omitempty` drops empty slices and maps; `omitzero` drops only nil ones.
- `FormatNilSliceAsNull` and `FormatNilMapAsNull` exist and affect marshaling only.
- Embedded structs are inlined by json/v2 unless they have a JSON name.
- `jsontext` rejects an object that repeats a name (its duplicate-name check). `jsontext.Value.IsValid` checks syntax, UTF-8, duplicate keys and depth.
- Reading tokens from `encoding/json/jsontext` directly shows which keys were present.

## Other standard library facts

- Go regular expressions use RE2, which runs in linear time, so no regex can be made slow by its input.
- Go 1.27 has a standard `uuid` package.
- Unicode normalization needs `golang.org/x/text/unicode/norm`.

## Go 1.27 generic methods

Go 1.27 has generic methods; they compile on go1.27.3. Limits from the Go 1.27 release notes: interface methods cannot have type parameters, and a generic method cannot implement an interface.

## What OpenAPI 3.1 and JSON Schema validation covers

OpenAPI 3.1 uses JSON Schema 2020-12.

- JSON Schema checks shape. It cannot turn input into domain types.
- Cross-field rules need `if`/`then` or `dependentRequired`, and domain rules that need code cannot be expressed.
- An OpenAPI document covers HTTP only; events, configuration and internal calls are outside it.
- kin-openapi's README says its 3.1 validator puts the rejected values in its error messages.

## Schema libraries in TypeScript

### Zod

Zod provides:

- One schema gives the type, the runtime check and the OpenAPI document.
- Parse, don't validate: the output is a typed value, not a boolean.
- Required by default, unknown keys rejected (`strictObject`).
- Cross-field rules (`refine`) and conversions into domain types (`transform`).

From Zod's documentation (zod.dev/api, zod.dev/packages/core, zod.dev/blog/zod-4-6 and zod.dev/llms.txt, read 2026-11-04):

- Every schema has a `def` that "completely describes the schema, and it's JSON-serializable" (`def.type` plus `def.checks`), and a `run()` that does the parsing (zod.dev/packages/core). Checks are separate objects (`$ZodCheckMinLength`).
- `.validate()` (Zod 4.6) returns a boolean only, stops at the first issue and builds no error. It is "up to 35x faster than `.safeParse().success`" on compiled schemas with invalid input.
- `z.compile()` is an ahead-of-time compiled fast path.
- Errors carry issue codes, with `z.flattenError()`, `z.treeifyError()` and `z.prettifyError()`. "Include input in issues" is opt-in.
- `.catch()` replaces a failure with a fallback value.

### ArkType

- ArkType builds each validator once, then runs only precompiled checks ("optimized from editor to runtime").
- ArkType definitions can be strings (`"string>0"`). TypeScript's own type checker parses them, so mistakes show as type errors in the editor. Its setup page requires `strict`; editor extensions only add highlighting. ArkType does not use a lint rule.
