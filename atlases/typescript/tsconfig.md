# tsconfig

The compiler options of TypeScript 7.0 that change how strictly code is checked, their 7.0 defaults, the options and values 7.0 removed, the settings Node.js 26 lists for type stripping, and how many of the 355 surveyed repositories set each one. Read from source on 2026-12-13. Snapshot basis and method: [README.md](README.md).

## Method

- Source: microsoft/TypeScript at tag `v7.0.2` (commit `1e4744d68260a7cb91b62b12edc3f6a2187faaf1`), the native (Go) compiler. Option declarations are in [`tsc/internal/tsoptions/declscompiler.go`](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go), which declares 135 options. **Line** links to the option's `Name:` line there.
- **Default** is the option's `DefaultValueDescription` in that file. When it names a diagnostic message, the message text from [`tsc/internal/diagnostics/diagnostics_generated.go`](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/diagnostics/diagnostics_generated.go) is quoted. "unset" means the declared default is `core.TSUnknown`.
- **Help text** is the option's `Description` message, verbatim.
- **Survey**: repositories in [repos.md](repos.md) whose effective root `compilerOptions` set the option to `true` / `false`, out of 355. Most surveyed repositories declare TypeScript 5 or 6, where several defaults differ from 7.0. See repos.md for how the effective options were read.

## Options

### The `strict` family

`strict` and the eight options declared with `strictFlag: true`, whose default reads "`true`, unless `strict` is `false`". `alwaysStrict` and `stableTypeOrdering` sit here too: 7.0 rejects `alwaysStrict: false`, and the announcement says `stableTypeOrdering` "cannot be turned off".

| Option | Line | Default in 7.0 | Help text | Survey `true` | Survey `false` |
| --- | ---: | --- | --- | ---: | ---: |
| `strict` | [532](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L532) | `true` | Enable all strict type-checking options. | 288 | 11 |
| `noImplicitAny` | [545](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L545) | `true`, unless `strict` is `false` | Enable error reporting for expressions and declarations with an implied 'any' type. | 50 | 19 |
| `strictNullChecks` | [555](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L555) | `true`, unless `strict` is `false` | When type checking, take into account 'null' and 'undefined'. | 48 | 5 |
| `strictFunctionTypes` | [565](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L565) | `true`, unless `strict` is `false` | When assigning functions, check to ensure parameters and the return values are subtype-compatible. | 21 | 0 |
| `strictBindCallApply` | [575](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L575) | `true`, unless `strict` is `false` | Check that the arguments for 'bind', 'call', and 'apply' methods match the original function. | 17 | 3 |
| `strictPropertyInitialization` | [585](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L585) | `true`, unless `strict` is `false` | Check for class properties that are declared but not set in the constructor. | 15 | 9 |
| `strictBuiltinIteratorReturn` | [595](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L595) | `true`, unless `strict` is `false` | Built-in iterators are instantiated with a 'TReturn' type of 'undefined' instead of 'any'. | 2 | 0 |
| `noImplicitThis` | [605](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L605) | `true`, unless `strict` is `false` | Enable error reporting when 'this' is given the type 'any'. | 35 | 2 |
| `useUnknownInCatchVariables` | [615](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L615) | `true`, unless `strict` is `false` | Default catch clause variables as 'unknown' instead of 'any'. | 7 | 12 |
| `alwaysStrict` | [625](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L625) | `true` | Ensure 'use strict' is always emitted. | 20 | 1 |
| `stableTypeOrdering` | [635](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L635) | `true` | Ensure types are ordered stably and deterministically across compilations. | 1 | 0 |

### Checks outside `strict`

Type-checking options that `strict` does not turn on.

| Option | Line | Default in 7.0 | Help text | Survey `true` | Survey `false` |
| --- | ---: | --- | --- | ---: | ---: |
| `noUncheckedIndexedAccess` | [692](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L692) | `false` | Add 'undefined' to a type when accessed using an index. | 75 | 13 |
| `exactOptionalPropertyTypes` | [664](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L664) | `false` | Interpret optional property types as written, rather than adding 'undefined'. | 44 | 9 |
| `noImplicitOverride` | [701](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L701) | `false` | Ensure overriding members in derived classes are marked with an override modifier. | 81 | 3 |
| `noImplicitReturns` | [673](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L673) | `false` | Enable error reporting for codepaths that do not explicitly return in a function. | 88 | 11 |
| `noFallthroughCasesInSwitch` | [682](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L682) | `false` | Enable error reporting for fallthrough cases in switch statements. | 112 | 1 |
| `noPropertyAccessFromIndexSignature` | [710](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L710) | `false` | Enforces using indexed accessors for keys declared using an indexed type. | 21 | 12 |
| `noUnusedLocals` | [646](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L646) | `false` | Enable error reporting when local variables aren't read. | 102 | 29 |
| `noUnusedParameters` | [655](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L655) | `false` | Raise an error when a function parameter isn't read. | 80 | 28 |
| `allowUnreachableCode` | [1144](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L1144) | unset | Disable error reporting for unreachable code. | 0 | 23 |
| `allowUnusedLabels` | [1134](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L1134) | unset | Disable error reporting for unused labels. | 0 | 19 |

### Module syntax and single-file transpilation

Options that limit syntax to what a per-file transpiler or a type-stripping runtime can handle, or that check imports.

| Option | Line | Default in 7.0 | Help text | Survey `true` | Survey `false` |
| --- | ---: | --- | --- | ---: | ---: |
| `verbatimModuleSyntax` | [494](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L494) | `false` | Do not transform or elide any imports or exports not marked as type-only, ensuring they are written in the output file's format based on the 'module' setting. | 81 | 7 |
| `isolatedModules` | [486](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L486) | `false` | Ensure that each file can be safely transpiled without relying on other imports. | 147 | 3 |
| `erasableSyntaxOnly` | [513](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L513) | `false` | Do not allow runtime constructs that are not part of ECMAScript. | 29 | 1 |
| `isolatedDeclarations` | [504](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L504) | `false` | Require sufficient annotation on exports so other tools can trivially generate declaration files. | 10 | 1 |
| `rewriteRelativeImportExtensions` | [843](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L843) | `false` | Rewrite '.ts', '.tsx', '.mts', and '.cts' file extensions in relative import paths to their JavaScript equivalent in output files. | 22 | 1 |
| `allowImportingTsExtensions` | [833](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L833) | `false` | Allow imports to include TypeScript file extensions. Requires '--moduleResolution bundler' and either '--noEmit' or '--emitDeclarationOnly' to be set. | 88 | 1 |
| `noUncheckedSideEffectImports` | [875](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L875) | `true` | Check side effect imports. | 14 | 9 |
| `forceConsistentCasingInFileNames` | [1154](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L1154) | `true` | Ensure that casing is correct in imports. | 164 | 5 |
| `esModuleInterop` | [798](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L798) | `true` | Emit additional JavaScript to ease support for importing CommonJS modules. This enables 'allowSyntheticDefaultImports' for type compatibility. | 237 | 4 |
| `allowSyntheticDefaultImports` | [789](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L789) | `true` | Allow 'import x from y' when a module doesn't have a default export. | 86 | 0 |
| `libReplacement` | [522](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L522) | `false` | Enable lib replacement. | 0 | 5 |

### Coverage and emit

Options that decide which files are checked and whether errors block output.

| Option | Line | Default in 7.0 | Help text | Survey `true` | Survey `false` |
| --- | ---: | --- | --- | ---: | ---: |
| `skipLibCheck` | [1125](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L1125) | `false` | Skip type checking all .d.ts files. | 294 | 3 |
| `skipDefaultLibCheck` | [987](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L987) | `false` | Skip type checking .d.ts files that are included with TypeScript. | 12 | 1 |
| `noCheck` | [179](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L179) | `false` | Disable full type checking (only critical parse and emit errors will be reported). | 1 | 1 |
| `noEmit` | [197](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L197) | `false` | Disable emitting files from a compilation. | 153 | 10 |
| `noEmitOnError` | [1095](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L1095) | `false` | Disable emitting files if any type checking errors are reported. | 20 | 5 |
| `allowJs` | [364](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L364) | `false`, unless `checkJs` is set | Allow JavaScript files to be a part of your program. Use the 'checkJs' option to get errors from these files. | 89 | 22 |
| `checkJs` | [374](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L374) | `false` | Enable error reporting in type-checked JavaScript files. | 14 | 18 |
| `noErrorTruncation` | [1014](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L1014) | `false` | Disable truncating types in error messages. | 17 | 4 |
| `deduplicatePackages` | [189](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L189) | `true` | Deduplicate packages with the same name and version. | 0 | 0 |
| `types` | [780](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L780) | — | Specify type package names to be included without being referenced in a source file. | a list 161, `[]` 12, `["*"]` 2 | — |
| `module` | [338](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L338) | unset | Specify what module code is generated. | `esnext` 162, `nodenext` 73, `commonjs` 27 | — |
| `moduleResolution` | [722](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L722) | `nodenext` if `module` is `nodenext`; `node16` if `module` is `node16` or `node18`; otherwise, `bundler`. | Specify how TypeScript looks up a file from a given module specifier. | `bundler` 183, `nodenext` 64, `node` 33 | — |
| `target` | [323](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L323) | `core.ScriptTargetLatestStandard` | Set the JavaScript language version for emitted JavaScript and include compatible library declarations. | `es2022` 103, `esnext` 87, `es2020` 32 | — |

Notes on the table:

- `allowUnreachableCode` and `allowUnusedLabels` default to unset. The help text of each describes three values; `false` turns the report into an error. In the survey 23 and 19 repositories set them to `false`.
- `module` and `target` declare no literal default (`core.TSUnknown` and `core.ScriptTargetLatestStandard`), and `types` declares none. The 7.0 defaults the announcement gives for them are in the next section.
- `types`: the survey column counts repositories that set it to `[]`, to `["*"]`, or to a list of packages.
- `module`, `moduleResolution`, `target`: the survey column gives the three most common values.
- The full survey counts, including values not shown here, are in [repos.md](repos.md#tsconfig-flags).

## Default changes in 7.0

The [TypeScript 7.0 announcement](https://devblogs.microsoft.com/typescript/announcing-typescript-7-0/#updates-since-5.x,-and-new-behaviors-from-6.0) (2026-07-08) says 7.0 "adopts 6.0's new defaults" and lists, verbatim:

| Announcement | Declaration at v7.0.2 |
| --- | --- |
| `strict` is `true` by default. | [`strict` line 532](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L532): `DefaultValueDescription: true` |
| `module` defaults to `esnext`. | — |
| `target` defaults to the current stable ECMAScript version immediately preceding `esnext`. | — |
| `noUncheckedSideEffectImports` is `true` by default. | [`noUncheckedSideEffectImports` line 875](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L875): `DefaultValueDescription: true` |
| `libReplacement` is `false` by default. | [`libReplacement` line 522](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L522): `DefaultValueDescription: false` |
| `stableTypeOrdering` is `true` by default, and cannot be turned off. | [`stableTypeOrdering` line 635](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/declscompiler.go#L635): `DefaultValueDescription: true` |
| `rootDir` now defaults to `./`, and inner source directories must be explicitly set. | — |
| `types` now defaults to `[]`, and the old behavior can be restored by setting it to `["*"]`. | — |

The announcement also says: "Practically any TypeScript code that compiles cleanly with TypeScript 6.0 (with the `stableTypeOrdering` flag on, and without any `ignoreDeprecations` flag set) should compile identically in TypeScript 7.0."

## Options and values removed in 7.0

7.0 reports each of these as an error: "Option '{0}' has been removed. Please remove it from your configuration." (code 5102) or "Option '{0}={1}' has been removed. Please remove it from your configuration." (code 5108). The checks are in [`tsc/internal/compiler/program.go:820-877`](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/compiler/program.go#L820-L877), under the comment `// Removed in TS7`.

| Removed | `program.go` line | Note | Survey |
| --- | ---: | --- | ---: |
| `baseUrl` | [833](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/compiler/program.go#L833) | The diagnostic suggests `"paths": {"*": ["./<baseUrl>/*"]}` instead (lines 823-832). | 26 |
| `outFile` | [837](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/compiler/program.go#L837) | — | 0 |
| `target: ES5` | [841](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/compiler/program.go#L841) | — | 2 |
| `module: AMD` | [845](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/compiler/program.go#L845) | — | 0 |
| `module: System` | [848](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/compiler/program.go#L848) | — | 0 |
| `module: UMD` | [851](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/compiler/program.go#L851) | — | 0 |
| `moduleResolution: Classic` | [855](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/compiler/program.go#L855) | — | 0 |
| `alwaysStrict: false` | [859](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/compiler/program.go#L859) | — | 1 |
| `esModuleInterop: false` | [863](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/compiler/program.go#L863) | — | 4 |
| `allowSyntheticDefaultImports: false` | [867](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/compiler/program.go#L867) | — | 0 |
| `moduleResolution: node10` (and its alias `node`) | [871](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/compiler/program.go#L871) | `node` maps to `ModuleResolutionKindNode10` in [`tsoptions/enummaps.go:150`](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/enummaps.go#L150). | 34 |
| `downlevelIteration` (any value) | [875](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/compiler/program.go#L875) | — | 7 |

**Survey** counts repositories whose effective root configuration sets the removed option or value. `target: es3` and `module: none` are not accepted values at all: they are missing from `targetOptionMap` ([`enummaps.go:154-169`](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/enummaps.go#L154-L169)) and `moduleOptionMap` ([`enummaps.go:171-186`](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/tsoptions/enummaps.go#L171-L186)). In the survey, `target: es3` is set in 1 repository and `module: none` in 0.

The announcement lists further removals that are not compiler options: "The `module` keyword cannot be used in namespace declarations.", "The `asserts` keyword cannot be used on imports, and must use the `with` keyword instead", "`/// <reference no-default-lib />` directives are no longer respected under `skipDefaultLibCheck`." and "Command line builds cannot take file paths when the current directory contains a `tsconfig.json` file unless passed an explicit `--ignoreConfig` flag."

## Cross-option checks in 7.0

From the same function in [`program.go`](https://github.com/microsoft/TypeScript/blob/v7.0.2/tsc/internal/compiler/program.go#L878-L892):

- `strictPropertyInitialization` without `strictNullChecks` is an error: "Option '{0}' cannot be specified without specifying option '{1}'." (code 5052).
- `exactOptionalPropertyTypes` without `strictNullChecks` is the same error.
- `isolatedDeclarations` with `allowJs` is an error, and `isolatedDeclarations` needs `declaration` or `composite`.

## Node.js 26 settings for type stripping

Node.js 26 marks its TypeScript support "Stability: 2 - Stable" and removed `--experimental-transform-types` in v26.0.0 ([`doc/api/typescript.md:5-7,30` at v26.15.0](https://github.com/nodejs/node/blob/v26.15.0/doc/api/typescript.md#L5-L30)). The same page says ([lines 100-114](https://github.com/nodejs/node/blob/v26.15.0/doc/api/typescript.md#L100-L114)):

> Type stripping is compatible with most versions of TypeScript
> but we recommend version 5.8 or newer with the following `tsconfig.json` settings:

```json
{
  "compilerOptions": {
     "noEmit": true, // Optional - see note below
     "target": "esnext",
     "module": "nodenext",
     "rewriteRelativeImportExtensions": true,
     "erasableSyntaxOnly": true,
     "verbatimModuleSyntax": true
  }
}
```

The page also says: "Use the `noEmit` option if you intend to only execute `*.ts` files, for example a build script. You won't need this flag if you intend to distribute `*.js` files." It describes `allowImportingTsExtensions` as the option that "will allow the TypeScript compiler `tsc` to type-check files with `import` specifiers that include the `.ts` extension", and says Node.js "does not read `tsconfig.json` files and does not support features that depend on settings within `tsconfig.json`, such as paths or converting newer JavaScript syntax into older standards."

| Setting | Survey repositories with it |
| --- | ---: |
| `target: esnext` | 87 |
| `module: nodenext` | 73 |
| `rewriteRelativeImportExtensions: true` | 22 |
| `erasableSyntaxOnly: true` | 29 |
| `verbatimModuleSyntax: true` | 81 |
| `noEmit: true` | 153 |
| All four of `module: nodenext`, `rewriteRelativeImportExtensions`, `erasableSyntaxOnly` and `verbatimModuleSyntax` | 5 |
