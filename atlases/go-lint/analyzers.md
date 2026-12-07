# Custom analyzers

Checks that projects wrote themselves with `go/analysis`: 205 unique analyzers, found in 36 repositories. Snapshot basis and method: [README.md](README.md).

- The survey counted 226. 21 of them are the analyzers of `mattermost/mattermost-govet`, which `mattermost/mattermost` also carries as a copy; they are listed once, under `mattermost/mattermost`.
- 31 of the 205 come from repositories that are lint tools (kubernetes-sigs/kube-api-linter 27, cilium/linters 2, fatih/faillint 1, gostaticanalysis/sqlrows 1). The other 174 sit in application and library repositories.
- Not every entry was written for its repository. At least 18 of the 174 wrap or load an existing linter: pingcap/tidb (`all_revive`, `forbidigo`, `gci`, `gofmt`, `gosec`, `lll`, `misspell`, `prealloc`, `revive`, `unconvert`); sourcegraph/sourcegraph-public-snapshot (`gocritic`, `unparam`, `unused`); kubernetes/kubernetes (`kubeapilinter`, `logcheck`); algorand/go-algorand (`docnametypo`, `errortype`); pulumi/pulumi (`requiredfield`).
- Groups are the survey's own classification, by the kind of bug an analyzer targets.
- **What it checks** is the analyzer's own description where it has one.
- **Tests**: whether a `_test.go` file or a `testdata/` directory sits next to the analyzer. Tests kept elsewhere are not seen.

| Group | Analyzers |
| --- | ---: |
| [Nil](#nil) | 6 |
| [Concurrency and locks](#concurrency-and-locks) | 13 |
| [Errors](#errors) | 18 |
| [Logging and personal data](#logging-and-personal-data) | 16 |
| [Databases and transactions](#databases-and-transactions) | 9 |
| [Integers and precision](#integers-and-precision) | 6 |
| [APIs and protobuf](#apis-and-protobuf) | 42 |
| [Imports and boundaries](#imports-and-boundaries) | 7 |
| [Testing](#testing) | 15 |
| [Time, context and determinism](#time-context-and-determinism) | 3 |
| [Security and cryptography](#security-and-cryptography) | 3 |
| [Style and maintainability](#style-and-maintainability) | 67 |

## Nil

| Analyzer | Repository | What it checks | Tests |
| --- | --- | --- | --- |
| [`nilvaluecheck`](https://github.com/authzed/spicedb/blob/main/tools/analyzers/nilvaluecheck/nilvaluecheck.go) | authzed/spicedb | reports nil values used for specific types | test file and testdata |
| [`nilness`](https://github.com/cockroachdb/cockroach/blob/master/pkg/testutils/lint/passes/nilness/nilness.go) | cockroachdb/cockroach | check for redundant or impossible nil comparisons | test file and testdata |
| [`gonilnilfunctions`](https://github.com/hashicorp/vault/blob/main/tools/codechecker/pkg/gonilnilfunctions/analyzer.go) | hashicorp/vault | Verifies that every go function with error as one of its two return types cannot return nil, nil | test file and testdata |
| [`pointercheck`](https://github.com/OffchainLabs/nitro/blob/master/linters/pointercheck/pointercheck.go) | OffchainLabs/nitro | check for pointer comparison | test file and testdata |
| [`interfacechecker`](https://github.com/OffchainLabs/prysm/blob/develop/tools/analyzers/interfacechecker/analyzer.go) | OffchainLabs/prysm | Enforce usage of proper conditional check for interfaces | none found |
| [`requiredfield`](https://github.com/pulumi/pulumi/blob/master/.golangci/plugins/requiredfield/plugin.go) | pulumi/pulumi | Checks that required fields are set in struct literals (go.abhg.dev/requiredfield) | none found |

## Concurrency and locks

| Analyzer | Repository | What it checks | Tests |
| --- | --- | --- | --- |
| [`mutexcheck`](https://github.com/authzed/spicedb/blob/main/tools/analyzers/mutexcheck/mutexcheck.go) | authzed/spicedb | reports mutexes that aren't marked as used by a comment GUARDED_BY | test file and testdata |
| [`singleflightcheck`](https://github.com/authzed/spicedb/blob/main/tools/analyzers/singleflightcheck/singleflightcheck.go) | authzed/spicedb | reports uses of golang.org/x/sync/singleflight.Group.Do in functions that have a context.Context parameter; use resenje.org/singleflight instead | test file and testdata |
| [`statedblint`](https://github.com/cilium/cilium/blob/main/tools/statedblint/lint.go) | cilium/cilium | reports potential StateDB misuse | test file |
| [`deferloop`](https://github.com/cockroachdb/cockroach/blob/master/pkg/testutils/lint/passes/deferloop/deferloop.go) | cockroachdb/cockroach | check for defer inside loops | test file and testdata |
| [`deferunlockcheck`](https://github.com/cockroachdb/cockroach/blob/master/pkg/testutils/lint/passes/deferunlockcheck/deferunlockcheck.go) | cockroachdb/cockroach | checks that usages of mutex Unlock() are deferred. | test file and testdata |
| [`errgroupgo`](https://github.com/cockroachdb/cockroach/blob/master/pkg/testutils/lint/passes/forbiddenmethod/analyzers.go) | cockroachdb/cockroach | prevent calls to (*errgroup.Group).Go (use ctxgroup) | test file and testdata |
| [`nakedgo`](https://github.com/cockroachdb/cockroach/blob/master/pkg/testutils/lint/passes/forbiddenmethod/naked_go.go) | cockroachdb/cockroach | forbid naked go statements (use stopper tasks) | test file and testdata |
| [`nocopy`](https://github.com/cockroachdb/cockroach/blob/master/pkg/testutils/lint/passes/nocopy/nocopy.go) | cockroachdb/cockroach | check for invalid uses of util.NoCopy | test file and testdata |
| [`checkaligned`](https://github.com/google/gvisor/blob/master/tools/checkaligned/checkaligned.go) | google/gvisor | prohibits direct use of atomic int operations | none found |
| [`checklocks`](https://github.com/google/gvisor/blob/master/tools/checklocks/checklocks.go) | google/gvisor | checks lock preconditions on functions and fields | none found |
| [`mutexLock`](https://github.com/mattermost/mattermost/blob/master/tools/mattermost-govet/mutexLock/mutexUnlock.go) | mattermost/mattermost | check for cases where a mutex is left locked before returning | test file and testdata |
| [`deferinloop`](https://github.com/OffchainLabs/nitro/blob/master/linters/deferinloop/deferinloop.go) | OffchainLabs/nitro | check for defer statements directly inside loop bodies | test file and testdata |
| [`recursivelock`](https://github.com/OffchainLabs/prysm/blob/develop/tools/analyzers/recursivelock/analyzer.go) | OffchainLabs/prysm | Checks for recursive or nested RLock calls | test file and testdata |

## Errors

| Analyzer | Repository | What it checks | Tests |
| --- | --- | --- | --- |
| [`errortype`](https://github.com/algorand/go-algorand/blob/master/.custom-gcl.yml) | algorand/go-algorand | fillmore-labs errortype: prevents subtle bugs in error handling (external module plugin) | not checked |
| [`mustcallcheck`](https://github.com/authzed/spicedb/blob/main/tools/analyzers/mustcallcheck/mustcallcheck.go) | authzed/spicedb | reports Must* method calls in error-returning functions | test file and testdata |
| [`paniccheck`](https://github.com/authzed/spicedb/blob/main/tools/analyzers/paniccheck/paniccheck.go) | authzed/spicedb | reports panics used incorrectly | test file and testdata |
| [`errcmp`](https://github.com/cockroachdb/cockroach/blob/master/pkg/testutils/lint/passes/errcmp/errcmp.go) | cockroachdb/cockroach | check for comparison of error objects | test file and testdata |
| [`errwrap`](https://github.com/cockroachdb/cockroach/blob/master/pkg/testutils/lint/passes/errwrap/errwrap.go) | cockroachdb/cockroach | checks for unwrapped errors. | test file and testdata |
| [`returncheck`](https://github.com/cockroachdb/cockroach/blob/master/pkg/testutils/lint/passes/returncheck/returncheck.go) | cockroachdb/cockroach | `returncheck` : `kvpb.Error` :: `errcheck` : (stdlib)`error` | none found |
| [`returnerrcheck`](https://github.com/cockroachdb/cockroach/blob/master/pkg/testutils/lint/passes/returnerrcheck/returnerrcheck.go) | cockroachdb/cockroach | check for return of nil in a conditional which check for non-nil errors | test file and testdata |
| [`errorwrap`](https://gitlab.com/gitlab-org/gitaly/-/blob/master/tools/golangci-lint/gitaly/errorwrap.go) | gitlab-org/gitaly | Always wrap an error with %w | test file and testdata |
| [`unavailablecode`](https://gitlab.com/gitlab-org/gitaly/-/blob/master/tools/golangci-lint/gitaly/unavailable_code.go) | gitlab-org/gitaly | discourage the usage of Unavailable gRPC status code | test file and testdata |
| [`tfdiagsappendcheck`](https://github.com/hashicorp/terraform/blob/main/tools/defect-detector/analyzer.go) | hashicorp/terraform | reports ignored return values from tfdiags.Diagnostics.Append | test file and testdata |
| [`appErrorWhere`](https://github.com/mattermost/mattermost/blob/master/tools/mattermost-govet/appErrorWhere/appErrorWhere.go) | mattermost/mattermost | check for invalid where value in the appError | test file and testdata |
| [`errorVars`](https://github.com/mattermost/mattermost/blob/master/tools/mattermost-govet/errorVars/errorVars.go) | mattermost/mattermost | check for non valid type assignments to err and appErr prefixed variables | test file and testdata |
| [`errorVarsName`](https://github.com/mattermost/mattermost/blob/master/tools/mattermost-govet/errorVarsName/errorVarsName.go) | mattermost/mattermost | check for err and appErr var names corresponding to the expected types | test file and testdata |
| [`wrapError`](https://github.com/mattermost/mattermost/blob/master/tools/mattermost-govet/wraperrors/wraperr.go) | mattermost/mattermost | check for errors that are being passed in the details field of model.AppError | test file and testdata |
| [`nopanic`](https://github.com/OffchainLabs/prysm/blob/develop/tools/analyzers/nopanic/analyzer.go) | OffchainLabs/prysm | Tool to discourage the use of panic(), except in init functions | test file and testdata |
| [`recover`](https://github.com/pingcap/tidb/blob/master/build/linter/deferrecover/analyzer.go) | pingcap/tidb | Check Recover() is directly called by defer | none found |
| [`noosexit`](https://github.com/pulumi/pulumi/blob/master/.golangci/plugins/noosexit/plugin.go) | pulumi/pulumi | reports process-terminating calls outside of the main and TestMain functions | test file and testdata |
| [`errorcategory`](https://github.com/stripe/stripe-cli/blob/master/internal/lint/errorcategory/analyzer.go) | stripe/stripe-cli | require semantic categories when creating errors | test file and testdata |

## Logging and personal data

| Analyzer | Repository | What it checks | Tests |
| --- | --- | --- | --- |
| [`zerologmarshalcheck`](https://github.com/authzed/spicedb/blob/main/tools/analyzers/zerologmarshalcheck/zerologmarshalcheck.go) | authzed/spicedb | reports calls to `Err` that will cause infinite recursion in `MarshalZerologObject` methods | test file and testdata |
| [`slowg`](https://github.com/cilium/linters/blob/main/slowg/slowg.go) | cilium/linters | check for inappropriate use of Logger.With() | test file and testdata |
| [`fmtsafe`](https://github.com/cockroachdb/cockroach/blob/master/pkg/testutils/lint/passes/fmtsafe/fmtsafe.go) | cockroachdb/cockroach | checks that log and error functions don't leak PII. | test file and testdata |
| [`redactcheck`](https://github.com/cockroachdb/cockroach/blob/master/pkg/testutils/lint/passes/redactcheck/redactcheck.go) | cockroachdb/cockroach | checks registered redact-safe types against an allow-list | none found |
| [`constantlogmsg`](https://github.com/DataDog/dd-trace-go/blob/main/internal/telemetry/log/analyzer/analyzer.go) | DataDog/dd-trace-go | constantlogmsg enforces that the message argument of SDK logging functions is a constant string. | test file and testdata |
| [`logformatverbs`](https://github.com/DataDog/dd-trace-go/blob/main/internal/telemetry/log/analyzer/formatverbs.go) | DataDog/dd-trace-go | logformatverbs flags %v, %+v, and %#v usage in internal/log calls (and, | test file and testdata |
| [`telemetrysafety`](https://github.com/DataDog/dd-trace-go/blob/main/internal/telemetry/log/analyzer/telemetrysafety.go) | DataDog/dd-trace-go | telemetrysafety enforces PII-safety rules on internal/telemetry/log calls: | test file and testdata |
| [`logcheck`](https://github.com/gardener/gardener/blob/master/hack/tools/logcheck/pkg/logcheck/logcheck.go) | gardener/gardener | check structured logging calls to logr.Logger instances | test file and testdata |
| [`quote`](https://gitlab.com/gitlab-org/gitaly/-/blob/master/tools/golangci-lint/gitaly/quote.go) | gitlab-org/gitaly | Always use %q when quoting interpolated values | test file and testdata |
| [`logcheck`](https://github.com/kubernetes/kubernetes/blob/master/hack/tools/golangci-lint) | kubernetes/kubernetes | structured logging checker (sigs.k8s.io/logtools/logcheck, module plugin) | none found |
| [`mlogFieldNaming`](https://github.com/mattermost/mattermost/blob/master/tools/mattermost-govet/mlogFieldNaming/mlogFieldNaming.go) | mattermost/mattermost | check that mlog field keys are snake_case | test file and testdata |
| [`structuredLogging`](https://github.com/mattermost/mattermost/blob/master/tools/mattermost-govet/structuredLogging/structuredLogging.go) | mattermost/mattermost | check invalid usage of logging | test file and testdata |
| [`logfmt`](https://github.com/OffchainLabs/nitro/blob/master/linters/logfmt/logfmt.go) | OffchainLabs/nitro | check for printf-style format verbs in structured log message strings | test file and testdata |
| [`logcapitalization`](https://github.com/OffchainLabs/prysm/blob/develop/tools/analyzers/logcapitalization/analyzer.go) | OffchainLabs/prysm | Tool to enforce that all log messages start with a capitalized letter | test file and testdata |
| [`logruswitherror`](https://github.com/OffchainLabs/prysm/blob/develop/tools/analyzers/logruswitherror/analyzer.go) | OffchainLabs/prysm | This analyzer requires that log statements do not use errors in templated log statements. | test file and testdata |
| [`printexpression`](https://github.com/pingcap/tidb/blob/master/build/linter/printexpression/analyzer.go) | pingcap/tidb | Avoid printing expression directly. | test file and testdata |

## Databases and transactions

| Analyzer | Repository | What it checks | Tests |
| --- | --- | --- | --- |
| [`closeafterusagecheck`](https://github.com/authzed/spicedb/blob/main/tools/analyzers/closeafterusagecheck/closeafterusagecheck.go) | authzed/spicedb | reports any variables of the specified types that are not Close()-ed immediately after usage | test file and testdata |
| [`iferrafterrowclosecheck`](https://github.com/authzed/spicedb/blob/main/tools/analyzers/iferrafterrowclosecheck/iferrafterrowclosecheck.go) | authzed/spicedb | reports any rows.Close() calls not immediately followed by error checks | test file and testdata |
| [`intxcheck`](https://github.com/coder/coder/blob/main/scripts/intxcheck/analyzer.go) | coder/coder | report unsafe outer-store usage inside database.Store.InTx closures | test file and testdata |
| [`sqlrows`](https://github.com/gostaticanalysis/sqlrows/blob/master/passes/sqlrows/sqlrows.go) | gostaticanalysis/sqlrows | check for mistakes using Rows iterator of database/sql | test file and testdata |
| [`txscope`](https://github.com/lightningnetwork/lnd/blob/master/tools/linters/txscope.go) | lightningnetwork/lnd | Reports access to an ExecTx transaction origin from within its callback | test file and testdata |
| [`concurrentIndex`](https://github.com/mattermost/mattermost/blob/master/tools/mattermost-govet/concurrentIndex/concurrentIndex.go) | mattermost/mattermost | checks that CREATE INDEX and DROP INDEX use CONCURRENTLY to avoid blocking DML | test file and testdata |
| [`noSelectStar`](https://github.com/mattermost/mattermost/blob/master/tools/mattermost-govet/noSelectStar/noSelectStar.go) | mattermost/mattermost | checks for SQL queries containing SELECT * which breaks forwards compatibility | test file and testdata |
| [`rawSql`](https://github.com/mattermost/mattermost/blob/master/tools/mattermost-govet/rawSql/rawSql.go) | mattermost/mattermost | check invalid usage of raw SQL queries instead of using the squirrel lib | test file and testdata |
| [`assertionapi`](https://github.com/pingcap/tidb/blob/master/build/linter/assertionapi/analyzer.go) | pingcap/tidb | Restrict txn assertion API usage (UpdateAssertionFlags) to pkg/table/tables | none found |

## Integers and precision

| Analyzer | Repository | What it checks | Tests |
| --- | --- | --- | --- |
| [`lendowncastcheck`](https://github.com/authzed/spicedb/blob/main/tools/analyzers/lendowncastcheck/lendowncastcheck.go) | authzed/spicedb | reports downcasting of len() calls | test file and testdata |
| [`bigint`](https://github.com/ethereum-optimism/optimism/blob/develop/linter/analyzers/bigint/bigint.go) | ethereum-optimism/optimism | Validate safe use of big.Ints | test file and testdata |
| [`integers`](https://github.com/kubernetes-sigs/kube-api-linter/blob/main/pkg/analysis/integers/analyzer.go) | kubernetes-sigs/kube-api-linter | All integers should be explicit about their size, int32 and int64 should be used over plain int. Unsigned ints are not allowed. | test file and testdata |
| [`nofloats`](https://github.com/kubernetes-sigs/kube-api-linter/blob/main/pkg/analysis/nofloats/analyzer.go) | kubernetes-sigs/kube-api-linter | Float values cannot be reliably round-tripped without changing and have varying precisions and representations across languages and architectures. | test file and testdata |
| [`rightshift`](https://github.com/OffchainLabs/nitro/blob/master/linters/rightshift/rightshift.go) | OffchainLabs/nitro | check for 1 \>\> x operation | test file and testdata |
| [`uintcast`](https://github.com/OffchainLabs/prysm/blob/develop/tools/analyzers/uintcast/analyzer.go) | OffchainLabs/prysm | Ensure that uint variables are not cast improperly where the value could overflow. This check can be suppressed with the `lint:ignore uintcast` comment with proper justification. | test file and testdata |

## APIs and protobuf

| Analyzer | Repository | What it checks | Tests |
| --- | --- | --- | --- |
| [`protomarshalcheck`](https://github.com/authzed/spicedb/blob/main/tools/analyzers/protomarshalcheck/protomarshalcheck.go) | authzed/spicedb | reports calls to `proto.Marshal` and `proto.Unmarshal`, which should be replaced with their VT counterparts | test file and testdata |
| [`telemetryconvcheck`](https://github.com/authzed/spicedb/blob/main/tools/analyzers/telemetryconvcheck/telemetryconvcheck.go) | authzed/spicedb | disallow OpenTelemetry event and attribute names that use hardcoded strings instead of the constants from otelconv | test file and testdata |
| [`metricslint`](https://github.com/cilium/cilium/blob/main/tools/metricslint/pkg/analyzer/analyzer.go) | cilium/cilium | Checks that metrics calls use the appropriate number of parameters | test file and testdata |
| [`descriptormarshal`](https://github.com/cockroachdb/cockroach/blob/master/pkg/testutils/lint/passes/forbiddenmethod/analyzers.go) | cockroachdb/cockroach | check for correct unmarshaling of descpb descriptors | test file and testdata |
| [`grpcconnclose`](https://github.com/cockroachdb/cockroach/blob/master/pkg/testutils/lint/passes/forbiddenmethod/analyzers.go) | cockroachdb/cockroach | prevent calls to (grpc.ClientConn).Close | test file and testdata |
| [`grpcstatuswithdetails`](https://github.com/cockroachdb/cockroach/blob/master/pkg/testutils/lint/passes/forbiddenmethod/analyzers.go) | cockroachdb/cockroach | prevent calls to (status.Status).WithDetails | test file and testdata |
| [`paramcheck`](https://github.com/google/go-github/blob/master/tools/paramcheck/paramcheck.go) | google/go-github | Reports parameter naming and type convention issues in endpoint method calls. | test file and testdata |
| [`structfield`](https://github.com/google/go-github/blob/master/tools/structfield/structfield.go) | google/go-github | Reports mismatches between Go field and JSON or URL tag names and types. | test file and testdata |
| [`arrayofstruct`](https://github.com/kubernetes-sigs/kube-api-linter/blob/main/pkg/analysis/arrayofstruct/analyzer.go) | kubernetes-sigs/kube-api-linter | Arrays containing structs must have at least one required field to prevent ambiguous YAML representations | test file and testdata |
| [`commentstart`](https://github.com/kubernetes-sigs/kube-api-linter/blob/main/pkg/analysis/commentstart/analyzer.go) | kubernetes-sigs/kube-api-linter | Check that all struct fields in an API have a godoc, and that the godoc starts with the serialised field name | test file and testdata |
| [`conditions`](https://github.com/kubernetes-sigs/kube-api-linter/blob/main/pkg/analysis/conditions/analyzer.go) | kubernetes-sigs/kube-api-linter | Checks that all conditions type fields conform to the required conventions. | test file and testdata |
| [`conflictingmarkers`](https://github.com/kubernetes-sigs/kube-api-linter/blob/main/pkg/analysis/conflictingmarkers/analyzer.go) | kubernetes-sigs/kube-api-linter | Check that fields do not have conflicting markers from mutually exclusive sets | test file and testdata |
| [`defaults`](https://github.com/kubernetes-sigs/kube-api-linter/blob/main/pkg/analysis/defaults/analyzer.go) | kubernetes-sigs/kube-api-linter | Checks that fields with default markers are configured correctly. | test file and testdata |
| [`dependenttags`](https://github.com/kubernetes-sigs/kube-api-linter/blob/main/pkg/analysis/dependenttags/analyzer.go) | kubernetes-sigs/kube-api-linter | Enforces dependencies between markers. | test file and testdata |
| [`duplicatemarkers`](https://github.com/kubernetes-sigs/kube-api-linter/blob/main/pkg/analysis/duplicatemarkers/analyzer.go) | kubernetes-sigs/kube-api-linter | Check for duplicate markers on defined types and struct fields. | test file and testdata |
| [`forbiddenmarkers`](https://github.com/kubernetes-sigs/kube-api-linter/blob/main/pkg/analysis/forbiddenmarkers/analyzer.go) | kubernetes-sigs/kube-api-linter | Check that no forbidden markers are present on types and fields. | test file and testdata |
| [`jsontags`](https://github.com/kubernetes-sigs/kube-api-linter/blob/main/pkg/analysis/jsontags/analyzer.go) | kubernetes-sigs/kube-api-linter | Check that all struct fields in an API are tagged with json tags | test file and testdata |
| [`maxlength`](https://github.com/kubernetes-sigs/kube-api-linter/blob/main/pkg/analysis/maxlength/analyzer.go) | kubernetes-sigs/kube-api-linter | Checks that all strings formatted fields are marked with a maximum length, and that arrays are marked with max items. | test file and testdata |
| [`minlength`](https://github.com/kubernetes-sigs/kube-api-linter/blob/main/pkg/analysis/minlength/analyzer.go) | kubernetes-sigs/kube-api-linter | Checks that all strings formatted fields are marked with a minimum length, and that arrays are marked with min items, maps are marked with min properties, and structs that do not have required fields are marked with min properties | test file and testdata |
| [`namingconventions`](https://github.com/kubernetes-sigs/kube-api-linter/blob/main/pkg/analysis/namingconventions/analyzer.go) | kubernetes-sigs/kube-api-linter | Enforces naming conventions on fields | test file and testdata |
| [`nobools`](https://github.com/kubernetes-sigs/kube-api-linter/blob/main/pkg/analysis/nobools/analyzer.go) | kubernetes-sigs/kube-api-linter | Boolean values cannot evolve over time, use an enum with meaningful values instead | test file and testdata |
| [`nodurations`](https://github.com/kubernetes-sigs/kube-api-linter/blob/main/pkg/analysis/nodurations/analyzer.go) | kubernetes-sigs/kube-api-linter | Duration types should not be used, to avoid the need for clients to implement go duration parsing. Instead, use integer based fields with the unit in the field name. | test file and testdata |
| [`nomaps`](https://github.com/kubernetes-sigs/kube-api-linter/blob/main/pkg/analysis/nomaps/analyzer.go) | kubernetes-sigs/kube-api-linter | Checks for usage of map types. Maps are discouraged apart from `map[string]string` which is used for labels and annotations. Use a list of named objects instead. | test file and testdata |
| [`nonpointerstructs`](https://github.com/kubernetes-sigs/kube-api-linter/blob/main/pkg/analysis/nonpointerstructs/analyzer.go) | kubernetes-sigs/kube-api-linter | Checks that non-pointer structs that contain required fields are marked as required. Non-pointer structs that contain no required fields are marked as optional. | test file and testdata |
| [`optionalfields`](https://github.com/kubernetes-sigs/kube-api-linter/blob/main/pkg/analysis/optionalfields/analyzer.go) | kubernetes-sigs/kube-api-linter | Checks all optional fields comply with the configured policy. | test file and testdata |
| [`optionalorrequired`](https://github.com/kubernetes-sigs/kube-api-linter/blob/main/pkg/analysis/optionalorrequired/analyzer.go) | kubernetes-sigs/kube-api-linter | Checks that all struct fields are marked either with the optional or required markers. | test file and testdata |
| [`preferredmarkers`](https://github.com/kubernetes-sigs/kube-api-linter/blob/main/pkg/analysis/preferredmarkers/analyzer.go) | kubernetes-sigs/kube-api-linter | Check that preferred markers are used instead of equivalent markers. | test file and testdata |
| [`requiredfields`](https://github.com/kubernetes-sigs/kube-api-linter/blob/main/pkg/analysis/requiredfields/analyzer.go) | kubernetes-sigs/kube-api-linter | Checks that all required fields are serialized correctly. | test file and testdata |
| [`ssatags`](https://github.com/kubernetes-sigs/kube-api-linter/blob/main/pkg/analysis/ssatags/analyzer.go) | kubernetes-sigs/kube-api-linter | Check that all array types in the API have a listType tag and the usage of the tags is correct | test file and testdata |
| [`statusoptional`](https://github.com/kubernetes-sigs/kube-api-linter/blob/main/pkg/analysis/statusoptional/analyzer.go) | kubernetes-sigs/kube-api-linter | Checks that all first-level children fields within status struct are marked as optional | test file and testdata |
| [`statussubresource`](https://github.com/kubernetes-sigs/kube-api-linter/blob/main/pkg/analysis/statussubresource/analyzer.go) | kubernetes-sigs/kube-api-linter | Checks that a type marked with kubebuilder:object:root:=true and containing a status field is marked with kubebuilder:subresource:status | test file and testdata |
| [`uniquemarkers`](https://github.com/kubernetes-sigs/kube-api-linter/blob/main/pkg/analysis/uniquemarkers/analyzer.go) | kubernetes-sigs/kube-api-linter | Check that all markers that should be unique on a field/type are only present once | test file and testdata |
| [`kubeapilinter`](https://github.com/kubernetes/kubernetes/blob/master/hack/tools/golangci-lint) | kubernetes/kubernetes | kube-api-linter (module plugin) | none found |
| [`apiAuditLogs`](https://github.com/mattermost/mattermost/blob/master/tools/mattermost-govet/apiAuditLogs/apiAuditLogs.go) | mattermost/mattermost | check that audit records are properly created in the API layer. | none found |
| [`apiHandlers`](https://github.com/mattermost/mattermost/blob/master/tools/mattermost-govet/facts/apiHandlers.go) | mattermost/mattermost | check for API handlers and label them with facts | none found |
| [`configtelemetry`](https://github.com/mattermost/mattermost/blob/master/tools/mattermost-govet/configtelemetry/telemetry.go) | mattermost/mattermost | reports config fields where telemetry is not sent (unless it is specifically indicated that no telemetry will be sent for that field) | test file and testdata |
| [`openApiSync`](https://github.com/mattermost/mattermost/blob/master/tools/mattermost-govet/openApiSync/openApiSync.go) | mattermost/mattermost | check for inconsistencies between OpenAPI spec and the source code | test file and testdata |
| [`unexportedapi`](https://github.com/microsoft/typescript-go/blob/main/_tools/customlint/unexportedapi.go) | microsoft/typescript-go | finds exported APIs referencing unexported identifiers | test file and testdata |
| [`jsonneverempty`](https://github.com/OffchainLabs/nitro/blob/master/linters/jsonneverempty/json_never_empty.go) | OffchainLabs/nitro | check if the `omitempty` tag is used for fields that cannot be empty | test file and testdata |
| [`prometheusmetrics`](https://github.com/OffchainLabs/nitro/blob/master/linters/prometheusmetrics/prometheusmetrics.go) | OffchainLabs/nitro | check that geth metric names produce valid Prometheus names after path separator translation | test file and testdata |
| [`httpwriter`](https://github.com/OffchainLabs/prysm/blob/develop/tools/analyzers/httpwriter/analyzer.go) | OffchainLabs/prysm | Ensures that httputil functions which make use of the writer are immediately followed by a return statement. | none found |
| [`jsonvet`](https://github.com/tailscale/tailscale/blob/main/cmd/vet/jsontags/analyzer.go) | tailscale/tailscale | check for incompatible usages of JSON struct tags | none found |

## Imports and boundaries

| Analyzer | Repository | What it checks | Tests |
| --- | --- | --- | --- |
| [`faillint`](https://github.com/fatih/faillint/blob/main/faillint/faillint.go) | fatih/faillint | Report unwanted import path or exported declaration usages | test file and testdata |
| [`checkimports`](https://github.com/google/gvisor/blob/master/tools/checkimports/check_imports.go) | google/gvisor | enforces restrictions on package imports | test file |
| [`bannedAPI`](https://github.com/kubevirt/kubevirt/blob/main/tools/analyzers/banncheck/banncheck/banned_api.go) | kubevirt/kubevirt | Checks for usage of banned APIs | none found |
| [`forbidparentaccess`](https://github.com/microsoft/typescript-go/blob/main/_tools/customlint/forbidparentaccess.go) | microsoft/typescript-go | forbids .Parent access in internal/transformers except internal/transformers/declarations | test file and testdata |
| [`properpermissions`](https://github.com/OffchainLabs/prysm/blob/develop/tools/analyzers/properpermissions/analyzer.go) | OffchainLabs/prysm | Tool to enforce usage of Prysm's internal file-writing utils instead of os.MkdirAll or ioutil.WriteFile | test file and testdata |
| [`dbconn`](https://github.com/sourcegraph/sourcegraph-public-snapshot/blob/main/dev/linters/dbconn/dbconn.go) | sourcegraph/sourcegraph-public-snapshot | Disallow dbconn package from appearing in certain dependency trees. Adapted from ./dev/check/go-dbconn-import.sh | none found |
| [`nolocalhost`](https://github.com/sourcegraph/sourcegraph-public-snapshot/blob/main/dev/linters/nolocalhost/nolocalhost.go) | sourcegraph/sourcegraph-public-snapshot | Disallow using 'localhost', preferring '127.0.0.1'. Adapted from ./dev/check/no-localhost-guard.sh | none found |

## Testing

| Analyzer | Repository | What it checks | Tests |
| --- | --- | --- | --- |
| [`partitiontest`](https://github.com/algorand/go-algorand/blob/master/cmd/partitiontest_linter/linter.go) | algorand/go-algorand | This custom linter checks inside files that end in '_test.go', and inside functions that start with 'Test' and have testing argument, for a line 'partitiontest.PartitionTest(\<testing arg\>)' | test file and testdata |
| [`benchdoc`](https://github.com/cockroachdb/cockroach/blob/master/pkg/testutils/lint/passes/benchdoc/benchdoc.go) | cockroachdb/cockroach | validate args specified in benchmark doc | none found |
| [`leaktestcall`](https://github.com/cockroachdb/cockroach/blob/master/pkg/testutils/lint/passes/leaktestcall/leaktestcall.go) | cockroachdb/cockroach | Check that the closure returned by leaktest.AfterFunc(t) is called | test file and testdata |
| [`testhelperrun`](https://gitlab.com/gitlab-org/gitaly/-/blob/master/tools/golangci-lint/gitaly/testhelper_run.go) | gitlab-org/gitaly | TestMain must be present and call testhelper.Run() | test file and testdata |
| [`testparamsorder`](https://gitlab.com/gitlab-org/gitaly/-/blob/master/tools/golangci-lint/gitaly/test_params_order.go) | gitlab-org/gitaly | testing.TB first, then context.Context, in test helpers | test file and testdata |
| [`godoctests`](https://github.com/hashicorp/vault/blob/main/tools/codechecker/pkg/godoctests/analyzer.go) | hashicorp/vault | Verifies that every go test has a go doc | test file and testdata |
| [`gonotestcore`](https://github.com/hashicorp/vault/blob/main/tools/codechecker/pkg/gonotestcore/analyzer.go) | hashicorp/vault | Flags usage of the TestCore family of test helpers (and their in-package wrappers) in favor of TestCluster based tests outside the vault package | test file and testdata |
| [`equalLenAsserts`](https://github.com/mattermost/mattermost/blob/master/tools/mattermost-govet/equalLenAsserts/equalLenAsserts.go) | mattermost/mattermost | check for (require/assert).Equal(t, X, len(Y)) | test file and testdata |
| [`errorAssertions`](https://github.com/mattermost/mattermost/blob/master/tools/mattermost-govet/errorAssertions/errorAssertions.go) | mattermost/mattermost | check for (require/assert).Nil/NotNil(t, error) | test file and testdata |
| [`tFatal`](https://github.com/mattermost/mattermost/blob/master/tools/mattermost-govet/tFatal/tFatal.go) | mattermost/mattermost | check invalid usage of t.Fatal assertions | test file and testdata |
| [`cleanup`](https://github.com/microsoft/typescript-go/blob/main/_tools/customlint/cleanup.go) | microsoft/typescript-go | finds t.Cleanup calls where the closure captures a testing variable from the enclosing function | test file and testdata |
| [`featureconfig`](https://github.com/OffchainLabs/prysm/blob/develop/tools/analyzers/featureconfig/analyzer.go) | OffchainLabs/prysm | Enforce usage of featureconfig.InitWithReset to prevent leaking globals in tests. | none found |
| [`toomanytests`](https://github.com/pingcap/tidb/blob/master/build/linter/toomanytests/analyze.go) | pingcap/tidb | too many tests in the package | none found |
| [`subtestnames`](https://github.com/tailscale/tailscale/blob/main/cmd/vet/subtestnames/analyzer.go) | tailscale/tailscale | check that t.Run subtest names don't require quoting when re-running via go test -run | test file and testdata |
| [`testsuiteassertions`](https://github.com/temporalio/sdk-go/blob/main/internal/cmd/build/testsuiteassertions/analyzer.go) | temporalio/sdk-go | check that testify suites refresh embedded require assertions in SetupTest | test file and testdata |

## Time, context and determinism

| Analyzer | Repository | What it checks | Tests |
| --- | --- | --- | --- |
| [`requestCtxNaming`](https://github.com/mattermost/mattermost/blob/master/tools/mattermost-govet/requestCtxNaming/requestCtxNaming.go) | mattermost/mattermost | check that request.CTX parameters are consistently named 'rctx' | test file and testdata |
| [`determinism`](https://github.com/temporalio/sdk-go/blob/main/contrib/tools/workflowcheck/determinism/checker.go) | temporalio/sdk-go | Analyzes all functions and marks whether they are deterministic | test file and testdata |
| [`workflowcheck`](https://github.com/temporalio/sdk-go/blob/main/contrib/tools/workflowcheck/workflow/checker.go) | temporalio/sdk-go | Analyzes all Workflow functions for non-determinism | test file and testdata |

## Security and cryptography

| Analyzer | Repository | What it checks | Tests |
| --- | --- | --- | --- |
| [`hash`](https://github.com/cockroachdb/cockroach/blob/master/pkg/testutils/lint/passes/hash/hash.go) | cockroachdb/cockroach | check for correct use of hash.Hash | test file and testdata |
| [`checkescape`](https://github.com/google/gvisor/blob/master/tools/checkescape/checkescape.go) | google/gvisor | escape analysis checks based on +checkescape annotations | test file |
| [`cryptorand`](https://github.com/OffchainLabs/prysm/blob/develop/tools/analyzers/cryptorand/analyzer.go) | OffchainLabs/prysm | Tool to enforce the use of stronger crypto: crypto/rand instead of math/rand | test file and testdata |

## Style and maintainability

| Analyzer | Repository | What it checks | Tests |
| --- | --- | --- | --- |
| [`docnametypo`](https://github.com/algorand/go-algorand/blob/master/.custom-gcl.yml) | algorand/go-algorand | catches doc comments with mismatched function names (external module plugin) | not checked |
| [`exprstatementcheck`](https://github.com/authzed/spicedb/blob/main/tools/analyzers/exprstatementcheck/exprstatementcheck.go) | authzed/spicedb | reports expression statements that have the disallowed value types | test file and testdata |
| [`funcorder`](https://github.com/cadence-workflow/cadence/blob/master/tools/linter/funcorder/analyzer.go) | cadence-workflow/cadence | check declaration order and count of types, constants, variables and functions | none found |
| [`ioreadall`](https://github.com/cilium/linters/blob/main/ioreadall/io_readall.go) | cilium/linters | check for "io.ReadAll" instances | test file and testdata |
| [`unconvert`](https://github.com/cockroachdb/cockroach/blob/master/pkg/testutils/lint/passes/unconvert/unconvert.go) | cockroachdb/cockroach | check for unnecessary type conversions | test file and testdata |
| [`extraneousnew`](https://github.com/google/go-github/blob/master/tools/extraneousnew/extraneousnew.go) | google/go-github | Reports problematic usage of 'new' or '&SomeStruct{}' when a | test file and testdata |
| [`fmtpercentv`](https://github.com/google/go-github/blob/master/tools/fmtpercentv/fmtpercentv.go) | google/go-github | Reports usage of %d or %s in format strings. | test file and testdata |
| [`sliceofpointers`](https://github.com/google/go-github/blob/master/tools/sliceofpointers/sliceofpointers.go) | google/go-github | Reports usage of []*string and slices of structs without pointers. | test file and testdata |
| [`checkconst`](https://github.com/google/gvisor/blob/master/tools/checkconst/checkconst.go) | google/gvisor | validates basic constants | none found |
| [`checklinkname`](https://github.com/google/gvisor/blob/master/tools/checklinkname/check_linkname.go) | google/gvisor | verifies that linkname declarations match their source | none found |
| [`lint`](https://github.com/google/syzkaller/blob/master/tools/syz-linter/linter.go) | google/syzkaller | custom syzkaller project checks | test file and testdata |
| [`AWSAT001`](https://github.com/hashicorp/terraform-provider-aws/blob/main/.ci/providerlint/passes/AWSAT001/AWSAT001.go) | hashicorp/terraform-provider-aws | check for resource.TestMatchResourceAttr() calls against ARN attributes | test file and testdata |
| [`AWSAT002`](https://github.com/hashicorp/terraform-provider-aws/blob/main/.ci/providerlint/passes/AWSAT002/AWSAT002.go) | hashicorp/terraform-provider-aws | check for hardcoded AMI IDs | test file and testdata |
| [`AWSAT003`](https://github.com/hashicorp/terraform-provider-aws/blob/main/.ci/providerlint/passes/AWSAT003/AWSAT003.go) | hashicorp/terraform-provider-aws | check for hardcoded regions | test file and testdata |
| [`AWSAT004`](https://github.com/hashicorp/terraform-provider-aws/blob/main/.ci/providerlint/passes/AWSAT004/AWSAT004.go) | hashicorp/terraform-provider-aws | check for TestCheckResourceAttr() calls with hardcoded TypeSet state hashes | test file and testdata |
| [`AWSAT005`](https://github.com/hashicorp/terraform-provider-aws/blob/main/.ci/providerlint/passes/AWSAT005/AWSAT005.go) | hashicorp/terraform-provider-aws | check for hardcoded AWS partitions in ARNs | test file and testdata |
| [`AWSAT006`](https://github.com/hashicorp/terraform-provider-aws/blob/main/.ci/providerlint/passes/AWSAT006/AWSAT006.go) | hashicorp/terraform-provider-aws | check for hardcoded AWS partition DNS suffixes | test file and testdata |
| [`AWSR001`](https://github.com/hashicorp/terraform-provider-aws/blob/main/.ci/providerlint/passes/AWSR001/AWSR001.go) | hashicorp/terraform-provider-aws | check for fmt.Sprintf() using amazonaws.com domain suffix | test file and testdata |
| [`AWSR002`](https://github.com/hashicorp/terraform-provider-aws/blob/main/.ci/providerlint/passes/AWSR002/AWSR002.go) | hashicorp/terraform-provider-aws | check for d.Set() of tags attribute that should include IgnoreConfig() | test file |
| [`AWSV001`](https://github.com/hashicorp/terraform-provider-aws/blob/main/.ci/providerlint/passes/AWSV001/AWSV001.go) | hashicorp/terraform-provider-aws | check for validation.StringInSlice() using []string parameter | test file and testdata |
| [`inspector`](https://github.com/kubernetes-sigs/kube-api-linter/blob/main/pkg/analysis/helpers/inspector/analyzer.go) | kubernetes-sigs/kube-api-linter | Provides common functionality for analyzers that need to inspect fields and struct | test file and testdata |
| [`sorted`](https://github.com/kubernetes/kubernetes/blob/master/hack/tools/golangci-lint/sorted/pkg/sorted.go) | kubernetes/kubernetes | Checks if feature gates are sorted alphabetically in const and var blocks | test file and testdata |
| [`ll`](https://github.com/lightningnetwork/lnd/blob/master/tools/linters/ll.go) | lightningnetwork/lnd | Reports long lines | test file and testdata |
| [`emptyInterface`](https://github.com/mattermost/mattermost/blob/master/tools/mattermost-govet/emptyInterface/emptyInterface.go) | mattermost/mattermost | check for usage of interface{} instead of any | test file and testdata |
| [`emptyStrCmp`](https://github.com/mattermost/mattermost/blob/master/tools/mattermost-govet/emptyStrCmp/emptyStrCmp.go) | mattermost/mattermost | check for len(s) == 0 and len(s) != 0 where s is string | test file and testdata |
| [`enterpriseLicense`](https://github.com/mattermost/mattermost/blob/master/tools/mattermost-govet/license/license.go) | mattermost/mattermost | check the license header for enterprise code. | test file and testdata |
| [`inconsistentReceiverName`](https://github.com/mattermost/mattermost/blob/master/tools/mattermost-govet/inconsistentReceiverName/inconsistentReceiverName.go) | mattermost/mattermost | check for inconsistent receiver names in the methods of a struct | test file and testdata |
| [`license`](https://github.com/mattermost/mattermost/blob/master/tools/mattermost-govet/license/license.go) | mattermost/mattermost | check the license header. | test file and testdata |
| [`mutates`](https://github.com/mattermost/mattermost/blob/master/tools/mattermost-govet/immut/immut.go) | mattermost/mattermost | Annotates functions that mutate their parameters | none found |
| [`pointerToSlice`](https://github.com/mattermost/mattermost/blob/master/tools/mattermost-govet/pointerToSlice/pointerToSlice.go) | mattermost/mattermost | check for usage of pointer to slice in function definitions | test file and testdata |
| [`sortSlices`](https://github.com/mattermost/mattermost/blob/master/tools/mattermost-govet/sortSlices/sortSlices.go) | mattermost/mattermost | check for sort.Strings/sort.Ints/sort.Slice/sort.SliceStable calls, which should use the slices package instead | test file and testdata |
| [`bitclear`](https://github.com/microsoft/typescript-go/blob/main/_tools/customlint/bitclear.go) | microsoft/typescript-go | finds `x &= ^y` and suggests `x &^= y` instead | test file and testdata |
| [`checkchildren`](https://github.com/microsoft/typescript-go/blob/main/_tools/customlint/checkchildren.go) | microsoft/typescript-go | finds early returns in checker dispatch methods that skip checking child nodes | test file and testdata |
| [`emptycase`](https://github.com/microsoft/typescript-go/blob/main/_tools/customlint/emptycase.go) | microsoft/typescript-go | finds empty switch/select cases | test file and testdata |
| [`shadow`](https://github.com/microsoft/typescript-go/blob/main/_tools/customlint/shadow.go) | microsoft/typescript-go | check for unintended shadowing of variables | test file and testdata |
| [`koanfcheck`](https://github.com/OffchainLabs/nitro/blob/master/linters/koanf/koanf.go) | OffchainLabs/nitro | check for koanf misconfigurations | test file and testdata |
| [`namedfieldsinit`](https://github.com/OffchainLabs/nitro/blob/master/linters/namedfieldsinit/namedfieldsinit.go) | OffchainLabs/nitro | check that struct literals with many fields use named field initialization | test file and testdata |
| [`structinit`](https://github.com/OffchainLabs/nitro/blob/master/linters/structinit/structinit.go) | OffchainLabs/nitro | check for struct field initializations | test file and testdata |
| [`comparesame`](https://github.com/OffchainLabs/prysm/blob/develop/tools/analyzers/comparesame/analyzer.go) | OffchainLabs/prysm | Tool to detect comparison (==, !=, \>=, \<=, \>, \<) of identical expressions. | test file and testdata |
| [`gocognit`](https://github.com/OffchainLabs/prysm/blob/develop/tools/analyzers/gocognit/analyzer.go) | OffchainLabs/prysm | Tool to ensure go code does not have high cognitive complexity. | none found |
| [`ineffassign`](https://github.com/OffchainLabs/prysm/blob/develop/tools/analyzers/ineffassign/analyzer.go) | OffchainLabs/prysm | Tool to make sure there are no ineffectual assignments in source code | test file and testdata |
| [`maligned`](https://github.com/OffchainLabs/prysm/blob/develop/tools/analyzers/maligned/analyzer.go) | OffchainLabs/prysm | Tool to detect Go structs that would take less memory if their fields were sorted. | none found |
| [`nop`](https://github.com/OffchainLabs/prysm/blob/develop/tools/analyzers/nop/analyzer.go) | OffchainLabs/prysm | Tool to detect no-op instructions. | test file and testdata |
| [`shadowpredecl`](https://github.com/OffchainLabs/prysm/blob/develop/tools/analyzers/shadowpredecl/analyzer.go) | OffchainLabs/prysm | Tool to detect declarations that shadow predeclared identifiers by having the same name. | test file and testdata |
| [`slicedirect`](https://github.com/OffchainLabs/prysm/blob/develop/tools/analyzers/slicedirect/analyzer.go) | OffchainLabs/prysm | Tool to detect unnecessary slice-to-slice conversion by applying [:] to a slice expression. | test file and testdata |
| [`all_revive`](https://github.com/pingcap/tidb/blob/master/build/linter/allrevive/analyzer.go) | pingcap/tidb | ~6x faster, stricter, configurable, extensible, and beautiful drop-in replacement for golint | none found |
| [`bootstrap`](https://github.com/pingcap/tidb/blob/master/build/linter/bootstrap/analyzer.go) | pingcap/tidb | Check developers don't forget something in TiDB bootstrap logic | none found |
| [`constructor`](https://github.com/pingcap/tidb/blob/master/build/linter/constructor/analyzer.go) | pingcap/tidb | Check developers don't create structs manually without using constructors | test file and testdata |
| [`directives`](https://github.com/pingcap/tidb/blob/master/build/linter/util/util.go) | pingcap/tidb | extracts linter directives | test file |
| [`etcdconfig`](https://github.com/pingcap/tidb/blob/master/build/linter/etcdconfig/analyzer.go) | pingcap/tidb | Check necessary fields of etcd config | none found |
| [`filepermission`](https://github.com/pingcap/tidb/blob/master/build/linter/filepermission/checker.go) | pingcap/tidb | Go files should not have execution permission | none found |
| [`forbidigo`](https://github.com/pingcap/tidb/blob/master/build/linter/forbidigo/analyzer.go) | pingcap/tidb | forbid identifiers | none found |
| [`gci`](https://github.com/pingcap/tidb/blob/master/build/linter/gci/analysis.go) | pingcap/tidb | Gci controls golang package import order and makes it always deterministic. | none found |
| [`gofmt`](https://github.com/pingcap/tidb/blob/master/build/linter/gofmt/analyzer.go) | pingcap/tidb | gofmt checks whether code was gofmt-ed; this tool runs with -s option to check for code simplification | test file |
| [`gosec`](https://github.com/pingcap/tidb/blob/master/build/linter/gosec/analysis.go) | pingcap/tidb | Inspects source code for security problems | none found |
| [`lll`](https://github.com/pingcap/tidb/blob/master/build/linter/lll/analyzer.go) | pingcap/tidb | Reports long lines | none found |
| [`misspell`](https://github.com/pingcap/tidb/blob/master/build/linter/misspell/analyzer.go) | pingcap/tidb | Checks the spelling error in code | none found |
| [`prealloc`](https://github.com/pingcap/tidb/blob/master/build/linter/prealloc/analyzer.go) | pingcap/tidb | Finds slice declarations that could potentially be preallocated | none found |
| [`revive`](https://github.com/pingcap/tidb/blob/master/build/linter/revive/analyzer.go) | pingcap/tidb | ~6x faster, stricter, configurable, extensible, and beautiful drop-in replacement for golint | none found |
| [`unconvert`](https://github.com/pingcap/tidb/blob/master/build/linter/unconvert/analysis.go) | pingcap/tidb | Remove unnecessary type conversions | none found |
| [`setval`](https://github.com/redis/go-redis/blob/master/internal/customvet/checks/setval/setval.go) | redis/go-redis | find Cmder types that are missing a SetVal method | test file and testdata |
| [`directives`](https://github.com/sourcegraph/sourcegraph-public-snapshot/blob/main/dev/linters/nolint/nolint.go) | sourcegraph/sourcegraph-public-snapshot | extracts linter directives | none found |
| [`gocritic`](https://github.com/sourcegraph/sourcegraph-public-snapshot/blob/main/dev/linters/gocritic/gocritic.go) | sourcegraph/sourcegraph-public-snapshot | linter from go-critic/go-critic, modified to be runnable in nogo | none found |
| [`unparam`](https://github.com/sourcegraph/sourcegraph-public-snapshot/blob/main/dev/linters/unparam/unparam.go) | sourcegraph/sourcegraph-public-snapshot | Reports unused function parameters and results in your code | none found |
| [`unused`](https://github.com/sourcegraph/sourcegraph-public-snapshot/blob/main/dev/linters/unused/unused.go) | sourcegraph/sourcegraph-public-snapshot | Unused code | none found |
| [`lowerell`](https://github.com/tailscale/tailscale/blob/main/cmd/vet/lowerell/analyzer.go) | tailscale/tailscale | forbid variables named "l" (lowercase ell) or "I" (uppercase i), which are hard to distinguish from "1" | test file and testdata |
| [`allfxevents`](https://github.com/uber-go/fx/blob/master/tools/analysis/passes/allfxevents/analysis.go) | uber-go/fx | check for unhandled fxevent.Events | test file and testdata |
