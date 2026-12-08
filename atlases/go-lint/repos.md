# Repositories

The 432 repositories of the survey: 221 applications and infrastructure projects, 200 libraries and 11 lint tools. 431 were readable on 2026-11-03; LerianStudio/midaz returned 404. Snapshot basis and method: [README.md](README.md).

281 repositories have a golangci-lint configuration: 255 in the v2 format and 26 in v1. By style: `none` 123, `standard(implicit)` 108, `all` 18, `disable-all(explicit)` 14, `v1-default+enable` 9, `standard` 6, `enable-all` 3.

## Strictest configurations

The 25 v2 configurations with the most linters enabled. Counts are resolved against the v2.15.0 linter list and match `golangci-lint linters`. The 26 v1 configurations are left out because golangci-lint v2.15 cannot load them; two of them enable more than most of this table (`gostaticanalysis/sqlrows` and `form3tech-oss/go-pact-testing`).

`nolintlint`: E = requires an explanation, S = requires the linter's name.

| Repository | Kind | Style | Linters on | Disabled explicitly | Custom analyzers | Semgrep rules | Ruleguard rules | nolintlint | -race | govulncheck | Config |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: | --- | --- | --- | --- |
| [form3tech-oss/f1](https://github.com/form3tech-oss/f1) | application/infra | `all` | 98 | 17 | 0 | 0 | 0 | ES | yes | no | `.golangci.yml` |
| [connectrpc/connect-go](https://github.com/connectrpc/connect-go) | library | `all` | 94 | 21 | 0 | 0 | 0 | — | yes | no | `.golangci.yml` |
| [bufbuild/protovalidate-go](https://github.com/bufbuild/protovalidate-go) | library | `all` | 91 | 24 | 0 | 0 | 0 | — | yes | no | `.golangci.yml` |
| [riverqueue/river](https://github.com/riverqueue/river) | library | `all` | 91 | 24 | 0 | 0 | 0 | — | yes | no | `.golangci.yaml` |
| [crossplane/crossplane](https://github.com/crossplane/crossplane) | application/infra | `all` | 90 | 25 | 0 | 0 | 0 | ES | no | no | `.golangci.yml` |
| [google/osv-scanner](https://github.com/google/osv-scanner) | application/infra | `all` | 88 | 27 | 0 | 0 | 0 | — | no | no | `.golangci.yaml` |
| [flashbots/mev-boost](https://github.com/flashbots/mev-boost) | application/infra | `all` | 79 | 36 | 0 | 0 | 0 | — | yes | no | `.golangci.yml` |
| [cri-o/cri-o](https://github.com/cri-o/cri-o) | application/infra | `none` | 76 | 0 | 0 | 0 | 0 | — | no | yes | `.golangci.yml` |
| [traefik/traefik](https://github.com/traefik/traefik) | application/infra | `all` | 76 | 39 | 0 | 0 | 0 | — | no | no | `.golangci.yml` |
| [lestrrat-go/jwx](https://github.com/lestrrat-go/jwx) | library | `all` | 74 | 41 | 0 | 0 | 0 | — | no | no | `.golangci.yml` |
| [valyala/fasthttp](https://github.com/valyala/fasthttp) | library | `all` | 73 | 42 | 0 | 0 | 0 | — | yes | no | `.golangci.yml` |
| [syncthing/syncthing](https://github.com/syncthing/syncthing) | application/infra | `all` | 72 | 43 | 0 | 0 | 0 | — | no | yes | `.golangci.yml` |
| [lightningnetwork/lnd](https://github.com/lightningnetwork/lnd) | application/infra | `all` | 70 | 45 | 2 | 0 | 0 | — | yes | yes | `.golangci.yml` |
| [tektoncd/pipeline](https://github.com/tektoncd/pipeline) | application/infra | `standard(implicit)` | 69 | 34 | 0 | 0 | 0 | — | yes | no | `.golangci.yml` |
| [block/ftl](https://github.com/block/ftl) | application/infra | `all` | 68 | 47 | 0 | 0 | 0 | — | yes | no | `.golangci.yml` |
| [goccy/go-json](https://github.com/goccy/go-json) | library | `all` | 67 | 48 | 0 | 0 | 0 | — | yes | no | `.golangci.yml` |
| [lightninglabs/loop](https://github.com/lightninglabs/loop) | application/infra | `all` | 67 | 48 | 0 | 0 | 0 | — | yes | no | `.golangci.yml` |
| [gofiber/fiber](https://github.com/gofiber/fiber) | library | `standard(implicit)` | 65 | 0 | 0 | 0 | 0 | ES | yes | yes | `.golangci.yml` |
| [revive-lint/revive](https://github.com/revive-lint/revive) | lint-tool | `none` | 65 | 0 | 0 | 0 | 0 | ES | yes | no | `.golangci.yml` |
| [formancehq/ledger](https://github.com/formancehq/ledger) | application/infra | `none` | 64 | 0 | 0 | 0 | 0 | — | yes | no | `.golangci.yaml` |
| [dapr/dapr](https://github.com/dapr/dapr) | application/infra | `all` | 63 | 52 | 0 | 0 | 0 | — | yes | yes | `.golangci.yml` |
| [go-playground/validator](https://github.com/go-playground/validator) | library | `all` | 62 | 53 | 0 | 0 | 0 | — | yes | no | `.golangci.yaml` |
| [cilium/linters](https://github.com/cilium/linters) | lint-tool | `none` | 60 | 0 | 2 | 0 | 0 | — | no | no | `.golangci.yml` |
| [gruntwork-io/terragrunt](https://github.com/gruntwork-io/terragrunt) | application/infra | `standard(implicit)` | 59 | 0 | 0 | 0 | 0 | ES | yes | no | `.golangci.yml` |
| [cert-manager/cert-manager](https://github.com/cert-manager/cert-manager) | application/infra | `none` | 57 | 1 | 0 | 0 | 0 | — | no | yes | `.golangci.yaml` |

## All repositories

- **Organization**, **Kind** and **Domain** are the survey's own classification.
- **Stars** and **Last push** are as of 2026-11-03.
- **Config**: the golangci-lint configuration format, or — when the repository has none.
- **Style**: how the configuration selects linters. In v2: `none` is `default: none` (only the linters named under `enable` run), `standard(implicit)` has no `default` key (the standard set plus `enable`), `standard` sets `default: standard`, and `all` sets `default: all`. In v1: `disable-all(explicit)` sets `disable-all: true`, `enable-all` sets `enable-all: true`, and `v1-default+enable` adds `enable` to the v1 defaults.
- The list holds repositories as they were classified for the survey. Two are no longer mainly Go: influxdata/influxdb (mostly Rust) and tigerbeetle/tigerbeetle (mostly Zig). The google/cel-go row describes a repository created on 2026-09-03 at that name; the CEL Go project itself is at cel-expr/cel-go, which is not in the list.
- **Linters on**: resolved against the v2.15.0 linter list, which overstates a repository pinned to an older version.
- **Analyzers**: custom `go/analysis` analyzers found in the repository; they are listed in [analyzers.md](analyzers.md).
- **-race** and **govulncheck**: found by text match in workflows, Makefiles and Taskfiles, so both are lower bounds.
- **Agent files**: agent instruction files committed to the repository.

| Repository | Organization | Kind | Domain | Stars | Last push | Config | Style | Linters on | Analyzers | -race | govulncheck | Agent files |
| --- | --- | --- | --- | ---: | --- | --- | --- | ---: | ---: | --- | --- | --- |
| [1Password/onepassword-operator](https://github.com/1Password/onepassword-operator) | 1Password | application/infra | security | 627 | 2026-10-23 | v2 | `none` | 17 | 0 | no | no | — |
| [99designs/gqlgen](https://github.com/99designs/gqlgen) | 99designs | library | lib/api | 10,773 | 2026-10-29 | v2 | `none` | 28 | 0 | yes | no | — |
| [a-h/templ](https://github.com/a-h/templ) | community | library | lib/web | 10,595 | 2026-10-30 | — | — | — | 0 | no | no | Copilot instructions |
| [aarondl/sqlboiler](https://github.com/aarondl/sqlboiler) | community | library | lib/db | 6,978 | 2026-07-12 | — | — | — | 0 | no | no | — |
| [Adyen/adyen-go-api-library](https://github.com/Adyen/adyen-go-api-library) | Adyen | library | fintech/sdk | 67 | 2026-11-03 | — | — | — | 0 | no | no | AGENTS.md |
| [alecthomas/kong](https://github.com/alecthomas/kong) | community | library | lib/cli | 3,196 | 2026-11-02 | v1 | `enable-all` | 76 | 0 | no | no | — |
| [algorand/go-algorand](https://github.com/algorand/go-algorand) | Algorand | application/infra | fintech/crypto | 1,437 | 2026-11-03 | v2 | `none` | 19 | 3 | yes | no | AGENTS.md, CLAUDE.md, `.claude/` |
| [alibaba/sentinel-golang](https://github.com/alibaba/sentinel-golang) | Alibaba | library | library | 2,964 | 2026-07-02 | v1 | `disable-all(explicit)` | 4 | 0 | yes | no | — |
| [alicebob/miniredis](https://github.com/alicebob/miniredis) | community | library | lib/testing | 3,635 | 2026-10-28 | — | — | — | 0 | yes | no | — |
| [alitto/pond](https://github.com/alitto/pond) | community | library | lib/concurrency | 2,204 | 2026-10-24 | — | — | — | 0 | yes | no | — |
| [anchore/syft](https://github.com/anchore/syft) | Anchore | application/infra | security | 9,821 | 2026-11-03 | v2 | `none` | 25 | 0 | no | no | — |
| [apache/casbin](https://github.com/apache/casbin) | community | library | lib/authz | 20,475 | 2026-11-02 | v2 | `none` | 49 | 0 | yes | no | — |
| [apache/dubbo-go](https://github.com/apache/dubbo-go) | Apache | library | rpc | 4,974 | 2026-11-02 | v2 | `none` | 6 | 0 | yes | no | — |
| [aquasecurity/trivy](https://github.com/aquasecurity/trivy) | Aqua Security | application/infra | security | 38,941 | 2026-11-03 | v2 | `none` | 18 | 0 | no | no | — |
| [argoproj/argo-cd](https://github.com/argoproj/argo-cd) | CNCF | application/infra | infra/cd | 24,530 | 2026-11-03 | v2 | `standard(implicit)` | 24 | 0 | yes | no | AGENTS.md, CLAUDE.md |
| [argoproj/argo-workflows](https://github.com/argoproj/argo-workflows) | CNCF | application/infra | infra/workflow | 17,079 | 2026-11-03 | v2 | `standard(implicit)` | 41 | 0 | no | no | AGENTS.md, CLAUDE.md |
| [ariga/atlas](https://github.com/ariga/atlas) | Ariga | application/infra | db/tooling | 8,808 | 2026-11-03 | v2 | `none` | 3 | 0 | yes | no | — |
| [authelia/authelia](https://github.com/authelia/authelia) | community | application/infra | security/identity | 29,494 | 2026-11-03 | v2 | `standard(implicit)` | 20 | 0 | no | no | — |
| [authzed/spicedb](https://github.com/authzed/spicedb) | AuthZed | application/infra | security/authz | 7,191 | 2026-11-01 | v2 | `standard(implicit)` | 29 | 12 | no | no | — |
| [ava-labs/avalanchego](https://github.com/ava-labs/avalanchego) | Ava Labs | application/infra | fintech/crypto | 2,360 | 2026-11-03 | v2 | `none` | 36 | 0 | yes | no | — |
| [aws/aws-sdk-go-v2](https://github.com/aws/aws-sdk-go-v2) | AWS | library | sdk | 3,681 | 2026-11-03 | v1 | `disable-all(explicit)` | 1 | 0 | yes | no | — |
| [aws/karpenter-provider-aws](https://github.com/aws/karpenter-provider-aws) | AWS | application/infra | infra/k8s | 7,731 | 2026-11-03 | v2 | `standard(implicit)` | 18 | 0 | no | yes | AGENTS.md |
| [Azure/azure-sdk-for-go](https://github.com/Azure/azure-sdk-for-go) | Microsoft | library | sdk | 1,857 | 2026-11-03 | v2 | `standard(implicit)` | 6 | 0 | no | no | AGENTS.md, Copilot instructions |
| [beego/beego](https://github.com/beego/beego) | community | library | framework | 32,428 | 2026-10-05 | — | — | — | 0 | no | no | — |
| [blnkfinance/blnk](https://github.com/blnkfinance/blnk) | Blnk | application/infra | fintech/ledger | 582 | 2026-11-03 | — | — | — | 0 | yes | no | — |
| [block/ftl](https://github.com/block/ftl) (archived) | Block | application/infra | framework | 89 | 2025-08-11 | v2 | `all` | 68 | 0 | yes | no | Cursor rules |
| [bnb-chain/bsc](https://github.com/bnb-chain/bsc) | BNB Chain | application/infra | fintech/crypto | 3,310 | 2026-11-03 | v2 | `none` | 14 | 0 | no | no | AGENTS.md |
| [bojanz/currency](https://github.com/bojanz/currency) | community | library | lib/money | 644 | 2026-11-02 | — | — | — | 0 | yes | no | — |
| [btcsuite/btcd](https://github.com/btcsuite/btcd) | community | application/infra | fintech/bitcoin | 6,719 | 2026-10-21 | v2 | `standard(implicit)` | 5 | 0 | yes | no | — |
| [bufbuild/buf](https://github.com/bufbuild/buf) | Buf | application/infra | rpc/devtools | 11,514 | 2026-11-03 | v2 | `none` | 40 | 0 | yes | yes | — |
| [bufbuild/protovalidate-go](https://github.com/bufbuild/protovalidate-go) | Buf | library | lib/validation | 496 | 2026-11-02 | v2 | `all` | 91 | 0 | yes | no | — |
| [buildkite/agent](https://github.com/buildkite/agent) | Buildkite | application/infra | devtools/ci | 1,102 | 2026-11-03 | v2 | `standard(implicit)` | 6 | 0 | no | no | AGENTS.md |
| [BurntSushi/toml](https://github.com/BurntSushi/toml) | community | library | lib/encoding | 5,028 | 2026-08-18 | — | — | — | 0 | yes | no | — |
| [bytedance/sonic](https://github.com/bytedance/sonic) | ByteDance | library | library | 9,650 | 2026-10-27 | — | — | — | 0 | yes | no | AGENTS.md |
| [caarlos0/env](https://github.com/caarlos0/env) | community | library | lib/config | 6,353 | 2026-11-03 | v2 | `standard(implicit)` | 22 | 0 | yes | yes | — |
| [caddyserver/caddy](https://github.com/caddyserver/caddy) | community | application/infra | networking | 78,701 | 2026-11-03 | v2 | `none` | 32 | 0 | yes | yes | AGENTS.md |
| [cadence-workflow/cadence](https://github.com/cadence-workflow/cadence) | Uber | application/infra | workflow | 9,536 | 2026-11-03 | — | — | — | 1 | yes | no | AGENTS.md, CLAUDE.md, Cursor rules, `.claude/` |
| [canonical/lxd](https://github.com/canonical/lxd) | Canonical | application/infra | infra/virt | 4,847 | 2026-11-03 | v2 | `standard(implicit)` | 14 | 0 | no | yes | AGENTS.md, Copilot instructions |
| [canonical/snapd](https://github.com/canonical/snapd) | Canonical | application/infra | infra | 2,054 | 2026-11-03 | v2 | `none` | 8 | 0 | yes | no | AGENTS.md |
| [cashapp/hermit](https://github.com/cashapp/hermit) | Block (Cash App) | application/infra | devtools | 950 | 2026-11-03 | v2 | `standard(implicit)` | 55 | 0 | no | no | AGENTS.md, CLAUDE.md |
| [celestiaorg/celestia-node](https://github.com/celestiaorg/celestia-node) | Celestia | application/infra | fintech/crypto | 1,001 | 2026-11-03 | v2 | `standard(implicit)` | 30 | 0 | yes | no | CLAUDE.md |
| [cenkalti/backoff](https://github.com/cenkalti/backoff) | community | library | lib/resilience | 4,094 | 2026-11-01 | — | — | — | 0 | yes | no | — |
| [centrifugal/centrifugo](https://github.com/centrifugal/centrifugo) | community | application/infra | messaging | 10,946 | 2026-11-03 | v2 | `none` | 7 | 0 | yes | yes | — |
| [cert-manager/cert-manager](https://github.com/cert-manager/cert-manager) | CNCF | application/infra | security/pki | 14,145 | 2026-11-03 | v2 | `none` | 57 | 0 | no | yes | — |
| [charmbracelet/bubbletea](https://github.com/charmbracelet/bubbletea) | Charm | library | cli | 45,597 | 2026-11-01 | v2 | `standard(implicit)` | 27 | 0 | yes | no | — |
| [cilium/cilium](https://github.com/cilium/cilium) | Isovalent/CNCF | application/infra | networking | 25,768 | 2026-11-03 | v2 | `none` | 16 | 2 | yes | no | AGENTS.md |
| [cilium/linters](https://github.com/cilium/linters) | Isovalent/CNCF | lint-tool | lint | 3 | 2026-10-14 | v2 | `none` | 60 | 2 | no | no | — |
| [cli/cli](https://github.com/cli/cli) | GitHub | application/infra | cli | 46,857 | 2026-11-03 | v2 | `none` | 20 | 0 | yes | yes | AGENTS.md |
| [ClickHouse/clickhouse-go](https://github.com/ClickHouse/clickhouse-go) | ClickHouse | library | db/driver | 3,356 | 2026-11-03 | v2 | `none` | 7 | 0 | yes | no | AGENTS.md, CLAUDE.md, `.claude/` |
| [cloudflare/cfssl](https://github.com/cloudflare/cfssl) | Cloudflare | application/infra | crypto/pki | 9,492 | 2026-10-22 | v2 | `none` | 1 | 0 | no | no | — |
| [cloudflare/circl](https://github.com/cloudflare/circl) | Cloudflare | library | crypto | 1,733 | 2026-11-03 | v2 | `none` | 19 | 0 | yes | no | AGENTS.md |
| [cloudflare/cloudflare-go](https://github.com/cloudflare/cloudflare-go) | Cloudflare | library | sdk | 2,111 | 2026-10-20 | — | — | — | 0 | no | no | — |
| [cloudflare/cloudflared](https://github.com/cloudflare/cloudflared) | Cloudflare | application/infra | networking | 16,421 | 2026-10-30 | v2 | `standard(implicit)` | 31 | 0 | yes | no | AGENTS.md |
| [cloudflare/pint](https://github.com/cloudflare/pint) | Cloudflare | application/infra | observability | 1,057 | 2026-11-03 | v2 | `standard(implicit)` | 32 | 0 | yes | no | — |
| [cloudwego/hertz](https://github.com/cloudwego/hertz) | ByteDance | library | web | 7,401 | 2026-10-20 | v2 | `none` | 5 | 0 | yes | yes | — |
| [cloudwego/kitex](https://github.com/cloudwego/kitex) | ByteDance | library | rpc | 8,067 | 2026-10-21 | v2 | `none` | 5 | 0 | yes | no | — |
| [cockroachdb/apd](https://github.com/cockroachdb/apd) | Cockroach Labs | library | lib/money | 811 | 2026-10-22 | — | — | — | 0 | yes | no | — |
| [cockroachdb/cockroach](https://github.com/cockroachdb/cockroach) | Cockroach Labs | application/infra | db | 32,602 | 2026-10-29 | — | — | — | 19 | no | no | CLAUDE.md, `.claude/` |
| [cockroachdb/cockroach-go](https://github.com/cockroachdb/cockroach-go) | Cockroach Labs | library | lib/db | 170 | 2026-09-25 | — | — | — | 0 | no | no | — |
| [cockroachdb/errors](https://github.com/cockroachdb/errors) | Cockroach Labs | library | lib/errors | 2,479 | 2026-10-19 | — | — | — | 0 | no | no | — |
| [cockroachdb/pebble](https://github.com/cockroachdb/pebble) | Cockroach Labs | library | db | 6,076 | 2026-11-03 | — | — | — | 0 | yes | no | CLAUDE.md, `.claude/` |
| [codenotary/immudb](https://github.com/codenotary/immudb) | Codenotary | application/infra | db/ledger | 9,049 | 2026-10-21 | v1 | `v1-default+enable` | 8 | 0 | no | no | — |
| [coder/coder](https://github.com/coder/coder) | Coder | application/infra | devtools | 17,259 | 2026-11-03 | v2 | `none` | 31 | 1 | yes | no | AGENTS.md, CLAUDE.md, Cursor rules, `.claude/` |
| [coder/websocket](https://github.com/coder/websocket) | Coder | library | lib/web | 5,553 | 2026-11-03 | — | — | — | 0 | no | no | AGENTS.md |
| [coinbase/chainstorage](https://github.com/coinbase/chainstorage) | Coinbase | application/infra | fintech/crypto | 97 | 2025-06-11 | — | — | — | 0 | no | no | — |
| [coinbase/kryptology](https://github.com/coinbase/kryptology) (archived) | Coinbase | library | fintech/crypto | 869 | 2022-09-08 | v1 | `disable-all(explicit)` | 7 | 0 | no | no | — |
| [coinbase/mesh-sdk-go](https://github.com/coinbase/mesh-sdk-go) | Coinbase | library | fintech/crypto | 199 | 2026-10-28 | — | — | — | 0 | no | no | — |
| [cometbft/cometbft](https://github.com/cometbft/cometbft) | Informal/Cosmos | application/infra | fintech/crypto | 934 | 2026-11-02 | v2 | `standard(implicit)` | 17 | 0 | yes | no | — |
| [confluentinc/confluent-kafka-go](https://github.com/confluentinc/confluent-kafka-go) | Confluent | library | lib/messaging | 5,175 | 2026-11-01 | — | — | — | 0 | no | no | CLAUDE.md |
| [connectrpc/connect-go](https://github.com/connectrpc/connect-go) | Buf/CNCF | library | rpc | 4,141 | 2026-11-03 | v2 | `all` | 94 | 0 | yes | no | — |
| [containerd/containerd](https://github.com/containerd/containerd) | CNCF | application/infra | infra/runtime | 21,455 | 2026-11-03 | v2 | `standard(implicit)` | 15 | 0 | yes | no | AGENTS.md, CLAUDE.md |
| [coreos/go-oidc](https://github.com/coreos/go-oidc) | CNCF/Red Hat | library | lib/security | 2,503 | 2026-11-03 | — | — | — | 0 | no | no | — |
| [cortexproject/cortex](https://github.com/cortexproject/cortex) | CNCF | application/infra | observability/db | 5,877 | 2026-11-03 | v2 | `standard(implicit)` | 10 | 0 | yes | no | AGENTS.md, CLAUDE.md |
| [cosmos/cosmos-sdk](https://github.com/cosmos/cosmos-sdk) | Interchain/Cosmos | application/infra | fintech/crypto | 7,082 | 2026-11-02 | v2 | `none` | 16 | 0 | yes | yes | AGENTS.md |
| [cosmos/ibc-go](https://github.com/cosmos/ibc-go) | Interchain/Cosmos | application/infra | fintech/crypto | 647 | 2026-11-03 | v2 | `none` | 31 | 0 | yes | no | AGENTS.md |
| [cri-o/cri-o](https://github.com/cri-o/cri-o) | CNCF | application/infra | infra/runtime | 5,687 | 2026-11-03 | v2 | `none` | 76 | 0 | no | yes | AGENTS.md, CLAUDE.md |
| [crossplane/crossplane](https://github.com/crossplane/crossplane) | CNCF | application/infra | iac | 12,222 | 2026-11-03 | v2 | `all` | 90 | 0 | no | no | — |
| [dagger/dagger](https://github.com/dagger/dagger) | Dagger | application/infra | devtools/ci | 16,577 | 2026-11-03 | v2 | `none` | 22 | 0 | no | no | AGENTS.md, `.claude/` |
| [danielgtaylor/huma](https://github.com/danielgtaylor/huma) | community | library | lib/web | 4,512 | 2026-10-28 | v2 | `standard(implicit)` | 14 | 0 | yes | no | — |
| [dapr/dapr](https://github.com/dapr/dapr) | CNCF | application/infra | runtime | 26,170 | 2026-11-03 | v2 | `all` | 63 | 0 | yes | yes | Copilot instructions |
| [DATA-DOG/go-sqlmock](https://github.com/DATA-DOG/go-sqlmock) | community | library | lib/testing | 6,572 | 2026-07-10 | — | — | — | 0 | no | no | — |
| [DataDog/datadog-agent](https://github.com/DataDog/datadog-agent) | Datadog | application/infra | observability | 3,772 | 2026-11-03 | v2 | `none` | 13 | 0 | no | no | AGENTS.md, CLAUDE.md, Cursor rules, `.claude/` |
| [DataDog/datadog-go](https://github.com/DataDog/datadog-go) | Datadog | library | lib/observability | 376 | 2026-10-26 | — | — | — | 0 | yes | no | `.claude/` |
| [DataDog/dd-trace-go](https://github.com/DataDog/dd-trace-go) | Datadog | library | observability | 863 | 2026-11-03 | v2 | `none` | 10 | 3 | yes | yes | AGENTS.md, CLAUDE.md, `.claude/` |
| [decred/dcrd](https://github.com/decred/dcrd) | Decred | application/infra | fintech/crypto | 776 | 2026-10-30 | v2 | `none` | 21 | 0 | no | no | — |
| [derailed/k9s](https://github.com/derailed/k9s) | community | application/infra | cli | 34,917 | 2026-11-03 | v2 | `standard(implicit)` | 28 | 0 | no | no | — |
| [dexidp/dex](https://github.com/dexidp/dex) | CNCF | application/infra | security/identity | 11,228 | 2026-11-03 | v2 | `standard(implicit)` | 14 | 0 | no | no | — |
| [dgraph-io/badger](https://github.com/dgraph-io/badger) | Hypermode | library | db/kv | 15,798 | 2026-10-20 | — | — | — | 0 | no | no | — |
| [dgraph-io/dgraph](https://github.com/dgraph-io/dgraph) | Hypermode | application/infra | db | 21,820 | 2026-11-02 | v2 | `standard(implicit)` | 5 | 0 | no | no | — |
| [dgraph-io/ristretto](https://github.com/dgraph-io/ristretto) | Hypermode | library | lib/cache | 7,005 | 2026-09-21 | v2 | `standard(implicit)` | 5 | 0 | yes | no | — |
| [digitalocean/doctl](https://github.com/digitalocean/doctl) | DigitalOcean | application/infra | cli | 3,455 | 2026-11-03 | — | — | — | 0 | no | no | — |
| [digitalocean/godo](https://github.com/digitalocean/godo) | DigitalOcean | library | sdk | 1,547 | 2026-11-03 | — | — | — | 0 | yes | no | — |
| [docker/buildx](https://github.com/docker/buildx) | Docker | application/infra | infra/runtime | 4,538 | 2026-11-03 | v2 | `none` | 16 | 0 | no | yes | — |
| [docker/cli](https://github.com/docker/cli) | Docker | application/infra | infra/runtime | 6,120 | 2026-11-03 | v2 | `standard(implicit)` | 42 | 0 | no | no | — |
| [docker/compose](https://github.com/docker/compose) | Docker | application/infra | infra/runtime | 38,583 | 2026-11-03 | v2 | `none` | 22 | 0 | no | no | AGENTS.md, CLAUDE.md |
| [dolthub/dolt](https://github.com/dolthub/dolt) | DoltHub | application/infra | db | 24,807 | 2026-11-03 | — | — | — | 0 | yes | no | — |
| [dominikh/go-tools](https://github.com/dominikh/go-tools) | Staticcheck | lint-tool | lint | 6,921 | 2026-10-24 | — | — | — | 0 | no | no | — |
| [dydxprotocol/v4-chain](https://github.com/dydxprotocol/v4-chain) | dYdX | application/infra | fintech/crypto | 351 | 2026-10-29 | v1 | `disable-all(explicit)` | 11 | 0 | no | no | — |
| [elastic/beats](https://github.com/elastic/beats) | Elastic | application/infra | observability | 12,649 | 2026-11-03 | v2 | `none` | 25 | 0 | yes | no | AGENTS.md |
| [elastic/elastic-agent](https://github.com/elastic/elastic-agent) | Elastic | application/infra | observability | 288 | 2026-11-03 | v2 | `none` | 22 | 0 | no | no | AGENTS.md, CLAUDE.md, `.claude/` |
| [encoredev/encore](https://github.com/encoredev/encore) | Encore | application/infra | framework | 12,686 | 2026-11-03 | — | — | — | 0 | no | no | — |
| [ent/ent](https://github.com/ent/ent) | Meta/community | library | orm | 17,220 | 2026-10-14 | v2 | `none` | 16 | 0 | yes | no | — |
| [envoyproxy/gateway](https://github.com/envoyproxy/gateway) | CNCF | application/infra | networking | 3,126 | 2026-11-03 | v2 | `standard(implicit)` | 20 | 0 | no | no | — |
| [ericlagergren/decimal](https://github.com/ericlagergren/decimal) | community | library | lib/money | 581 | 2024-04-11 | — | — | — | 0 | no | no | — |
| [erigontech/erigon](https://github.com/erigontech/erigon) | Erigon | application/infra | fintech/crypto | 3,608 | 2026-11-03 | v2 | `standard(implicit)` | 31 | 0 | yes | no | AGENTS.md, CLAUDE.md, `.claude/` |
| [etcd-io/bbolt](https://github.com/etcd-io/bbolt) | CNCF | library | db/kv | 9,798 | 2026-10-16 | v2 | `none` | 5 | 0 | yes | no | — |
| [etcd-io/etcd](https://github.com/etcd-io/etcd) | CNCF | application/infra | db/kv | 52,442 | 2026-11-03 | v2 | `none` | 16 | 0 | no | yes | — |
| [ethereum-optimism/optimism](https://github.com/ethereum-optimism/optimism) | OP Labs | application/infra | fintech/crypto | 6,489 | 2026-11-03 | v2 | `standard(implicit)` | 14 | 1 | no | no | AGENTS.md, CLAUDE.md, `.claude/` |
| [ethereum/go-ethereum](https://github.com/ethereum/go-ethereum) | Ethereum Foundation | application/infra | fintech/crypto | 51,458 | 2026-11-03 | v2 | `none` | 15 | 0 | no | no | AGENTS.md |
| [expr-lang/expr](https://github.com/expr-lang/expr) | community | library | lib/rules | 8,065 | 2026-07-07 | — | — | — | 0 | yes | no | — |
| [external-secrets/external-secrets](https://github.com/external-secrets/external-secrets) | CNCF | application/infra | security/secrets | 6,934 | 2026-11-03 | v2 | `none` | 27 | 0 | yes | no | AGENTS.md, CLAUDE.md |
| [failsafe-go/failsafe-go](https://github.com/failsafe-go/failsafe-go) | community | library | lib/resilience | 2,259 | 2026-10-01 | — | — | — | 0 | yes | no | — |
| [fatedier/frp](https://github.com/fatedier/frp) | community | application/infra | networking | 110,425 | 2026-11-03 | v2 | `none` | 18 | 0 | no | no | AGENTS.md, CLAUDE.md |
| [fatih/faillint](https://github.com/fatih/faillint) | community | lint-tool | lint | 243 | 2025-03-05 | — | — | — | 1 | yes | no | — |
| [filecoin-project/lotus](https://github.com/filecoin-project/lotus) | Protocol Labs | application/infra | crypto/storage | 2,995 | 2026-11-03 | v2 | `none` | 9 | 0 | no | no | AGENTS.md, CLAUDE.md, Copilot instructions |
| [flashbots/mev-boost](https://github.com/flashbots/mev-boost) | Flashbots | application/infra | fintech/crypto | 1,448 | 2026-06-30 | v2 | `all` | 79 | 0 | yes | no | — |
| [fluxcd/flux2](https://github.com/fluxcd/flux2) | CNCF | application/infra | infra/cd | 8,495 | 2026-11-03 | — | — | — | 0 | no | no | AGENTS.md |
| [flyingmutant/rapid](https://github.com/flyingmutant/rapid) | community | library | lib/testing | 909 | 2026-09-04 | — | — | — | 0 | yes | no | — |
| [form3tech-oss/f1](https://github.com/form3tech-oss/f1) | Form3 | application/infra | fintech/testing | 192 | 2026-10-30 | v2 | `all` | 98 | 0 | yes | no | — |
| [form3tech-oss/go-pact-testing](https://github.com/form3tech-oss/go-pact-testing) | Form3 | library | fintech/testing | 6 | 2026-04-17 | v1 | `enable-all` | 90 | 0 | no | no | — |
| [formancehq/ledger](https://github.com/formancehq/ledger) | Formance | application/infra | fintech/ledger | 1,466 | 2026-11-03 | v2 | `none` | 64 | 0 | yes | no | AGENTS.md, CLAUDE.md, `.claude/` |
| [formancehq/stack](https://github.com/formancehq/stack) | Formance | application/infra | fintech/ledger | 533 | 2026-11-03 | v1 | `disable-all(explicit)` | 2 | 0 | no | no | — |
| [frankban/quicktest](https://github.com/frankban/quicktest) | community | library | lib/testing | 527 | 2026-11-03 | — | — | — | 0 | yes | no | — |
| [fsnotify/fsnotify](https://github.com/fsnotify/fsnotify) | community | library | lib/fs | 10,808 | 2026-05-11 | — | — | — | 0 | yes | no | — |
| [fxamacker/cbor](https://github.com/fxamacker/cbor) | community | library | lib/encoding | 1,102 | 2026-11-03 | v2 | `none` | 28 | 0 | yes | yes | — |
| [gardener/gardener](https://github.com/gardener/gardener) | SAP | application/infra | infra/k8s | 3,480 | 2026-11-03 | — | — | — | 1 | yes | no | — |
| [georgysavva/scany](https://github.com/georgysavva/scany) | community | library | lib/db | 1,526 | 2025-03-19 | v1 | `disable-all(explicit)` | 32 | 0 | yes | no | — |
| [getkin/kin-openapi](https://github.com/getkin/kin-openapi) | community | library | lib/api | 3,319 | 2026-11-02 | — | — | — | 0 | yes | no | — |
| [getsentry/sentry-go](https://github.com/getsentry/sentry-go) | Sentry | library | lib/observability | 1,109 | 2026-11-01 | v2 | `none` | 21 | 0 | yes | yes | AGENTS.md, CLAUDE.md, Cursor rules, `.claude/` |
| [gin-gonic/gin](https://github.com/gin-gonic/gin) | community | library | web | 89,475 | 2026-10-10 | v2 | `standard(implicit)` | 20 | 0 | yes | no | — |
| [github/gh-ost](https://github.com/github/gh-ost) | GitHub | application/infra | db/tooling | 13,623 | 2026-10-26 | v2 | `standard(implicit)` | 22 | 0 | no | no | — |
| [gitlab-org/cli](https://gitlab.com/gitlab-org/cli) | GitLab | application/infra | cli | 1,112 | 2026-11-03 | v2 | `none` | 38 | 0 | yes | no | AGENTS.md, CLAUDE.md |
| [gitlab-org/gitaly](https://gitlab.com/gitlab-org/gitaly) | GitLab | application/infra | devtools/git-storage | 440 | 2026-11-03 | v2 | `none` | 27 | 5 | yes | no | AGENTS.md, CLAUDE.md |
| [gitlab-org/gitlab-runner](https://gitlab.com/gitlab-org/gitlab-runner) | GitLab | application/infra | devtools/ci | 2,585 | 2026-11-03 | v2 | `none` | 21 | 0 | no | no | AGENTS.md |
| [gitleaks/gitleaks](https://github.com/gitleaks/gitleaks) | community | application/infra | security | 30,639 | 2026-10-28 | v2 | `none` | 7 | 0 | no | no | — |
| [gkampitakis/go-snaps](https://github.com/gkampitakis/go-snaps) | community | library | lib/testing | 270 | 2026-10-27 | v2 | `standard(implicit)` | 8 | 0 | yes | no | — |
| [go-chi/chi](https://github.com/go-chi/chi) | community | library | web | 23,046 | 2026-10-18 | — | — | — | 0 | yes | no | — |
| [go-co-op/gocron](https://github.com/go-co-op/gocron) | community | library | lib/jobs | 7,187 | 2026-10-26 | v2 | `standard(implicit)` | 12 | 0 | yes | no | Copilot instructions |
| [go-git/go-git](https://github.com/go-git/go-git) | community | library | lib/vcs | 7,842 | 2026-11-03 | v2 | `none` | 14 | 0 | yes | no | AGENTS.md, Copilot instructions |
| [go-gitea/gitea](https://github.com/go-gitea/gitea) | community | application/infra | devtools | 58,854 | 2026-11-03 | v2 | `none` | 27 | 0 | yes | yes | AGENTS.md |
| [go-gorm/gen](https://github.com/go-gorm/gen) | community | library | lib/db | 2,561 | 2026-10-21 | v2 | `standard(implicit)` | 8 | 0 | yes | no | AGENTS.md |
| [go-gorm/gorm](https://github.com/go-gorm/gorm) | community | library | orm | 39,985 | 2026-10-24 | v2 | `standard` | 13 | 0 | no | no | — |
| [go-json-experiment/json](https://github.com/go-json-experiment/json) | Go team members | library | lib/encoding | 543 | 2026-08-20 | — | — | — | 0 | no | no | — |
| [go-kit/kit](https://github.com/go-kit/kit) | community | library | framework | 27,407 | 2024-07-19 | — | — | — | 0 | yes | no | — |
| [go-kratos/kratos](https://github.com/go-kratos/kratos) | Bilibili | library | framework | 26,009 | 2026-11-01 | v2 | `none` | 18 | 0 | no | no | — |
| [go-logr/logr](https://github.com/go-logr/logr) | community | library | lib/logging | 1,408 | 2026-10-25 | v2 | `none` | 15 | 0 | yes | no | — |
| [go-playground/validator](https://github.com/go-playground/validator) | community | library | lib/validation | 20,215 | 2026-11-02 | v2 | `all` | 62 | 0 | yes | no | CLAUDE.md |
| [go-redsync/redsync](https://github.com/go-redsync/redsync) | community | library | lib/concurrency | 4,058 | 2026-10-25 | — | — | — | 0 | yes | no | — |
| [go-resty/resty](https://github.com/go-resty/resty) | community | library | lib/http | 11,824 | 2026-10-19 | — | — | — | 0 | yes | no | — |
| [go-sql-driver/mysql](https://github.com/go-sql-driver/mysql) | community | library | lib/db/driver | 15,276 | 2026-10-30 | — | — | — | 0 | yes | no | — |
| [go-viper/mapstructure](https://github.com/go-viper/mapstructure) | community | library | lib/encoding | 486 | 2026-05-04 | v2 | `standard(implicit)` | 3 | 0 | yes | no | — |
| [goccy/go-json](https://github.com/goccy/go-json) | community | library | lib/encoding | 3,765 | 2026-11-03 | v2 | `all` | 67 | 0 | yes | no | — |
| [goccy/go-yaml](https://github.com/goccy/go-yaml) | community | library | lib/encoding | 2,243 | 2026-04-11 | v2 | `none` | 7 | 0 | yes | no | — |
| [gofiber/fiber](https://github.com/gofiber/fiber) | community | library | web | 40,242 | 2026-11-03 | v2 | `standard(implicit)` | 65 | 0 | yes | yes | AGENTS.md, Copilot instructions |
| [gofrs/uuid](https://github.com/gofrs/uuid) | community | library | lib/ids | 1,808 | 2026-11-02 | — | — | — | 0 | yes | no | — |
| [gogf/gf](https://github.com/gogf/gf) | community | library | framework | 13,295 | 2026-10-30 | v2 | `none` | 12 | 0 | no | no | AGENTS.md |
| [gohugoio/hugo](https://github.com/gohugoio/hugo) | community | application/infra | web | 90,345 | 2026-11-03 | — | — | — | 0 | yes | no | AGENTS.md, CLAUDE.md |
| [gojek/courier-go](https://github.com/gojek/courier-go) | Gojek | library | messaging | 52 | 2026-10-27 | v1 | `disable-all(explicit)` | 20 | 0 | yes | no | — |
| [gojek/heimdall](https://github.com/gojek/heimdall) | Gojek | library | library | 2,775 | 2026-07-01 | v2 | `none` | 6 | 0 | yes | no | — |
| [golang-jwt/jwt](https://github.com/golang-jwt/jwt) | community | library | lib/security | 9,260 | 2026-11-03 | — | — | — | 0 | yes | no | AGENTS.md |
| [golang-migrate/migrate](https://github.com/golang-migrate/migrate) | community | library | lib/db | 19,004 | 2026-09-09 | v2 | `standard(implicit)` | 12 | 0 | yes | no | — |
| [golang/crypto](https://github.com/golang/crypto) | Google (Go team) | library | lib/security | 3,353 | 2026-11-03 | — | — | — | 0 | no | no | — |
| [golang/exp](https://github.com/golang/exp) | Google (Go team) | library | lib/misc | 866 | 2026-10-14 | — | — | — | 0 | no | no | — |
| [golang/go](https://github.com/golang/go) | Google (Go team) | application/infra | language/toolchain | 139,554 | 2026-11-03 | — | — | — | 0 | no | no | AGENTS.md |
| [golang/mock](https://github.com/golang/mock) (archived) | Google | library | lib/testing | 9,318 | 2024-01-08 | — | — | — | 0 | no | no | — |
| [golang/net](https://github.com/golang/net) | Google (Go team) | library | lib/net | 3,043 | 2026-10-27 | — | — | — | 0 | no | no | — |
| [golang/oauth2](https://github.com/golang/oauth2) | Google (Go team) | library | lib/security | 5,906 | 2026-09-08 | — | — | — | 0 | no | no | — |
| [golang/sync](https://github.com/golang/sync) | Google (Go team) | library | lib/concurrency | 936 | 2026-10-15 | — | — | — | 0 | no | no | — |
| [golang/time](https://github.com/golang/time) | Google (Go team) | library | lib/concurrency | 427 | 2026-09-08 | — | — | — | 0 | no | no | — |
| [golang/tools](https://github.com/golang/tools) | Google (Go team) | application/infra | language/toolchain | 8,014 | 2026-11-03 | — | — | — | 0 | no | no | — |
| [golang/vuln](https://github.com/golang/vuln) | Google (Go team) | application/infra | security | 534 | 2026-10-11 | — | — | — | 0 | no | no | — |
| [golangci/golangci-lint](https://github.com/golangci/golangci-lint) | golangci | lint-tool | lint | 19,496 | 2026-11-03 | v2 | `none` | 32 | 0 | yes | no | — |
| [google/cel-go](https://github.com/google/cel-go) | Google | library | lib/rules | 5 | 2026-09-10 | — | — | — | 0 | no | no | — |
| [google/exposure-notifications-server](https://github.com/google/exposure-notifications-server) (archived) | Google | application/infra | backend | 2,585 | 2023-06-29 | v1 | `v1-default+enable` | 25 | 0 | yes | no | — |
| [google/go-cmp](https://github.com/google/go-cmp) | Google | library | lib/testing | 4,683 | 2026-10-29 | — | — | — | 0 | yes | no | — |
| [google/go-containerregistry](https://github.com/google/go-containerregistry) | Google | application/infra | infra | 4,107 | 2026-10-28 | v2 | `standard(implicit)` | 16 | 0 | yes | no | — |
| [google/go-github](https://github.com/google/go-github) | Google | library | sdk | 11,335 | 2026-10-31 | v2 | `none` | 32 | 5 | yes | no | AGENTS.md |
| [google/gvisor](https://github.com/google/gvisor) | Google | application/infra | infra/sandbox | 19,863 | 2026-11-03 | — | — | — | 6 | no | no | AGENTS.md |
| [google/osv-scanner](https://github.com/google/osv-scanner) | Google | application/infra | security | 11,382 | 2026-11-03 | v2 | `all` | 88 | 0 | no | no | AGENTS.md |
| [google/syzkaller](https://github.com/google/syzkaller) | Google | application/infra | testing/fuzzing | 6,387 | 2026-11-03 | v2 | `standard(implicit)` | 21 | 1 | yes | no | — |
| [google/trillian](https://github.com/google/trillian) | Google | application/infra | crypto/ledger | 3,761 | 2026-11-02 | v2 | `standard(implicit)` | 5 | 0 | no | yes | — |
| [google/uuid](https://github.com/google/uuid) | Google | library | lib/ids | 6,151 | 2024-11-14 | — | — | — | 0 | no | no | — |
| [google/wire](https://github.com/google/wire) (archived) | Google | library | lib/di | 14,377 | 2025-08-22 | — | — | — | 0 | no | no | — |
| [googleapis/google-cloud-go](https://github.com/googleapis/google-cloud-go) | Google | library | sdk | 4,550 | 2026-11-03 | — | — | — | 0 | no | no | AGENTS.md, Copilot instructions |
| [GoogleCloudPlatform/golang-samples](https://github.com/GoogleCloudPlatform/golang-samples) | Google | application/infra | samples | 4,666 | 2026-11-03 | — | — | — | 0 | no | no | — |
| [gorilla/mux](https://github.com/gorilla/mux) | community | library | lib/web | 21,833 | 2024-08-15 | — | — | — | 0 | yes | yes | — |
| [gorilla/websocket](https://github.com/gorilla/websocket) | community | library | lib/web | 24,885 | 2025-03-19 | — | — | — | 0 | no | no | — |
| [gostaticanalysis/nilerr](https://github.com/gostaticanalysis/nilerr) | gostaticanalysis | lint-tool | lint | 65 | 2025-09-28 | — | — | — | 0 | no | no | — |
| [gostaticanalysis/sqlrows](https://github.com/gostaticanalysis/sqlrows) | gostaticanalysis | lint-tool | lint | 91 | 2023-11-16 | v1 | `enable-all` | 108 | 1 | no | no | — |
| [gotestyourself/gotest.tools](https://github.com/gotestyourself/gotest.tools) | community | library | lib/testing | 576 | 2026-09-14 | v1 | `disable-all(explicit)` | 25 | 0 | no | no | — |
| [govalues/decimal](https://github.com/govalues/decimal) | community | library | lib/money | 251 | 2025-01-18 | v1 | `v1-default+enable` | 10 | 0 | yes | no | — |
| [grab/async](https://github.com/grab/async) | Grab | library | library | 30 | 2023-05-16 | — | — | — | 0 | no | no | — |
| [grab/talaria](https://github.com/grab/talaria) | Grab | application/infra | db | 126 | 2023-06-12 | — | — | — | 0 | no | no | — |
| [grafana/alloy](https://github.com/grafana/alloy) | Grafana Labs | application/infra | observability | 3,668 | 2026-11-03 | v2 | `standard(implicit)` | 14 | 0 | yes | yes | AGENTS.md, CLAUDE.md, Cursor rules, Copilot instructions |
| [grafana/dskit](https://github.com/grafana/dskit) | Grafana Labs | library | library | 588 | 2026-11-03 | v2 | `standard(implicit)` | 10 | 0 | yes | no | AGENTS.md, CLAUDE.md |
| [grafana/grafana](https://github.com/grafana/grafana) | Grafana Labs | application/infra | observability | 77,662 | 2026-11-03 | v2 | `none` | 20 | 0 | yes | yes | AGENTS.md, CLAUDE.md, `.claude/` |
| [grafana/k6](https://github.com/grafana/k6) | Grafana Labs | application/infra | testing | 32,115 | 2026-11-03 | — | — | — | 0 | yes | no | AGENTS.md, CLAUDE.md |
| [grafana/loki](https://github.com/grafana/loki) | Grafana Labs | application/infra | observability/db | 29,119 | 2026-11-03 | v2 | `standard(implicit)` | 12 | 0 | yes | yes | AGENTS.md, CLAUDE.md, `.claude/` |
| [grafana/mimir](https://github.com/grafana/mimir) | Grafana Labs | application/infra | observability/db | 5,272 | 2026-11-03 | v2 | `standard(implicit)` | 13 | 0 | yes | no | AGENTS.md, CLAUDE.md, `.claude/` |
| [grafana/pyroscope](https://github.com/grafana/pyroscope) | Grafana Labs | application/infra | observability | 11,710 | 2026-11-03 | v2 | `standard(implicit)` | 11 | 0 | yes | no | AGENTS.md, CLAUDE.md, Cursor rules, `.claude/` |
| [grafana/tempo](https://github.com/grafana/tempo) | Grafana Labs | application/infra | observability/db | 5,553 | 2026-11-03 | v2 | `standard(implicit)` | 14 | 0 | yes | yes | AGENTS.md, Copilot instructions, `.claude/` |
| [gravitational/teleport](https://github.com/gravitational/teleport) | Teleport | application/infra | security | 21,067 | 2026-10-20 | v2 | `none` | 16 | 0 | yes | no | AGENTS.md, CLAUDE.md, `.claude/` |
| [grpc-ecosystem/go-grpc-middleware](https://github.com/grpc-ecosystem/go-grpc-middleware) | CNCF | library | lib/rpc | 6,760 | 2026-10-06 | v2 | `standard(implicit)` | 14 | 0 | no | no | — |
| [grpc-ecosystem/grpc-gateway](https://github.com/grpc-ecosystem/grpc-gateway) | CNCF | library | lib/rpc | 20,009 | 2026-11-03 | — | — | — | 0 | yes | no | — |
| [grpc/grpc-go](https://github.com/grpc/grpc-go) | Google/CNCF | library | rpc | 23,103 | 2026-11-03 | — | — | — | 0 | yes | yes | — |
| [gruntwork-io/terragrunt](https://github.com/gruntwork-io/terragrunt) | Gruntwork | application/infra | iac | 9,910 | 2026-11-03 | v2 | `standard(implicit)` | 59 | 0 | yes | no | — |
| [harness/harness](https://github.com/harness/harness) | Harness | application/infra | devtools/ci | 38,807 | 2026-11-03 | v2 | `none` | 46 | 0 | no | yes | — |
| [hashicorp/boundary](https://github.com/hashicorp/boundary) (archived) | HashiCorp | application/infra | security | 4,065 | 2026-10-09 | v2 | `none` | 4 | 0 | yes | no | — |
| [hashicorp/consul](https://github.com/hashicorp/consul) | HashiCorp | application/infra | infra | 30,100 | 2026-11-03 | v2 | `none` | 8 | 0 | yes | no | — |
| [hashicorp/go-hclog](https://github.com/hashicorp/go-hclog) | HashiCorp | library | lib/logging | 349 | 2026-10-15 | v2 | `standard(implicit)` | 6 | 0 | yes | no | — |
| [hashicorp/go-multierror](https://github.com/hashicorp/go-multierror) | HashiCorp | library | lib/errors | 2,590 | 2026-10-14 | — | — | — | 0 | yes | no | — |
| [hashicorp/go-plugin](https://github.com/hashicorp/go-plugin) | HashiCorp | library | lib/plugins | 6,116 | 2026-11-02 | — | — | — | 0 | yes | no | — |
| [hashicorp/go-retryablehttp](https://github.com/hashicorp/go-retryablehttp) | HashiCorp | library | lib/http | 2,358 | 2026-05-11 | v2 | `none` | 3 | 0 | yes | no | — |
| [hashicorp/golang-lru](https://github.com/hashicorp/golang-lru) | HashiCorp | library | lib/cache | 5,133 | 2026-10-26 | v2 | `none` | 14 | 0 | yes | no | — |
| [hashicorp/hcl](https://github.com/hashicorp/hcl) | HashiCorp | library | lib/config | 5,831 | 2026-11-02 | v2 | `standard(implicit)` | 5 | 0 | yes | no | — |
| [hashicorp/nomad](https://github.com/hashicorp/nomad) | HashiCorp | application/infra | infra/scheduler | 17,071 | 2026-11-03 | v2 | `none` | 15 | 0 | yes | no | — |
| [hashicorp/packer](https://github.com/hashicorp/packer) | HashiCorp | application/infra | iac | 15,821 | 2026-11-03 | v2 | `standard(implicit)` | 6 | 0 | yes | no | AGENTS.md |
| [hashicorp/raft](https://github.com/hashicorp/raft) | HashiCorp | library | lib/consensus | 9,162 | 2026-10-18 | v1 | `disable-all(explicit)` | 2 | 0 | yes | no | — |
| [hashicorp/terraform](https://github.com/hashicorp/terraform) | HashiCorp | application/infra | iac | 50,119 | 2026-11-03 | — | — | — | 1 | yes | no | — |
| [hashicorp/terraform-provider-aws](https://github.com/hashicorp/terraform-provider-aws) | HashiCorp | application/infra | iac | 11,129 | 2026-11-03 | v2 | `none` | 43 | 9 | no | no | AGENTS.md, Copilot instructions |
| [hashicorp/vault](https://github.com/hashicorp/vault) | HashiCorp | application/infra | security/secrets | 36,460 | 2026-11-03 | v2 | `standard(implicit)` | 6 | 3 | yes | no | Copilot instructions |
| [hatchet-dev/hatchet](https://github.com/hatchet-dev/hatchet) | Hatchet | application/infra | workflow | 8,220 | 2026-11-03 | v2 | `none` | 11 | 0 | yes | yes | AGENTS.md, CLAUDE.md, Cursor rules, Copilot instructions, `.claude/` |
| [helm/helm](https://github.com/helm/helm) | CNCF | application/infra | infra/k8s | 30,391 | 2026-11-03 | v2 | `none` | 26 | 0 | yes | yes | AGENTS.md |
| [heroiclabs/nakama](https://github.com/heroiclabs/nakama) | Heroic Labs | application/infra | gamebackend | 13,670 | 2026-11-03 | v2 | `standard(implicit)` | 5 | 0 | no | no | — |
| [hibiken/asynq](https://github.com/hibiken/asynq) | community | library | jobs | 13,808 | 2026-10-19 | — | — | — | 0 | yes | no | — |
| [holiman/uint256](https://github.com/holiman/uint256) | community | library | lib/money | 384 | 2026-10-18 | — | — | — | 0 | no | no | — |
| [hyperledger/fabric](https://github.com/hyperledger/fabric) | LF Decentralized Trust | application/infra | fintech/blockchain | 16,762 | 2026-11-03 | v2 | `none` | 35 | 0 | no | no | — |
| [IBM/sarama](https://github.com/IBM/sarama) | IBM | library | messaging | 12,523 | 2026-11-03 | v2 | `none` | 18 | 0 | yes | no | — |
| [influxdata/influxdb](https://github.com/influxdata/influxdb) | InfluxData | application/infra | db | 31,797 | 2026-11-03 | — | — | — | 0 | no | no | `.claude/` |
| [influxdata/telegraf](https://github.com/influxdata/telegraf) | InfluxData | application/infra | observability | 17,895 | 2026-11-03 | v2 | `none` | 36 | 0 | yes | yes | — |
| [infracost/infracost](https://github.com/infracost/infracost) | Infracost | application/infra | iac/finops | 12,606 | 2026-11-03 | v2 | `none` | 10 | 0 | no | no | AGENTS.md, CLAUDE.md |
| [ipfs/kubo](https://github.com/ipfs/kubo) | Protocol Labs | application/infra | storage | 17,166 | 2026-11-01 | v1 | `v1-default+enable` | 5 | 0 | no | no | AGENTS.md |
| [istio/common-files](https://github.com/istio/common-files) | CNCF | application/infra | infra/mesh | 14 | 2026-10-22 | v2 | `none` | 14 | 0 | no | no | — |
| [istio/istio](https://github.com/istio/istio) | CNCF | application/infra | infra/mesh | 38,486 | 2026-11-03 | v2 | `none` | 14 | 0 | yes | no | Copilot instructions |
| [jackc/pgx](https://github.com/jackc/pgx) | community | library | db/driver | 14,375 | 2026-10-31 | v2 | `none` | 4 | 0 | yes | no | CLAUDE.md |
| [jaegertracing/jaeger](https://github.com/jaegertracing/jaeger) | CNCF | application/infra | observability | 23,366 | 2026-11-03 | v2 | `standard(implicit)` | 27 | 0 | yes | yes | AGENTS.md, CLAUDE.md, Copilot instructions |
| [jesseduffield/lazygit](https://github.com/jesseduffield/lazygit) | community | application/infra | cli | 83,631 | 2026-11-03 | v2 | `standard(implicit)` | 19 | 0 | no | no | AGENTS.md, CLAUDE.md |
| [jmoiron/sqlx](https://github.com/jmoiron/sqlx) | community | library | lib/db | 17,742 | 2024-08-15 | — | — | — | 0 | yes | yes | — |
| [joho/godotenv](https://github.com/joho/godotenv) | community | library | lib/config | 10,678 | 2026-08-04 | — | — | — | 0 | no | no | — |
| [juicedata/juicefs](https://github.com/juicedata/juicefs) | Juicedata | application/infra | storage | 14,628 | 2026-11-03 | v2 | `standard(implicit)` | 4 | 0 | no | no | AGENTS.md, CLAUDE.md |
| [juju/juju](https://github.com/juju/juju) | Canonical | application/infra | infra | 2,681 | 2026-11-03 | v2 | `none` | 11 | 0 | yes | yes | AGENTS.md, Copilot instructions |
| [junegunn/fzf](https://github.com/junegunn/fzf) | community | application/infra | cli | 83,986 | 2026-11-03 | — | — | — | 0 | no | no | — |
| [karmada-io/karmada](https://github.com/karmada-io/karmada) | Huawei/CNCF | application/infra | infra/k8s | 5,754 | 2026-11-03 | v2 | `standard(implicit)` | 12 | 0 | no | no | `.claude/` |
| [kedacore/keda](https://github.com/kedacore/keda) | CNCF | application/infra | infra/k8s | 10,692 | 2026-11-03 | v2 | `none` | 19 | 0 | yes | no | AGENTS.md |
| [kelseyhightower/envconfig](https://github.com/kelseyhightower/envconfig) | community | library | lib/config | 5,472 | 2025-06-28 | — | — | — | 0 | no | no | — |
| [klauspost/compress](https://github.com/klauspost/compress) | community | library | lib/compression | 5,710 | 2026-11-03 | — | — | — | 0 | yes | no | AGENTS.md |
| [knadh/koanf](https://github.com/knadh/koanf) | Zerodha (knadh) | library | lib/config | 4,230 | 2026-11-02 | — | — | — | 0 | yes | no | — |
| [knadh/listmonk](https://github.com/knadh/listmonk) | Zerodha (knadh) | application/infra | email | 24,134 | 2026-11-03 | — | — | — | 0 | no | no | — |
| [knative/serving](https://github.com/knative/serving) | CNCF | application/infra | infra/serverless | 6,117 | 2026-11-02 | v2 | `standard(implicit)` | 40 | 0 | no | no | — |
| [Kong/go-kong](https://github.com/Kong/go-kong) | Kong | library | sdk | 101 | 2026-10-16 | v2 | `standard(implicit)` | 29 | 0 | yes | no | — |
| [Kong/kubernetes-ingress-controller](https://github.com/Kong/kubernetes-ingress-controller) | Kong | application/infra | networking | 2,414 | 2026-11-03 | v2 | `standard(implicit)` | 33 | 0 | yes | no | — |
| [kubernetes-sigs/cluster-api](https://github.com/kubernetes-sigs/cluster-api) | CNCF | application/infra | infra/k8s | 4,346 | 2026-11-03 | v2 | `none` | 41 | 0 | yes | yes | — |
| [kubernetes-sigs/controller-runtime](https://github.com/kubernetes-sigs/controller-runtime) | CNCF | application/infra | infra/k8s | 2,983 | 2026-11-03 | v2 | `none` | 39 | 0 | no | no | — |
| [kubernetes-sigs/karpenter](https://github.com/kubernetes-sigs/karpenter) | CNCF/AWS | application/infra | infra/k8s | 2,264 | 2026-11-03 | v2 | `standard(implicit)` | 21 | 0 | yes | yes | AGENTS.md, CLAUDE.md |
| [kubernetes-sigs/kube-api-linter](https://github.com/kubernetes-sigs/kube-api-linter) | CNCF | lint-tool | lint | 141 | 2026-10-30 | v2 | `none` | 49 | 27 | no | no | — |
| [kubernetes-sigs/kubebuilder](https://github.com/kubernetes-sigs/kubebuilder) | CNCF | application/infra | infra/k8s | 9,360 | 2026-11-03 | v2 | `none` | 26 | 0 | yes | yes | AGENTS.md, Copilot instructions |
| [kubernetes/kubernetes](https://github.com/kubernetes/kubernetes) | CNCF | application/infra | infra/orchestration | 128,638 | 2026-11-03 | v2 | `none` | 14 | 3 | no | no | AGENTS.md |
| [kubevirt/kubevirt](https://github.com/kubevirt/kubevirt) | CNCF | application/infra | infra/virt | 7,161 | 2026-11-03 | v2 | `none` | 27 | 1 | yes | no | — |
| [kyverno/kyverno](https://github.com/kyverno/kyverno) | CNCF | application/infra | security/policy | 8,315 | 2026-11-03 | v2 | `standard(implicit)` | 31 | 0 | yes | no | AGENTS.md, CLAUDE.md, Copilot instructions, `.claude/` |
| [labstack/echo](https://github.com/labstack/echo) | community | library | web | 32,787 | 2026-10-30 | v2 | `standard(implicit)` | 5 | 0 | yes | yes | CLAUDE.md |
| [LerianStudio/midaz](https://github.com/LerianStudio/midaz) | Lerian | application/infra | fintech/ledger | — | — | — | — | — | — | — | — | not readable (404) |
| [lestrrat-go/jwx](https://github.com/lestrrat-go/jwx) | community | library | lib/security | 2,444 | 2026-11-03 | v2 | `all` | 74 | 0 | no | no | AGENTS.md, CLAUDE.md, `.claude/` |
| [lib/pq](https://github.com/lib/pq) | community | library | lib/db/driver | 9,971 | 2026-08-20 | — | — | — | 0 | yes | no | — |
| [lightninglabs/loop](https://github.com/lightninglabs/loop) | Lightning Labs | application/infra | fintech/bitcoin | 594 | 2026-11-03 | v2 | `all` | 67 | 0 | yes | no | AGENTS.md |
| [lightninglabs/taproot-assets](https://github.com/lightninglabs/taproot-assets) | Lightning Labs | application/infra | fintech/bitcoin | 529 | 2026-11-03 | v2 | `standard(implicit)` | 27 | 0 | yes | no | CLAUDE.md |
| [lightningnetwork/lnd](https://github.com/lightningnetwork/lnd) | Lightning Labs | application/infra | fintech/bitcoin | 8,209 | 2026-11-03 | v2 | `all` | 70 | 2 | yes | yes | `.claude/` |
| [linkerd/linkerd2](https://github.com/linkerd/linkerd2) | CNCF | application/infra | infra/mesh | 11,522 | 2026-11-03 | v1 | `v1-default+enable` | 14 | 0 | yes | no | — |
| [lmittmann/tint](https://github.com/lmittmann/tint) | community | library | lib/logging | 1,369 | 2026-10-02 | — | — | — | 0 | yes | no | — |
| [lyft/clutch](https://github.com/lyft/clutch) (archived) | Lyft | application/infra | devtools | 1,768 | 2026-02-13 | v1 | `disable-all(explicit)` | 9 | 0 | yes | no | — |
| [m3db/m3](https://github.com/m3db/m3) | Uber | application/infra | db/metrics | 4,909 | 2026-10-20 | v2 | `standard(implicit)` | 49 | 0 | no | no | — |
| [Masterminds/semver](https://github.com/Masterminds/semver) | community | library | lib/misc | 1,443 | 2026-08-14 | v2 | `none` | 12 | 0 | no | no | — |
| [Masterminds/squirrel](https://github.com/Masterminds/squirrel) | community | library | lib/db | 7,985 | 2024-04-24 | — | — | — | 0 | no | no | — |
| [matryer/moq](https://github.com/matryer/moq) | community | library | lib/testing | 2,206 | 2026-10-14 | — | — | — | 0 | no | no | — |
| [mattermost/mattermost](https://github.com/mattermost/mattermost) | Mattermost | application/infra | collaboration | 39,513 | 2026-11-03 | v2 | `all` | 39 | 26 | yes | no | AGENTS.md, CLAUDE.md |
| [mattermost/mattermost-govet](https://github.com/mattermost/mattermost-govet) | Mattermost | lint-tool | lint | 16 | 2026-04-01 | v2 | `standard(implicit)` | 5 | 21 | no | no | — |
| [mattn/go-sqlite3](https://github.com/mattn/go-sqlite3) | community | library | lib/db/driver | 9,267 | 2026-09-28 | — | — | — | 0 | yes | no | — |
| [maypok86/otter](https://github.com/maypok86/otter) | community | library | lib/cache | 2,708 | 2026-10-28 | v2 | `standard(implicit)` | 35 | 0 | no | no | AGENTS.md, CLAUDE.md, `.claude/` |
| [mercadolibre/golang-restclient](https://github.com/mercadolibre/golang-restclient) | Mercado Libre | library | fintech/sdk | 154 | 2022-05-24 | — | — | — | 0 | no | no | — |
| [mercari/go-circuitbreaker](https://github.com/mercari/go-circuitbreaker) | Mercari | library | library | 384 | 2022-12-14 | — | — | — | 0 | yes | no | — |
| [microsoft/typescript-go](https://github.com/microsoft/typescript-go) (archived) | Microsoft | application/infra | language/toolchain | 26,103 | 2026-08-31 | v2 | `none` | 37 | 7 | no | no | Copilot instructions |
| [milvus-io/milvus](https://github.com/milvus-io/milvus) | Zilliz/LF | application/infra | db/vector | 46,573 | 2026-11-03 | v2 | `none` | 14 | 0 | no | no | AGENTS.md, CLAUDE.md |
| [minio/minio](https://github.com/minio/minio) (archived) | MinIO | application/infra | storage | 61,281 | 2026-04-24 | v2 | `none` | 13 | 0 | yes | yes | — |
| [minio/minio-go](https://github.com/minio/minio-go) | MinIO | library | lib/storage | 3,011 | 2026-11-02 | v2 | `standard(implicit)` | 13 | 0 | yes | yes | AGENTS.md, CLAUDE.md |
| [mitchellh/mapstructure](https://github.com/mitchellh/mapstructure) (archived) | community | library | lib/encoding | 8,009 | 2024-06-25 | — | — | — | 0 | no | no | — |
| [moby/buildkit](https://github.com/moby/buildkit) | Docker | application/infra | infra/runtime | 10,357 | 2026-11-03 | v2 | `none` | 23 | 0 | yes | yes | — |
| [moby/moby](https://github.com/moby/moby) | Docker | application/infra | infra/runtime | 72,242 | 2026-11-03 | v2 | `standard(implicit)` | 36 | 0 | no | yes | AGENTS.md, CLAUDE.md, Copilot instructions |
| [mongodb/mongo-go-driver](https://github.com/mongodb/mongo-go-driver) | MongoDB | library | db/driver | 8,542 | 2026-11-03 | v2 | `none` | 14 | 0 | yes | yes | AGENTS.md, CLAUDE.md, `.claude/` |
| [monzo/slog](https://github.com/monzo/slog) | Monzo | library | fintech/logging | 50 | 2026-07-10 | — | — | — | 0 | no | no | — |
| [monzo/terrors](https://github.com/monzo/terrors) | Monzo | library | fintech/errors | 89 | 2026-08-13 | — | — | — | 0 | yes | no | — |
| [monzo/typhon](https://github.com/monzo/typhon) | Monzo | library | fintech/rpc | 787 | 2026-08-12 | — | — | — | 0 | yes | no | — |
| [moov-io/ach](https://github.com/moov-io/ach) | Moov | application/infra | fintech/payments | 570 | 2026-11-03 | — | — | — | 0 | no | no | AGENTS.md |
| [moov-io/fed](https://github.com/moov-io/fed) | Moov | application/infra | fintech/payments | 130 | 2026-11-03 | — | — | — | 0 | no | no | AGENTS.md |
| [moov-io/infra](https://github.com/moov-io/infra) | Moov | application/infra | fintech/tooling | 25 | 2026-10-21 | — | — | — | 0 | no | no | AGENTS.md |
| [moov-io/iso8583](https://github.com/moov-io/iso8583) | Moov | application/infra | fintech/payments | 536 | 2026-11-03 | — | — | — | 0 | no | no | AGENTS.md |
| [moov-io/watchman](https://github.com/moov-io/watchman) | Moov | application/infra | fintech/compliance | 517 | 2026-11-03 | — | — | — | 0 | no | no | AGENTS.md |
| [moov-io/wire](https://github.com/moov-io/wire) (archived) | Moov | application/infra | fintech/payments | 99 | 2026-08-26 | — | — | — | 0 | no | no | — |
| [mosn/mosn](https://github.com/mosn/mosn) | Ant Group | application/infra | networking | 4,507 | 2026-07-14 | — | — | — | 0 | no | no | — |
| [nats-io/nats-server](https://github.com/nats-io/nats-server) | Synadia/CNCF | application/infra | messaging | 20,993 | 2026-11-03 | v2 | `none` | 6 | 0 | yes | yes | AGENTS.md |
| [nats-io/nats.go](https://github.com/nats-io/nats.go) | Synadia/CNCF | library | messaging | 6,797 | 2026-11-03 | v2 | `standard(implicit)` | 5 | 0 | yes | no | CLAUDE.md |
| [ncruces/go-sqlite3](https://github.com/ncruces/go-sqlite3) | community | library | lib/db/driver | 1,132 | 2026-11-03 | — | — | — | 0 | no | no | — |
| [nektos/act](https://github.com/nektos/act) | community | application/infra | devtools/ci | 72,527 | 2026-11-03 | v2 | `standard(implicit)` | 20 | 0 | no | yes | AGENTS.md |
| [nsqio/nsq](https://github.com/nsqio/nsq) | community | application/infra | messaging | 25,774 | 2026-08-11 | — | — | — | 0 | no | no | — |
| [oapi-codegen/oapi-codegen](https://github.com/oapi-codegen/oapi-codegen) | community | library | lib/api | 8,640 | 2026-11-03 | — | — | — | 0 | no | yes | — |
| [OffchainLabs/nitro](https://github.com/OffchainLabs/nitro) | Offchain Labs | application/infra | fintech/crypto | 965 | 2026-11-03 | v2 | `standard(implicit)` | 12 | 9 | no | no | AGENTS.md, CLAUDE.md |
| [OffchainLabs/prysm](https://github.com/OffchainLabs/prysm) | Offchain Labs | application/infra | fintech/crypto | 3,791 | 2026-11-03 | v2 | `standard(implicit)` | 3 | 17 | no | no | AGENTS.md |
| [ogen-go/ogen](https://github.com/ogen-go/ogen) | community | library | lib/api | 2,151 | 2026-10-26 | v2 | `standard(implicit)` | 15 | 0 | yes | no | — |
| [oklog/ulid](https://github.com/oklog/ulid) | community | library | lib/ids | 5,050 | 2026-10-29 | — | — | — | 0 | yes | no | — |
| [ollama/ollama](https://github.com/ollama/ollama) | Ollama | application/infra | ai | 185,806 | 2026-11-03 | v2 | `standard(implicit)` | 20 | 0 | yes | no | AGENTS.md, CLAUDE.md |
| [onsi/ginkgo](https://github.com/onsi/ginkgo) | community | library | lib/testing | 9,069 | 2026-11-02 | — | — | — | 0 | yes | no | — |
| [open-policy-agent/gatekeeper](https://github.com/open-policy-agent/gatekeeper) | CNCF | application/infra | security/policy | 4,301 | 2026-11-03 | v2 | `none` | 17 | 0 | yes | yes | AGENTS.md, Copilot instructions |
| [open-policy-agent/opa](https://github.com/open-policy-agent/opa) | CNCF | application/infra | security/policy | 12,425 | 2026-11-03 | v2 | `none` | 18 | 0 | yes | yes | AGENTS.md |
| [open-telemetry/opentelemetry-collector](https://github.com/open-telemetry/opentelemetry-collector) | CNCF | application/infra | observability | 7,727 | 2026-11-03 | v2 | `standard(implicit)` | 26 | 0 | no | yes | AGENTS.md, CLAUDE.md |
| [open-telemetry/opentelemetry-collector-contrib](https://github.com/open-telemetry/opentelemetry-collector-contrib) | CNCF | application/infra | observability | 5,032 | 2026-11-03 | v2 | `standard(implicit)` | 27 | 0 | no | yes | AGENTS.md, CLAUDE.md |
| [open-telemetry/opentelemetry-go](https://github.com/open-telemetry/opentelemetry-go) | CNCF | library | observability | 6,593 | 2026-11-03 | v2 | `none` | 22 | 0 | yes | yes | AGENTS.md, Copilot instructions |
| [openkruise/kruise](https://github.com/openkruise/kruise) | Alibaba | application/infra | infra/k8s | 5,377 | 2026-10-20 | v2 | `none` | 6 | 0 | yes | no | AGENTS.md |
| [openmeterio/openmeter](https://github.com/openmeterio/openmeter) | Kong/OpenMeter | application/infra | fintech/billing | 2,432 | 2026-11-03 | v2 | `none` | 10 | 0 | no | no | AGENTS.md, CLAUDE.md, `.claude/` |
| [openshift/origin](https://github.com/openshift/origin) | Red Hat | application/infra | infra/k8s | 8,691 | 2026-11-03 | v2 | `none` | 1 | 0 | no | no | AGENTS.md, CLAUDE.md, Cursor rules, Copilot instructions, `.claude/` |
| [opentofu/opentofu](https://github.com/opentofu/opentofu) | Linux Foundation | application/infra | iac | 30,712 | 2026-11-03 | v2 | `standard(implicit)` | 5 | 0 | yes | yes | AGENTS.md |
| [ory/dockertest](https://github.com/ory/dockertest) | Ory | library | lib/testing | 4,530 | 2026-10-23 | v2 | `standard` | 13 | 0 | yes | yes | CLAUDE.md |
| [ory/hydra](https://github.com/ory/hydra) | Ory | application/infra | security/identity | 17,646 | 2026-07-29 | v2 | `standard(implicit)` | 5 | 0 | no | no | — |
| [ory/keto](https://github.com/ory/keto) | Ory | application/infra | security/authz | 5,417 | 2026-09-04 | v2 | `standard(implicit)` | 6 | 0 | yes | no | — |
| [ory/kratos](https://github.com/ory/kratos) | Ory | application/infra | security/identity | 13,949 | 2026-07-29 | v2 | `standard(implicit)` | 7 | 0 | no | no | — |
| [osmosis-labs/osmosis](https://github.com/osmosis-labs/osmosis) | Osmosis | application/infra | fintech/crypto | 961 | 2026-11-03 | v1 | `disable-all(explicit)` | 27 | 0 | yes | no | — |
| [panjf2000/ants](https://github.com/panjf2000/ants) | community | library | lib/concurrency | 14,520 | 2026-09-19 | — | — | — | 0 | yes | no | — |
| [pashagolub/pgxmock](https://github.com/pashagolub/pgxmock) | community | library | lib/testing | 599 | 2026-11-03 | v2 | `standard(implicit)` | 8 | 0 | yes | no | AGENTS.md, CLAUDE.md |
| [pingcap/tidb](https://github.com/pingcap/tidb) | PingCAP | application/infra | db | 40,705 | 2026-11-03 | v2 | `none` | 15 | 19 | no | no | AGENTS.md, CLAUDE.md, `.claude/` |
| [pkg/errors](https://github.com/pkg/errors) | community | library | lib/errors | 8,257 | 2026-03-27 | — | — | — | 0 | no | no | — |
| [plaid/plaid-go](https://github.com/plaid/plaid-go) | Plaid | library | fintech/sdk | 233 | 2026-11-03 | — | — | — | 0 | no | no | — |
| [planetscale/cli](https://github.com/planetscale/cli) | PlanetScale | application/infra | cli | 671 | 2026-11-02 | v2 | `standard(implicit)` | 4 | 0 | no | no | AGENTS.md |
| [pocketbase/pocketbase](https://github.com/pocketbase/pocketbase) (archived) | community | application/infra | backend | 61,607 | 2026-10-26 | v2 | `none` | 15 | 0 | no | no | — |
| [podman-container-tools/podman](https://github.com/podman-container-tools/podman) | Red Hat | application/infra | infra/runtime | 33,168 | 2026-11-03 | v2 | `standard(implicit)` | 49 | 0 | no | no | AGENTS.md |
| [pressly/goose](https://github.com/pressly/goose) | community | library | db/tooling | 11,653 | 2026-11-03 | v2 | `none` | 7 | 0 | yes | no | — |
| [projectcalico/calico](https://github.com/projectcalico/calico) | Tigera | application/infra | networking | 7,410 | 2026-11-03 | v2 | `standard(implicit)` | 5 | 0 | no | no | CLAUDE.md, Copilot instructions, `.claude/` |
| [projectdiscovery/nuclei](https://github.com/projectdiscovery/nuclei) | ProjectDiscovery | application/infra | security | 32,565 | 2026-11-03 | — | — | — | 0 | yes | yes | CLAUDE.md |
| [prometheus/alertmanager](https://github.com/prometheus/alertmanager) | CNCF | application/infra | observability | 8,678 | 2026-11-01 | v2 | `standard(implicit)` | 13 | 0 | no | yes | AGENTS.md |
| [prometheus/client_golang](https://github.com/prometheus/client_golang) | CNCF | library | lib/observability | 6,043 | 2026-11-03 | v2 | `standard(implicit)` | 18 | 0 | yes | yes | AGENTS.md |
| [prometheus/prometheus](https://github.com/prometheus/prometheus) | CNCF | application/infra | observability/db | 66,929 | 2026-11-03 | v2 | `standard(implicit)` | 23 | 0 | yes | yes | AGENTS.md, CLAUDE.md |
| [protocolbuffers/protobuf-go](https://github.com/protocolbuffers/protobuf-go) | Google | library | rpc | 3,364 | 2026-11-03 | — | — | — | 0 | no | no | — |
| [pulumi/pulumi](https://github.com/pulumi/pulumi) | Pulumi | application/infra | iac | 25,843 | 2026-11-03 | v2 | `standard(implicit)` | 30 | 2 | yes | no | AGENTS.md, CLAUDE.md, `.claude/` |
| [rabbitmq/amqp091-go](https://github.com/rabbitmq/amqp091-go) | Broadcom/RabbitMQ | library | lib/messaging | 2,041 | 2026-11-03 | v2 | `standard` | 6 | 0 | yes | no | CLAUDE.md |
| [razorpay/razorpay-go](https://github.com/razorpay/razorpay-go) | Razorpay | library | fintech/sdk | 60 | 2026-09-22 | — | — | — | 0 | yes | no | — |
| [rclone/rclone](https://github.com/rclone/rclone) | community | application/infra | storage | 60,771 | 2026-11-03 | v2 | `none` | 9 | 0 | yes | yes | AGENTS.md, CLAUDE.md |
| [redis/go-redis](https://github.com/redis/go-redis) | Redis | library | db/driver | 22,285 | 2026-11-03 | v2 | `standard(implicit)` | 5 | 1 | yes | yes | AGENTS.md, CLAUDE.md, `.claude/` |
| [redis/rueidis](https://github.com/redis/rueidis) | Redis | library | lib/db/driver | 2,993 | 2026-11-03 | — | — | — | 0 | no | no | — |
| [redpanda-data/benthos](https://github.com/redpanda-data/benthos) | Redpanda | application/infra | streaming | 581 | 2026-11-03 | v2 | `none` | 17 | 0 | yes | no | — |
| [redpanda-data/connect](https://github.com/redpanda-data/connect) | Redpanda | application/infra | streaming | 8,793 | 2026-11-03 | v2 | `none` | 20 | 0 | yes | no | CLAUDE.md, `.claude/` |
| [restic/restic](https://github.com/restic/restic) | community | application/infra | storage/backup | 36,980 | 2026-11-01 | v2 | `none` | 12 | 0 | yes | no | — |
| [revive-lint/revive](https://github.com/revive-lint/revive) | community | lint-tool | lint | 5,561 | 2026-11-03 | v2 | `none` | 65 | 0 | yes | no | AGENTS.md, Copilot instructions |
| [Rhymond/go-money](https://github.com/Rhymond/go-money) | community | library | lib/money | 1,912 | 2026-04-29 | — | — | — | 0 | yes | no | — |
| [riverqueue/river](https://github.com/riverqueue/river) | River | library | jobs/postgres | 5,853 | 2026-11-03 | v2 | `all` | 91 | 0 | yes | no | AGENTS.md |
| [robfig/cron](https://github.com/robfig/cron) | community | library | lib/jobs | 14,198 | 2024-07-08 | — | — | — | 0 | no | no | — |
| [rogpeppe/go-internal](https://github.com/rogpeppe/go-internal) | community | library | lib/testing | 994 | 2026-10-05 | — | — | — | 0 | yes | no | — |
| [rqlite/rqlite](https://github.com/rqlite/rqlite) | community | application/infra | db | 17,913 | 2026-11-02 | — | — | — | 0 | no | no | CLAUDE.md, Copilot instructions |
| [rs/xid](https://github.com/rs/xid) | community | library | lib/ids | 4,281 | 2026-09-12 | v1 | `v1-default+enable` | 5 | 0 | yes | no | — |
| [rs/zerolog](https://github.com/rs/zerolog) | community | library | lib/logging | 12,530 | 2026-10-14 | — | — | — | 0 | yes | no | — |
| [runatlantis/atlantis](https://github.com/runatlantis/atlantis) | community | application/infra | iac | 9,342 | 2026-11-03 | v2 | `standard(implicit)` | 12 | 0 | no | no | AGENTS.md, Copilot instructions |
| [samber/do](https://github.com/samber/do) | community | library | lib/di | 2,832 | 2026-11-01 | v2 | `standard(implicit)` | 21 | 0 | yes | yes | — |
| [samber/lo](https://github.com/samber/lo) | community | library | lib/generic | 21,449 | 2026-11-01 | v2 | `standard(implicit)` | 29 | 0 | yes | yes | CLAUDE.md |
| [samber/oops](https://github.com/samber/oops) | community | library | lib/errors | 996 | 2026-11-01 | v2 | `standard(implicit)` | 28 | 0 | yes | yes | — |
| [seaweedfs/seaweedfs](https://github.com/seaweedfs/seaweedfs) | community | application/infra | storage | 35,888 | 2026-11-03 | — | — | — | 0 | yes | no | — |
| [securego/gosec](https://github.com/securego/gosec) | gosec | lint-tool | lint/security | 8,997 | 2026-11-03 | v2 | `standard(implicit)` | 23 | 0 | yes | yes | CLAUDE.md, `.claude/` |
| [segmentio/kafka-go](https://github.com/segmentio/kafka-go) | Segment/Twilio | library | messaging | 8,640 | 2026-04-23 | v1 | `v1-default+enable` | 9 | 0 | yes | no | — |
| [sei-protocol/sei-chain](https://github.com/sei-protocol/sei-chain) | Sei | application/infra | fintech/crypto | 2,840 | 2026-11-03 | v2 | `none` | 10 | 0 | yes | no | AGENTS.md, CLAUDE.md |
| [sethvargo/go-envconfig](https://github.com/sethvargo/go-envconfig) | community | library | lib/config | 1,236 | 2026-10-10 | — | — | — | 0 | yes | no | — |
| [shopspring/decimal](https://github.com/shopspring/decimal) | community | library | lib/money | 7,511 | 2026-11-01 | v2 | `standard` | 17 | 0 | no | no | — |
| [SigNoz/signoz](https://github.com/SigNoz/signoz) | SigNoz | application/infra | observability | 32,520 | 2026-11-03 | v2 | `none` | 15 | 0 | yes | no | AGENTS.md, CLAUDE.md, `.claude/` |
| [sigstore/cosign](https://github.com/sigstore/cosign) | OpenSSF | application/infra | security | 6,405 | 2026-11-03 | v2 | `standard(implicit)` | 22 | 0 | yes | no | AGENTS.md |
| [sirupsen/logrus](https://github.com/sirupsen/logrus) | community | library | lib/logging | 25,765 | 2026-10-02 | v2 | `standard(implicit)` | 27 | 0 | yes | no | — |
| [slackhq/nebula](https://github.com/slackhq/nebula) | Slack/Defined | application/infra | networking | 18,500 | 2026-11-03 | v2 | `none` | 2 | 0 | yes | no | — |
| [smartcontractkit/chainlink](https://github.com/smartcontractkit/chainlink) | Chainlink Labs | application/infra | fintech/crypto | 8,253 | 2026-11-03 | v2 | `standard` | 42 | 0 | no | no | AGENTS.md, Copilot instructions |
| [sony/gobreaker](https://github.com/sony/gobreaker) | Sony | library | lib/resilience | 3,710 | 2026-02-07 | v1 | `v1-default+enable` | 7 | 0 | no | no | — |
| [sourcegraph/conc](https://github.com/sourcegraph/conc) | Sourcegraph | library | library | 10,434 | 2026-09-01 | v1 | `disable-all(explicit)` | 6 | 0 | yes | no | — |
| [sourcegraph/sourcegraph-public-snapshot](https://github.com/sourcegraph/sourcegraph-public-snapshot) (archived) | Sourcegraph | application/infra | devtools | 10,284 | 2024-09-02 | — | — | — | 6 | no | no | — |
| [sourcegraph/zoekt](https://github.com/sourcegraph/zoekt) | Sourcegraph | application/infra | devtools | 2,025 | 2026-11-03 | — | — | — | 0 | no | no | — |
| [spf13/afero](https://github.com/spf13/afero) | community | library | lib/fs | 6,716 | 2026-10-30 | v2 | `standard(implicit)` | 6 | 0 | yes | no | — |
| [spf13/cobra](https://github.com/spf13/cobra) | community | library | lib/cli | 44,744 | 2026-07-11 | v2 | `none` | 11 | 0 | no | no | — |
| [spf13/viper](https://github.com/spf13/viper) | community | library | lib/config | 30,500 | 2026-01-12 | v2 | `standard(implicit)` | 31 | 0 | yes | no | — |
| [spiffe/spire](https://github.com/spiffe/spire) | CNCF | application/infra | security/identity | 2,603 | 2026-11-03 | v2 | `standard(implicit)` | 27 | 0 | yes | yes | Copilot instructions |
| [sqlc-dev/sqlc](https://github.com/sqlc-dev/sqlc) | sqlc | library | db/tooling | 18,428 | 2026-11-03 | — | — | — | 0 | no | yes | CLAUDE.md |
| [square/go-jose](https://github.com/square/go-jose) (archived) | Square/Block | library | security | 1,956 | 2023-01-10 | — | — | — | 0 | no | no | — |
| [stellar/go](https://github.com/stellar/go) (archived) | Stellar Development Foundation | application/infra | fintech/payments | 4 | 2025-12-10 | v2 | `none` | 22 | 0 | yes | no | — |
| [stephenafamo/bob](https://github.com/stephenafamo/bob) | community | library | lib/db | 1,800 | 2026-10-06 | v2 | `none` | 25 | 0 | yes | no | — |
| [stretchr/testify](https://github.com/stretchr/testify) | community | library | lib/testing | 26,242 | 2026-11-02 | — | — | — | 0 | yes | no | — |
| [stripe/smokescreen](https://github.com/stripe/smokescreen) | Stripe | application/infra | security | 1,387 | 2026-11-03 | — | — | — | 0 | yes | yes | — |
| [stripe/stripe-cli](https://github.com/stripe/stripe-cli) | Stripe | application/infra | fintech/cli | 2,221 | 2026-11-03 | v2 | `none` | 15 | 1 | yes | no | CLAUDE.md |
| [stripe/stripe-go](https://github.com/stripe/stripe-go) | Stripe | library | fintech/sdk | 2,650 | 2026-11-03 | v2 | `standard(implicit)` | 5 | 0 | yes | yes | CLAUDE.md, `.claude/` |
| [stripe/stripe-mock](https://github.com/stripe/stripe-mock) | Stripe | application/infra | fintech/testing | 1,660 | 2026-10-29 | — | — | — | 0 | no | no | — |
| [stripe/veneur](https://github.com/stripe/veneur) (archived) | Stripe | application/infra | observability | 1,741 | 2024-03-20 | — | — | — | 0 | no | no | — |
| [supabase/auth](https://github.com/supabase/auth) | Supabase | application/infra | security/identity | 2,592 | 2026-11-03 | — | — | — | 0 | yes | yes | — |
| [superfly/flyctl](https://github.com/superfly/flyctl) | Fly.io | application/infra | cli/infra | 1,718 | 2026-11-03 | v2 | `none` | 10 | 0 | no | no | — |
| [superfly/litefs](https://github.com/superfly/litefs) | Fly.io | application/infra | db | 4,913 | 2026-10-30 | — | — | — | 0 | no | no | — |
| [syncthing/syncthing](https://github.com/syncthing/syncthing) | community | application/infra | storage/sync | 90,045 | 2026-11-03 | v2 | `all` | 72 | 0 | no | yes | — |
| [tailscale/tailscale](https://github.com/tailscale/tailscale) | Tailscale | application/infra | networking | 38,585 | 2026-11-03 | v2 | `none` | 5 | 3 | yes | yes | — |
| [tektoncd/pipeline](https://github.com/tektoncd/pipeline) | CD Foundation | application/infra | infra/ci | 9,092 | 2026-11-03 | v2 | `standard(implicit)` | 69 | 0 | yes | no | AGENTS.md, `.claude/` |
| [temporalio/sdk-go](https://github.com/temporalio/sdk-go) | Temporal | library | workflow | 996 | 2026-11-03 | — | — | — | 3 | no | yes | AGENTS.md, CLAUDE.md |
| [temporalio/temporal](https://github.com/temporalio/temporal) | Temporal | application/infra | workflow | 24,166 | 2026-11-03 | v2 | `none` | 11 | 0 | no | yes | AGENTS.md, Cursor rules, Copilot instructions, `.claude/` |
| [testcontainers/testcontainers-go](https://github.com/testcontainers/testcontainers-go) | Docker (AtomicJar) | library | lib/testing | 5,020 | 2026-11-03 | v2 | `standard(implicit)` | 16 | 0 | yes | no | — |
| [thanos-io/thanos](https://github.com/thanos-io/thanos) | CNCF | application/infra | observability/db | 14,264 | 2026-10-30 | v2 | `standard(implicit)` | 10 | 0 | yes | no | — |
| [ThreeDotsLabs/watermill](https://github.com/ThreeDotsLabs/watermill) | Three Dots Labs | library | messaging | 9,939 | 2026-10-28 | — | — | — | 0 | yes | no | — |
| [tidwall/gjson](https://github.com/tidwall/gjson) | community | library | lib/encoding | 15,559 | 2026-10-05 | — | — | — | 0 | no | no | — |
| [tigerbeetle/tigerbeetle](https://github.com/tigerbeetle/tigerbeetle) | TigerBeetle | application/infra | fintech/ledger | 17,304 | 2026-11-03 | — | — | — | 0 | no | no | — |
| [tikv/pd](https://github.com/tikv/pd) | PingCAP/CNCF | application/infra | db | 1,161 | 2026-11-03 | v2 | `standard(implicit)` | 31 | 0 | yes | no | AGENTS.md, CLAUDE.md, Copilot instructions, `.claude/` |
| [traefik/traefik](https://github.com/traefik/traefik) | Traefik Labs | application/infra | networking | 65,451 | 2026-11-03 | v2 | `all` | 76 | 0 | no | no | AGENTS.md, CLAUDE.md, `.claude/` |
| [trpc-group/trpc-go](https://github.com/trpc-group/trpc-go) | Tencent | library | rpc | 1,218 | 2026-10-10 | v1 | `disable-all(explicit)` | 5 | 0 | no | no | — |
| [trufflesecurity/trufflehog](https://github.com/trufflesecurity/trufflehog) | Truffle Security | application/infra | security | 28,829 | 2026-11-03 | v2 | `standard(implicit)` | 6 | 0 | yes | no | `.claude/` |
| [twilio/twilio-go](https://github.com/twilio/twilio-go) | Twilio | library | sdk | 382 | 2026-11-03 | — | — | — | 0 | yes | no | — |
| [twitchtv/twirp](https://github.com/twitchtv/twirp) | Twitch/Amazon | library | rpc | 7,525 | 2026-10-08 | — | — | — | 0 | yes | no | — |
| [twmb/franz-go](https://github.com/twmb/franz-go) | community | library | lib/messaging | 3,134 | 2026-10-26 | v2 | `none` | 38 | 0 | yes | no | CLAUDE.md |
| [uber-go/dig](https://github.com/uber-go/dig) | Uber | library | lib/di | 4,508 | 2025-05-13 | v1 | `disable-all(explicit)` | 8 | 0 | yes | no | — |
| [uber-go/fx](https://github.com/uber-go/fx) | Uber | library | di | 7,722 | 2025-12-27 | v2 | `none` | 8 | 1 | yes | no | — |
| [uber-go/goleak](https://github.com/uber-go/goleak) | Uber | library | testing | 5,303 | 2026-09-15 | v2 | `none` | 7 | 0 | yes | no | — |
| [uber-go/guide](https://github.com/uber-go/guide) | Uber | application/infra | style | 17,754 | 2026-04-15 | v1 | `v1-default+enable` | 6 | 0 | no | no | — |
| [uber-go/mock](https://github.com/uber-go/mock) | Uber | library | testing | 3,428 | 2026-08-25 | — | — | — | 0 | no | no | — |
| [uber-go/nilaway](https://github.com/uber-go/nilaway) | Uber | lint-tool | lint | 3,930 | 2026-10-09 | v2 | `standard` | 9 | 0 | yes | no | AGENTS.md, CLAUDE.md |
| [uber-go/zap](https://github.com/uber-go/zap) | Uber | library | logging | 24,687 | 2026-09-16 | v2 | `none` | 7 | 0 | yes | yes | — |
| [upper/db](https://github.com/upper/db) | community | library | lib/db | 3,661 | 2026-10-06 | — | — | — | 0 | no | no | — |
| [uptrace/bun](https://github.com/uptrace/bun) | Uptrace | library | orm | 5,004 | 2026-10-29 | — | — | — | 0 | yes | no | — |
| [urfave/cli](https://github.com/urfave/cli) | community | library | lib/cli | 24,305 | 2026-11-03 | v2 | `standard(implicit)` | 7 | 0 | no | no | — |
| [valkey-io/valkey-go](https://github.com/valkey-io/valkey-go) | Valkey/LF | library | lib/db/driver | 694 | 2026-11-01 | — | — | — | 0 | no | no | — |
| [valyala/fasthttp](https://github.com/valyala/fasthttp) | community | library | lib/web | 23,505 | 2026-11-03 | v2 | `all` | 73 | 0 | yes | no | — |
| [vektra/mockery](https://github.com/vektra/mockery) | community | library | lib/testing | 7,175 | 2026-11-02 | v2 | `none` | 16 | 0 | no | no | — |
| [velero-io/velero](https://github.com/velero-io/velero) | VMware/Broadcom | application/infra | infra/backup | 10,365 | 2026-11-03 | v2 | `none` | 35 | 0 | no | no | Copilot instructions |
| [VictoriaMetrics/VictoriaMetrics](https://github.com/VictoriaMetrics/VictoriaMetrics) | VictoriaMetrics | application/infra | observability/db | 18,001 | 2026-11-03 | v2 | `standard(implicit)` | 6 | 0 | yes | yes | — |
| [vitessio/vitess](https://github.com/vitessio/vitess) | PlanetScale/CNCF | application/infra | db | 21,401 | 2026-11-03 | v2 | `none` | 16 | 0 | no | no | AGENTS.md, CLAUDE.md, Copilot instructions, `.claude/` |
| [vmihailenco/msgpack](https://github.com/vmihailenco/msgpack) | Uptrace | library | lib/encoding | 2,674 | 2024-06-04 | — | — | — | 0 | yes | no | — |
| [weaviate/weaviate](https://github.com/weaviate/weaviate) | Weaviate | application/infra | db/vector | 16,933 | 2026-11-03 | v2 | `standard(implicit)` | 11 | 0 | no | no | CLAUDE.md, `.claude/` |
| [woodpecker-ci/woodpecker](https://github.com/woodpecker-ci/woodpecker) | community | application/infra | devtools/ci | 8,102 | 2026-11-03 | v2 | `none` | 39 | 0 | yes | no | — |
| [zalando/skipper](https://github.com/zalando/skipper) | Zalando | application/infra | networking | 3,333 | 2026-11-03 | — | — | — | 0 | yes | yes | AGENTS.md, Copilot instructions |
| [zerodha/dungbeetle](https://github.com/zerodha/dungbeetle) | Zerodha | application/infra | fintech/jobs | 1,285 | 2026-11-03 | — | — | — | 0 | no | no | — |
| [zerodha/gokiteconnect](https://github.com/zerodha/gokiteconnect) | Zerodha | library | fintech/sdk | 215 | 2026-10-13 | — | — | — | 0 | no | no | — |
| [zeromicro/go-zero](https://github.com/zeromicro/go-zero) | community | library | framework | 33,420 | 2026-11-03 | — | — | — | 0 | yes | no | Copilot instructions |
| [zitadel/zitadel](https://github.com/zitadel/zitadel) | Zitadel | application/infra | security/identity | 15,505 | 2026-11-03 | v2 | `standard(implicit)` | 20 | 0 | no | no | AGENTS.md, Cursor rules, Copilot instructions |
