# Open-source findings

Snapshot: default branches on 2026-11-03. Reference: golangci-lint v2.15.0 (115 linters; `standard` = errcheck, govet, ineffassign, staticcheck, unused).

## Summary

- Repos surveyed: **431** (220 applications/infra, 200 libraries, 11 lint tools). 1 listed repo not found: LerianStudio/midaz.
- Repos with a golangci-lint config: **281** (255 on v2 format, 26 still v1). Linter adoption across these configs: [linters.md](linters.md); per-repo setups: [repos.md](repos.md).
- Config style (defined in [repos.md](repos.md)): `none` 123, `standard(implicit)` 108, `all` 18, `disable-all(explicit)` 14, `v1-default+enable` 9, `standard` 6, `enable-all` 3.
- Repos with custom `go/analysis` analyzers: **36**, with 205 unique analyzers. 226 were counted; 21 are the same analyzers in `mattermost/mattermost-govet` and in its copy inside `mattermost/mattermost`. 31 of the 205 come from lint-tool repos (kube-api-linter 27, cilium/linters 2, faillint 1, sqlrows 1), which leaves 174 in application and library repos; at least 18 of those wrap or load an existing linter. List: [analyzers.md](analyzers.md).
- `-race` in CI or Makefile: **244/431**, a lower bound: detection is a text match in workflows and Makefiles, and syncthing, for one, passes `-race` through `build.go`. goleak in root go.mod: 70. govulncheck in CI: 75. Fuzz run in CI: 47; repos with fuzz test files: 115.
- Agent instruction files: AGENTS.md 134, CLAUDE.md 87, Copilot instructions 37, .cursor rules 11; written AI contribution policy found in 88.

Method: GitHub REST API (`repos/<r>`, `git/trees/<branch>?recursive=1`) plus raw file reads; GitLab API/raw for gitlab-org projects. Configs parsed with yq. `default: all` and `enable-all` are resolved against the v2.15 linter list minus disables, so a repo pinned to an older golangci-lint gets fewer in practice. CI signals come from `.github/workflows/*.yml`, Makefiles, `*.mk` and Taskfiles; Gerrit/LUCI (golang/*), Bazel-only and internal CI are invisible. Structure fields are heuristics from trees and the root `go.mod`.

## Go team analyzers (stdlib toolchain and gopls)

- The analyzers of `go vet`, `go fix` and gopls are listed in [toolchain.md](toolchain.md), with the Go release each one arrived in.
- The x/tools master branch runs ahead of the release: its `go/analysis/suite/vet` lists 37 analyzers, two more than the 35 that `go vet` runs in Go 1.27 (`scannererr` and `sqlrowserr`).
- golangci-lint `modernize` linter (since v2.6) wraps the same modernize suite; `govet` exposes the vet passes plus extras (`shadow`, `fieldalignment`, `nilness`, `unusedwrite`).
- gvisor `nogo` (Bazel) runs vet + staticcheck + its own checks: `checklocks` (`+checklocks:mu` annotations), `checkescape`, `checkconst`, `checklinkname`, `checkaligned`, `checkimports`. dd-trace-go runs `checklocks` in CI (`.github/workflows/static-checks.yml`).

## CI practices

- golangci-lint-action refs: `v9.3.0` 50, `v9` 42, `v3` 9, `v9.2.0` 9, `v8` 8, `v7` 6, `v9.2.1` 5, `v8.0.0` 5, `v6` 4, commit `ba0d7d2ec06a` 2, commit `4afd733a84b1` 2, `tag` 2.
- golangci-lint versions pinned: `latest` 28, `v2.14.0` 25, `v2.15.0` 21, `v2.11.4` 8, `v2.13.1` 7, `v2.12.2` 6, `v2.10.1` 4, `v2.11` 4, `2.15.0` 4, `v2.13.2` 4, `v2.11.3` 3, `2.14.0` 3, `v2.14` 3, `v2.4.0` 2, `v2.8.0` 2.
- Other tools seen in workflows/Makefiles (repo count): gocovmerge_or_coverage 200, go_mod_tidy_check 168, codeql 144, count1 99, go_vet 91, go_generate_diff 87, goreleaser 85, govulncheck 75, gotestsum 63, shellcheck 57, zizmor 51, pre_commit 43, staticcheck_standalone 36, actionlint 33, gofumpt 30, misspell 27, trivy 23, buf_lint 23, shuffle 20, go_licenses 19, typos 17, bazel 17, apidiff 17, semgrep 16, claude_action 15, buf_breaking 14, scorecard 14, reviewdog 11, modernize 10, codespell 10, copilot_review 9, testcontainers 8, go_fix 7, vettool 7, gosec_standalone 7, gitleaks 6, osv_scanner 5, nilaway 4, deadcode 3, nogo 2, goleak_ci 2, checklocks 1, trunk 1, revive_standalone 1, synctest 1.
- API compatibility checks (apidiff/gorelease): aws/aws-sdk-go-v2, DataDog/dd-trace-go, form3tech-oss/f1, gardener/gardener, go-logr/logr, google/uuid, googleapis/google-cloud-go, grpc-ecosystem/grpc-gateway, IBM/sarama, kubernetes-sigs/cluster-api, kubernetes-sigs/controller-runtime, kubernetes-sigs/kubebuilder, open-telemetry/opentelemetry-collector, open-telemetry/opentelemetry-collector-contrib, open-telemetry/opentelemetry-go, planetscale/cli, trpc-group/trpc-go.
- Fuzzing in CI: ava-labs/avalanchego, BurntSushi/toml, canonical/snapd, cilium/cilium, cloudflare/cloudflared, cometbft/cometbft, containerd/containerd, cosmos/cosmos-sdk, crossplane/crossplane, dgraph-io/dgraph, erigontech/erigon, expr-lang/expr, formancehq/ledger, getkin/kin-openapi, go-git/go-git, goccy/go-yaml, google/syzkaller, govalues/decimal, grafana/alloy, grafana/pyroscope, hashicorp/boundary, IBM/sarama, junegunn/fzf, klauspost/compress, lestrrat-go/jwx, lib/pq, Masterminds/semver, mattn/go-sqlite3, moov-io/ach, moov-io/fed, moov-io/iso8583, moov-io/watchman, moov-io/wire, OffchainLabs/nitro, OffchainLabs/prysm, open-policy-agent/opa, open-telemetry/opentelemetry-go, openkruise/kruise, ory/keto, projectdiscovery/nuclei, prometheus/alertmanager, prometheus/prometheus, rabbitmq/amqp091-go, runatlantis/atlantis, valyala/fasthttp, woodpecker-ci/woodpecker, zalando/skipper.

## Repos with no golangci-lint config

What each repo uses instead, from workflows, Makefiles and the file tree. `lint script` entries are files whose name contains `lint` or `vet`.

- a-h/templ (library, 10595★): nothing visible on GitHub
- aarondl/sqlboiler (library, 6978★): nothing visible on GitHub
- Adyen/adyen-go-api-library (library, 67★): nothing visible on GitHub
- alicebob/miniredis (library, 3635★): nothing visible on GitHub
- alitto/pond (library, 2204★): nothing visible on GitHub
- beego/beego (library, 32428★): nothing visible on GitHub
- blnkfinance/blnk (application/infra, 582★): golangci-lint in CI with default config
- bojanz/currency (library, 644★): staticcheck, go vet
- BurntSushi/toml (library, 5028★): staticcheck
- bytedance/sonic (library, 9650★): nothing visible on GitHub
- cadence-workflow/cadence (application/infra, 9536★): 1 custom analyzers, go vet, golangci-lint in CI with default config
- cenkalti/backoff (library, 4094★): go vet
- cloudflare/cloudflare-go (library, 2111★): nothing visible on GitHub
- cockroachdb/apd (library, 811★): staticcheck, go vet
- cockroachdb/cockroach (application/infra, 32602★): 19 custom analyzers, Bazel nogo, lint script `build/github/lint.sh`, `pkg/cmd/dev/lint.go`
- cockroachdb/cockroach-go (library, 170★): staticcheck, go vet
- cockroachdb/errors (library, 2479★): nothing visible on GitHub
- cockroachdb/pebble (library, 6076★): lint script `internal/lint/lint.go`, `internal/lint/lint_test.go`
- coder/websocket (library, 5553★): lint script `ci/lint.sh`
- coinbase/chainstorage (application/infra, 97★): go vet
- coinbase/mesh-sdk-go (library, 199★): golangci-lint in CI with default config
- confluentinc/confluent-kafka-go (library, 5175★): nothing visible on GitHub
- coreos/go-oidc (library, 2503★): staticcheck
- DATA-DOG/go-sqlmock (library, 6572★): nothing visible on GitHub
- DataDog/datadog-go (library, 376★): go vet
- dgraph-io/badger (library, 15798★): nothing visible on GitHub
- digitalocean/doctl (application/infra, 3455★): nothing visible on GitHub
- digitalocean/godo (library, 1547★): go vet
- dolthub/dolt (application/infra, 24807★): go vet
- dominikh/go-tools (lint-tool, 6921★): staticcheck.conf, staticcheck, go vet, lint script `analysis/lint/lint.go`, `analysis/lint/testutil/check.go`
- encoredev/encore (application/infra, 12686★): staticcheck, semgrep
- ericlagergren/decimal (library, 581★): nothing visible on GitHub
- expr-lang/expr (library, 8065★): nothing visible on GitHub
- failsafe-go/failsafe-go (library, 2259★): nothing visible on GitHub
- fatih/faillint (lint-tool, 243★): 1 custom analyzers, staticcheck
- fluxcd/flux2 (application/infra, 8495★): go vet
- flyingmutant/rapid (library, 909★): nothing visible on GitHub
- frankban/quicktest (library, 527★): nothing visible on GitHub
- fsnotify/fsnotify (library, 10808★): staticcheck.conf, staticcheck, go vet
- gardener/gardener (application/infra, 3480★): 1 custom analyzers, go vet
- getkin/kin-openapi (library, 3319★): go vet
- go-chi/chi (library, 23046★): nothing visible on GitHub
- go-json-experiment/json (library, 543★): nothing visible on GitHub
- go-kit/kit (library, 27407★): nothing visible on GitHub
- go-redsync/redsync (library, 4058★): staticcheck, go vet
- go-resty/resty (library, 11824★): nothing visible on GitHub
- go-sql-driver/mysql (library, 15276★): staticcheck
- gofrs/uuid (library, 1808★): nothing visible on GitHub
- gohugoio/hugo (application/infra, 90345★): staticcheck.conf, staticcheck, go vet, lint script `docs/scripts/lint-headings.sh`
- golang-jwt/jwt (library, 9260★): staticcheck.conf, go vet, golangci-lint in CI with default config
- golang/crypto (library, 3353★): nothing visible on GitHub (Gerrit + LUCI; `go test` runs a vet subset)
- golang/exp (library, 866★): nothing visible on GitHub (Gerrit + LUCI; `go test` runs a vet subset)
- golang/go (application/infra, 139554★): (Gerrit + LUCI; `go test` runs a vet subset)
- golang/mock (library, 9318★, archived): go vet (Gerrit + LUCI; `go test` runs a vet subset)
- golang/net (library, 3043★): nothing visible on GitHub (Gerrit + LUCI; `go test` runs a vet subset)
- golang/oauth2 (library, 5906★): nothing visible on GitHub (Gerrit + LUCI; `go test` runs a vet subset)
- golang/sync (library, 936★): nothing visible on GitHub (Gerrit + LUCI; `go test` runs a vet subset)
- golang/time (library, 427★): nothing visible on GitHub (Gerrit + LUCI; `go test` runs a vet subset)
- golang/tools (application/infra, 8014★): lint script `go/analysis/unitchecker/vet_std_test.go`, `gopls/internal/settings/staticcheck.go` (Gerrit + LUCI; `go test` runs a vet subset)
- golang/vuln (application/infra, 534★): nothing visible on GitHub (Gerrit + LUCI; `go test` runs a vet subset)
- google/cel-go (library, 5★): nothing visible on GitHub
- google/go-cmp (library, 4683★): nothing visible on GitHub
- google/gvisor (application/infra, 19863★): 6 custom analyzers, Bazel nogo, lint script `tools/lint.sh`
- google/uuid (library, 6151★): nothing visible on GitHub
- google/wire (library, 14377★, archived): nothing visible on GitHub
- googleapis/google-cloud-go (library, 4550★): staticcheck, lint script `.github/workflows/vet.sh`
- GoogleCloudPlatform/golang-samples (application/infra, 4666★): go vet
- gorilla/mux (library, 21833★): golangci-lint in CI with default config
- gorilla/websocket (library, 24885★): nothing visible on GitHub
- gostaticanalysis/nilerr (lint-tool, 65★): nothing visible on GitHub
- grab/async (library, 30★): nothing visible on GitHub
- grab/talaria (application/infra, 126★): nothing visible on GitHub
- grafana/k6 (application/infra, 32115★): nothing visible on GitHub
- grpc-ecosystem/grpc-gateway (library, 20009★): staticcheck.conf, staticcheck
- grpc/grpc-go (library, 23103★): lint script `scripts/vet-proto.sh`, `scripts/vet.sh`
- hashicorp/go-multierror (library, 2590★): golangci-lint in CI with default config
- hashicorp/go-plugin (library, 6116★): golangci-lint in CI with default config
- hashicorp/terraform (application/infra, 50119★): 1 custom analyzers, staticcheck.conf, go vet, lint script `scripts/staticcheck.sh`
- hibiken/asynq (library, 13808★): golangci-lint in CI with default config
- holiman/uint256 (library, 384★): nothing visible on GitHub
- influxdata/influxdb (application/infra, 31797★): nothing visible on GitHub
- jmoiron/sqlx (library, 17742★): staticcheck, go vet
- joho/godotenv (library, 10678★): nothing visible on GitHub
- junegunn/fzf (application/infra, 83986★): nothing visible on GitHub
- kelseyhightower/envconfig (library, 5472★): nothing visible on GitHub
- klauspost/compress (library, 5710★): go vet
- knadh/koanf (library, 4230★): nothing visible on GitHub
- knadh/listmonk (application/infra, 24134★): nothing visible on GitHub
- lib/pq (library, 9971★): staticcheck.conf, staticcheck, go vet
- lmittmann/tint (library, 1369★): staticcheck, go vet
- Masterminds/squirrel (library, 7985★): nothing visible on GitHub
- matryer/moq (library, 2206★): go vet
- mattn/go-sqlite3 (library, 9267★): nothing visible on GitHub
- mercadolibre/golang-restclient (library, 154★): nothing visible on GitHub
- mercari/go-circuitbreaker (library, 384★): golangci-lint in CI with default config
- mitchellh/mapstructure (library, 8009★, archived): nothing visible on GitHub
- monzo/slog (library, 50★): nothing visible on GitHub
- monzo/terrors (library, 89★): go vet
- monzo/typhon (library, 787★): go vet
- moov-io/ach (application/infra, 570★): nothing visible on GitHub (config generated at runtime by moov-io/infra `go/lint-project.sh`)
- moov-io/fed (application/infra, 130★): go vet (config generated at runtime by moov-io/infra `go/lint-project.sh`)
- moov-io/infra (application/infra, 25★): lint script `go/lint-project.sh`
- moov-io/iso8583 (application/infra, 536★): nothing visible on GitHub (config generated at runtime by moov-io/infra `go/lint-project.sh`)
- moov-io/watchman (application/infra, 517★): nothing visible on GitHub (config generated at runtime by moov-io/infra `go/lint-project.sh`)
- moov-io/wire (application/infra, 99★, archived): go vet (config generated at runtime by moov-io/infra `go/lint-project.sh`)
- mosn/mosn (application/infra, 4507★): golangci-lint in CI with default config
- ncruces/go-sqlite3 (library, 1132★): go vet
- nsqio/nsq (application/infra, 25774★): golangci-lint in CI with default config
- oapi-codegen/oapi-codegen (library, 8640★): nothing visible on GitHub
- oklog/ulid (library, 5050★): staticcheck, go vet
- onsi/ginkgo (library, 9069★): go vet
- panjf2000/ants (library, 14520★): golangci-lint in CI with default config
- pkg/errors (library, 8257★): staticcheck
- plaid/plaid-go (library, 233★): nothing visible on GitHub
- projectdiscovery/nuclei (application/infra, 32565★): go vet, golangci-lint in CI with default config
- protocolbuffers/protobuf-go (library, 3364★): nothing visible on GitHub
- razorpay/razorpay-go (library, 60★): nothing visible on GitHub
- redis/rueidis (library, 2993★): nothing visible on GitHub
- Rhymond/go-money (library, 1912★): nothing visible on GitHub
- robfig/cron (library, 14198★): nothing visible on GitHub
- rogpeppe/go-internal (library, 994★): nothing visible on GitHub
- rqlite/rqlite (application/infra, 17913★): nothing visible on GitHub
- rs/zerolog (library, 12530★): lint script `cmd/lint/lint.go`
- seaweedfs/seaweedfs (application/infra, 35888★): staticcheck, go vet
- sethvargo/go-envconfig (library, 1236★): nothing visible on GitHub
- sourcegraph/sourcegraph-public-snapshot (application/infra, 10284★, archived): 6 custom analyzers, Bazel nogo, lint script `dev/depgraph/lint.go`, `dev/linters/staticcheck/staticcheck.go`
- sourcegraph/zoekt (application/infra, 2025★): nothing visible on GitHub
- sqlc-dev/sqlc (library, 18428★): go vet, lint script `internal/cmd/vet.go`, `internal/cmd/vet_sqlite.go`
- square/go-jose (library, 1956★, archived): nothing visible on GitHub
- stretchr/testify (library, 26242★): nothing visible on GitHub
- stripe/smokescreen (application/infra, 1387★): staticcheck, go vet
- stripe/stripe-mock (application/infra, 1660★): staticcheck.conf, staticcheck, go vet
- stripe/veneur (application/infra, 1741★, archived): nothing visible on GitHub
- supabase/auth (application/infra, 2592★): go vet
- superfly/litefs (application/infra, 4913★): staticcheck
- temporalio/sdk-go (library, 996★): 3 custom analyzers
- ThreeDotsLabs/watermill (library, 9939★): golangci-lint in CI with default config
- tidwall/gjson (library, 15559★): nothing visible on GitHub
- tigerbeetle/tigerbeetle (application/infra, 17304★): nothing visible on GitHub
- twilio/twilio-go (library, 382★): go vet, golangci-lint in CI with default config
- twitchtv/twirp (library, 7525★): nothing visible on GitHub
- uber-go/mock (library, 3428★): go vet
- upper/db (library, 3661★): nothing visible on GitHub
- uptrace/bun (library, 5004★): go vet, golangci-lint in CI with default config
- valkey-io/valkey-go (library, 694★): nothing visible on GitHub
- vmihailenco/msgpack (library, 2674★): go vet
- zalando/skipper (application/infra, 3333★): staticcheck, go vet
- zerodha/dungbeetle (application/infra, 1285★): nothing visible on GitHub
- zerodha/gokiteconnect (library, 215★): go vet
- zeromicro/go-zero (library, 33420★): go vet

## Coverage limits

- LerianStudio/midaz (open-source ledger) returned 404 on 2026-11-03.
- No public Go code found for Kraken, Revolut, Wise, Nubank, Brex, Robinhood, Grab beyond small libraries; Monzo, Mercado Libre, Razorpay, Zerodha, Gojek, Coinbase, Square/Block, Stripe repos here are SDKs or tools, not their production lint setup.
- Sourcegraph moved to a private monorepo; `sourcegraph-public-snapshot` (archived) is the last public copy of `dev/linters` + nogo.
- GitLab projects: only root files were read (no recursive tree), so structure and fuzz counts are partial.
- Trees truncated by the GitHub API for: aws/aws-sdk-go-v2, microsoft/typescript-go, openshift/origin, pulumi/pulumi. Configs were still fetched, but analyzer and structure scans may miss files.
- `-race` detection is a text match in workflows/Makefiles; repos that pass it through scripts (`hack/*.sh`, `build/*.sh`) or Bazel show as "no".
- Layering, DI and error-convention fields are tree/go.mod heuristics, not code reading.

## Sources

- golangci-lint v2.15.0 linter list: https://github.com/golangci/golangci-lint/blob/v2.15.0/jsonschema/golangci.jsonschema.json and https://github.com/golangci/golangci-lint/blob/v2.15.0/pkg/lint/lintersdb/builder_linter.go
- go vet suite: https://github.com/golang/tools/blob/master/go/analysis/suite/vet/vet.go ; go fix suite: https://github.com/golang/tools/blob/master/go/analysis/suite/fix/fix.go ; modernize: https://github.com/golang/tools/blob/master/go/analysis/passes/modernize/modernize.go ; gopls: https://github.com/golang/tools/blob/master/gopls/doc/analyzers.md
- Moov shared lint script: https://github.com/moov-io/infra/blob/master/go/lint-project.sh
- Gitaly analyzers: https://gitlab.com/gitlab-org/gitaly/-/tree/master/tools/golangci-lint/gitaly
- Per-repo configs and custom analyzers: [repos.md](repos.md).
