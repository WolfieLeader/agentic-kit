# Asia, India, Africa, Middle East

## Mercari / Merpay (Japan, fintech)

- **go/analysis explainers by tenntenn (Merpay Expert Team)**:
  - 2018-12-16: https://engineering.mercari.com/blog/entry/2018-12-16-150000/
  - 2022-04-06: https://engineering.mercari.com/blog/entry/20220406-eea588f493/ covers `gostaticanalysis/skeleton`, `analysistest`, `go vet -vettool=`, and `gostaticanalysis/testutil` (runs analyzer tests against the latest 3 versions of a dependency).
- **tenntenn deck "analysis" (Conference 2022)**, https://speakerdeck.com/tenntenn/analysis-conn22:
  - Uses Merpay's Spanner experience to argue for catching bugs early. Examples are `nilerr` and `gcpug/zagane`.
  - Rule for when to build a check: "レビューで毎回指摘しているようなものはツールにする" (whatever you point out in every review, turn into a tool).
  - Names cross-layer imports in a layered architecture as a custom-analyzer use case.
- **gcpug/zagane** (Spanner analyzers; the repo belongs to the gcpug organization, not to Mercari):
  - `unstopiter` ("it finds iterators which did not stop.")
  - `unclosetx` ("it finds transactions which does not close")
  - `wraperr` (ReadWriteTransaction callbacks that return wrapped errors, which breaks Spanner's abort-and-retry)
  - Bug class: session leaks and broken retries.
- **gostaticanalysis/called** (tenntenn, 2020-01-20, https://tenntenn.dev/ja/posts/called/): started from an internal request for a linter that detects calls to a given function. It is SSA-based, so assigning `f := log.Fatal` does not dodge it.
- **Money: "basis point" post (iwata, Merpay Credit Design, 2020-12-03)**, https://engineering.mercari.com/blog/entry/20201203-basis-point/:
  - "金銭計算には`float64`といった浮動小数点数を使わずに小数点数を扱う必要性がでてきます。" (money math must handle decimals without float64)
  - Compares `math/big.Rat` (mutable), `shopspring/decimal` (immutable, stored as a string) and their own `go.mercari.io/go-bps`.
  - go-bps keeps amounts in int64 and rates in integer basis points; the fee example is "(always rounded down)".
  - Spanner NUMERIC maps to `*big.Rat`.
- **Payments migration (2024-11-13)**: the tool list includes "Linter (golangci-lint)". Stakeholders include the Payment and Accounting teams.
- **AI and review**:
  - **Merpay QA (@um, 2026-06-16)**, https://engineering.mercari.com/blog/entry/20260616-0f89ad4c7b/: a Claude Code `/review-pr` skill plus `/improve-review-pr <fix PR>`. The second command turns an escaped bug into a new review check ("再発防止のチェック項目を追加するコマンドです", a command that adds a recurrence-prevention check). A human approves each SKILL.md change.
  - **Mercari NFT (becosuke, 2026-06-30)**, https://engineering.mercari.com/blog/entry/20260630-b22667b4d6/: "AI を活用するのはテストの定義を作るところまでにして、実行のほうは推論を挟まない確定的なやり方にしました" (AI writes test definitions; execution is deterministic). PII is guarded by hooks, a CI scan and a recovery procedure.
- **OSS config** (`mercari/spanner-autoscaler`):
  - Linters: bodyclose, copyloopvar, errcheck, gocritic, gocyclo 30, gosec, govet, nolintlint, rowserrcheck, staticcheck, unconvert, unused.
  - nakedret is set to max-func-lines 0, which bans all naked returns.
- **Architecture**:
  - **RPC**: gRPC microservices with Spanner per service. Testdeck (gmgchow, 2020-09-30) is the E2E and security framework for gRPC services.
  - **E2E tests** (ryotarai, 2025-10-16), https://engineering.mercari.com/en/blog/entry/20251016-e2e-tests/:
    - "Ultimately, we chose to write E2E tests as ordinary Go code using `go test`."
    - Server-side coverage comes from `go build -cover` and `GOCOVERDIR`.
    - Claude Code helps write them.
  - **Not published**: DI, monorepo policy, money-path gates.

## CyberAgent (Japan)

- **Taku Maeda, 2024-11-25**, https://developers.cyberagent.co.jp/blog/archives/47920/:
  - Policy: "「テストコード以外でチェック可能なものはテストで書かない」" (if something can be checked without test code, don't write a test).
  - Mapping gaps are caught with `exhaustruct`; missing switch cases with `exhaustive`.
  - Custom `iotyper-lint` runs per PR: "というlintをPR単位で動かしており、タイプエイリアスされていない定数定義を検知します。" (detects const blocks without a named type). The reason: an untyped `iota` block silently escapes `exhaustive`.
- **reminder-lint (Taku Maeda, c. 2024-04, updated 2025-09-25)**, https://developers.cyberagent.co.jp/blog/archives/47402/: a go/analysis pass that fails CI once a dated `// remind:YYYY-MM-DD` comment expires. Bug class: forgotten feature flags.
- **Factory enforcement (c. 2025-02)**, https://developers.cyberagent.co.jp/blog/archives/54440/:
  - Problem: exported value objects can bypass their validating constructor ("ファクトリの使用を強制できず、開発者のミスによって不正なオブジェクトが生成できてしまう危険性", you can't force factory use, so a mistake can create an invalid object).
  - They tried `maranqz/gofactory` as a golangci-lint module plugin. Options did not propagate yet.
- **AI and lint (tomokon, 2025-12-08)**, https://developers.cyberagent.co.jp/blog/archives/60265/:
  - `make lint` runs golangci-lint and staticcheck.
  - AGENTS.md: "After every Go code change, run the following commands."
  - Claude Code is allowlisted for `make lint`/`make test`, and hooks run the checks.
  - Goal: "AI が最終的に提出するアウトプットが予め定めた最低限の基準を満たすことを保証" (guarantee that the AI's final output meets a predefined minimum bar).
- **Architecture**: gRPC + sqlc with an interface/infrastructure split. Everything else: not published.

## Cybozu (Japan)

- **golint to staticcheck migration (ueokande, 2021-02-26)**, https://blog.cybozu.io/entry/2021/02/26/081013:
  - Ratchet step 1: "既存のエラーはstaticcheckでスキップするようにコマンドラインで指定して、CI/CDパイプラインは通過するようにします。" (skip existing failures on the command line so CI passes)
  - Ratchet step 2: "あとは地道にエラーを1つずつ外していくのみです。" (then remove the exclusions one by one)
- **Tenant-management services (@nissy_dev, 2025-04-14)**, https://blog.cybozu.io/entry/2025/04/14/100000:
  - One shared root `.golangci.yaml` for all services.
  - `-race` on every unit-test run.
  - Monorepo with one `go.mod` per service ("multi module 構成"). Code is duplicated rather than shared, and everything lives under `internal/`.
  - Layout: `cmd/`, `internal/client`, `internal/core` (domain), `e2e/`.
  - Protos live in a separate central repo.
  - Errors: wrap with `%v` by default, "実装の詳細がエラーを通じて不必要に公開されることを避ける" (so errors don't leak implementation details).
  - A fresh database per test case ("テストケースごとにデータベースを作成する方針") lets 100+ tests run in parallel.
  - E2E: Ginkgo/Gomega against proto-generated fakes.
- **Not published**: DI, money-path gates.

## DeNA (Japan)

- **SWET, 2018-09-18**, https://swet.dena.com/entry/2018/09/18/142413:
  - reviewdog filters warnings to lines in the PR diff ("Pull Requestの差分に含まれない行の警告をフィルタリングしてくれます").
  - They wrote `daisuzu/gsc` for GCP API misuse because "既存のlinterでは私たちがチェックしたい内容を満たすものが無かった" (no existing linter checked what we needed).

## LayerX (Japan, fintech/expense SaaS)

- **upamune, 2023-11-29**, https://tech.layerx.co.jp/entry/2023/11/29/132325 (error logs cut by 40%):
  - Ran `go-errorlint` first to find `==` comparisons and type assertions on errors before wrapping.
  - Added a semgrep rule (`meaningless-error-log`) that bans `$X.Error($ERR).Send()`.
  - Enabled `wrapcheck` to catch forgotten wraps.
  - Error library: `morikuni/failure`.
- **convto, 2023-11-01**: a learning analyzer for reassigning a map while ranging over it.

## Kyash (Japan, fintech)

- **konifar, 2023-12-11**, https://blog.kyash.co/entry/2023/12/11/101512: a go/ast checker for i18n message files that runs in CI. "こういった静的チェックは、最初に整備して入れて走らせておいて本当によかったです。" (setting up these static checks first really paid off)
- **Architecture (ymzkmct, 2022-04-01)**: Go microservices on ECS/Fargate; "内部設計はレイヤード" (layered internal design).

## LY Corp (LINE Yahoo)

- **Go support lead, 2025-11-13**, https://techblog.lycorp.co.jp/ja/20251113c:
  - A central team supports Go across the company.
  - Recapping a GoCon talk, the post notes that nilaway finds a lot but has false-positive limits.
  - No lint policy is published. LINE Pay: nothing found.

## freee

- **2023-12-21**, https://developers.freee.co.jp/entry/go-feature-toggle-cleaning: an AST rewriting CLI (dst) that removes dead feature-toggle branches.

## Grab / GrabPay

- No lint posts. The full tag index was scanned.
- **Context-leak incident (2021-06-30)**, https://engineering.grab.com/debugging-high-latency-market-store: per-task contexts were passed into long-lived runners, so contexts leaked and latency rose. Library: `grab/async`.
- **Architecture**:
  - **Monorepo**: "At Grab, we have a large monorepo" (Michael Cartmell, 2020-05-29). It is multi-module.
  - **Grab-Kit (2018-06-08)**: "is designed to create a fully functional microservice scaffolding in seconds". It generates `.proto`, DTOs and client/server code, with auth, throttling and metering built in.
  - **DDD**: repository interfaces per domain (2019-11-21).

## Gojek / GoTo / GoPay, Tokopedia, Shopee/Sea, Xendit

- Nothing public on lint.
- OSS configs:
  - `gojek/heimdall`: govet, staticcheck, modernize, paralleltest.
  - `gojek/courier-go`: errcheck, bodyclose, rowserrcheck, govet shadowing.
- Coverage of Tokopedia, Shopee and Xendit is partial.

## ByteDance (CloudWeGo)

- **Incident post** (WeChat "字节跳动踩坑记#3", mirrored at https://studygolang.com/articles/29922, felix021):
  - "每一条 panic log 都可以触发一个打给值班同学的电话" (every panic log can page the on-call engineer)
  - A concurrent write to a string field tore the string header; they confirmed it with `go run -race`.
- **Code generation**:
  - IDL-first: Kitex/Hertz generate `kitex_gen` (never edited) plus scaffolding from Thrift or protobuf, with custom templates.
  - cwgo was archived because "字节内部用户普遍使用 Kitex 和 Hertz 内置工具" (internal users generally use the built-in Kitex/Hertz tools).
- **OSS config** (kitex/hertz): govet, ineffassign, staticcheck, unconvert, unused, gofumpt.

## Tencent

- **Go security guide** (`Tencent/secguide`, Go安全指南, rules dated 2021-05-18). Rules marked mandatory (【必须】) include:
  - nil-pointer checks
  - integer overflow and truncation checks
  - "确保每个协程都能退出" (every goroutine must be able to exit)
  - no double close of channels
  - validated `make()` lengths
  - prepared SQL statements
- **tRPC-Go OSS config**: revive with exported comments enforced, gocyclo 20, gosec.

## Bilibili (Kratos), Alibaba, Ant Group, Baidu, Kuaishou

- **Kratos** (OSS framework that originated at Bilibili; https://go-kratos.dev/docs/intro/layout/):
  - Layers: `internal/service` (transport), `internal/biz` ("Domain objects, usecases, repository interfaces, errors"), `internal/data` (implements the biz interfaces).
  - DI: google/wire `ProviderSet` per layer.
  - Contracts: protobuf with Buf.
  - OSS lint: bodyclose, errcheck, govet shadow, mnd, revive, staticcheck.
- **Others**: nothing public on internal practice. `alibaba/sentinel-golang` has a basic config. Baidu and Kuaishou are not covered.

## Razorpay (India)

- **Dual writes (Rishabh Gupta, 2021-04-07)**, https://engineering.razorpay.com/achieving-reliable-dual-writes-in-distributed-systems-cb9ff3b9bfc1:
  - "At Razorpay, most of our microservices are written in Go."
  - An in-house outbox library ("Outboxer") records tasks "as part of the same local database transaction".
  - Tasks are required to be idempotent: "a task can be executed any number of times with a guarantee that side effects only occur once".
  - The library is internal (`razorpay/outboxer` returns 404).
- No lint posts.

## Zerodha (India)

- **Kailash Nadh, 2021-07-28**, https://zerodha.tech/blog/being-future-ready-with-common-sense/:
  - Console was rewritten from Python ("rewrote the whole stack in Go").
  - Gate: "At Zerodha, we are okay to delay a new feature by a few weeks or even months to clean up technical debt".
  - Long partial blue-green rollouts.

## Nothing public found

PhonePe, Paytm, CRED, Groww, Juspay, Paystack, Flutterwave, Chipper Cash, Moniepoint, Toss, Kakao/KakaoPay, Careem, Talabat, Money Forward (Go), PayPay. Coverage is partial.

## Daangn/Karrot and STORES

- **Daangn/Karrot (Korea)**, golangci-lint post on medium.com/daangn (c. 2022): wrapcheck enforces their error-wrapping style ("에러 래핑 스타일을 지키기 위해 사용하고 있습니다"). The same checks run as a pre-commit hook and in CI.
- **STORES (Japan, 2020-12-11)**, https://product.st.inc/entry/2020/12/11/104554: a go/analysis linter that checks handlers against the API schema, to prevent "誤った構造体にbindしてしまう事故" (incidents where a handler binds the wrong struct).
