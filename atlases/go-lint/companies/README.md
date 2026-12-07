# Company practices

Sources were read on 2026-11-03; entries marked "read 2026-12-07" were added or re-read on that date. Quotes are verbatim from the cited pages. Company sections list findings with their sources and, where published, architecture notes. "Not published" means the public sources say nothing on that point. Some companies were checked only through their public GitHub organization.

## Summary

1. Few fintechs blog about Go lint. Most public evidence of their policy is in repositories: Formance, Moov, lnd, Block spirit, Paddle, Form3, stripe-go. Write-ups on Go static analysis come from Monzo, Mercari/Merpay, Countingup, CyberAgent, LayerX, Kyash, Cybozu and DeNA.
2. A recurring custom analyzer checks for transaction-handle misuse: the outer `db`/`repo` handle used inside a `tx` callback. Countingup (`ensuredbtransaction`), lnd (`txscope`), coder (`intxcheck`) and Léon H. (`transactioncheck`) each wrote one. gcpug/zagane checks other Spanner faults: unclosed transactions and iterators, and wrapped errors returned from retried transaction callbacks.
3. The surveyed sources store money amounts as int64 minor units (Stripe, Monzo API, Mercari go-bps) or as bounded big integers (Formance uint256, Cosmos math.Int). stripe-go uses a decimal type only for `UnitAmountDecimal`, and `*float64` for `PercentOff` and the tax-rate `Percentage`. No surveyed source stores money amounts as floats, and no surveyed company bans float types with an analyzer.
4. Integer truncation is a second recurring bug class: Optimism `bigint` (Uint64 truncation, autofix) and Prysm `uintcast` check for it. gosec G115 checks integer type conversions only; lnd, Cosmos SDK, celestia-node and thornode disable it.
5. Determinism checkers form a third group (Temporal workflowcheck, Thorchain, Cosmos gosec, Formance FSM checker). Between them they flag `time.Now`, `math/rand`, map-order iteration and environment reads in replayed code. Thorchain scopes its checks by package.
6. Many custom rules are configuration rather than code: forbidigo with `analyze-types`, depguard and semgrep, often with a reason in the message (Formance, Block, Moov, Datadog, Grafana). Formance's messages also cite ticket ids (EN-1379, EN-1781, EN-1980).
7. Google's CACM paper describes its thresholds: build-breaking checks have no effective false positives, and review-time checks allow up to 10%. Teams either fix existing findings before enforcing (Google, Monzo, DigitalOcean) or gate only new code (`new-from-rev`, revgrep, a baseline marked "DO NOT ADD NEW ENTRIES"). Several configure nolintlint to require `//nolint:<name> // reason`, and Monzo requires a break-glass procedure to bypass checks.
8. Amex, Moov, Cybozu, Tailscale, lnd and stripe-go run tests with `-race`. goleak and fuzzing appear less often in this survey. Uber pairs `-race` with LLM fixes (Dr.Fix: 55% fixed, 86% approved, rerun about 1,000 times).
9. Several projects run coding agents through the same deterministic checks as human changes:
   - Stripe runs a lint node, then caps CI at 2 rounds.
   - Formance's CLAUDE.md requires `scripts/agent-check` and tells agents not to weaken or skip checks.
   - Thorchain CI blocks merge requests that delete tests until a human applies a label.
   - Optimism's reviewer agent runs the custom lint first.
   - GitHub gh-aw (`pr-to-go-linter`) and Mercari use LLMs to turn fixed bugs into analyzers or review checks.
10. No public source on Go lint practice was found for Wise, Revolut, Starling, Nubank, PhonePe, Paytm or Kraken. Coverage of Asian and Latin American fintechs is partial.

## Files

| File | Companies |
| --- | --- |
| [Fintech, payments, banking: UK and EU](fintech-payments-banking-uk-and-eu.md) | Monzo; Formance; Countingup; Form3; Thought Machine; Paddle; Qonto; Adyen; Zalando, Allegro, Trendyol, Booking.com, Delivery Hero, Einride; Nothing public found |
| [Fintech, payments, banking: Americas](fintech-payments-banking-americas.md) | Stripe; American Express; Capital One; Block / Square / Cash App; PayPal / Braintree; Goldman Sachs, JPMorgan Chase; Robinhood; Plaid; Brex; Ramp, Chime, Affirm, Marqeta, Lithic, Mercury, Nubank; Moov; Modern Treasury; Increase; Mercado Libre / Mercado Pago; PicPay; Pismo |
| [Crypto, blockchain and auditors](crypto-blockchain-and-auditors.md) | Coinbase; Lightning Labs; Optimism; Offchain Labs; Cosmos SDK / Interchain / Informal Systems; Thorchain; Osmosis; dYdX v4, Chainlink, Celestia, Sei, Circle, Anchorage, Flashbots, go-ethereum, Binance; Trail of Bits; Zellic, OtterSec, Halborn, Kraken, Bitso, Chainalysis, Fireblocks, Gemini |
| [Asia, India, Africa, Middle East](asia-india-africa-middle-east.md) | Mercari / Merpay; CyberAgent; Cybozu; DeNA; LayerX; Kyash; LY Corp; freee; Grab / GrabPay; Gojek / GoTo / GoPay, Tokopedia, Shopee/Sea, Xendit; ByteDance; Tencent; Bilibili; Razorpay; Zerodha; Nothing public found; Daangn/Karrot and STORES |
| [Big tech and Go infrastructure](big-tech-and-go-infrastructure.md) | Google; Uber; Cloudflare; Twitch / AWS; GitLab; HashiCorp; Grafana Labs; Datadog; DigitalOcean; Tailscale; Sourcegraph; CockroachDB; PingCAP / TiDB; Temporal; Mattermost; Khan Academy; Kubernetes SIGs; Discord; SoundCloud; Other companies |

## Coverage limits

- **Partial coverage**: for these companies, at most the public GitHub organization or a single search was checked:
  - EU: Mambu, Tide, Zopa, ClearBank, iyzico, TrueLayer, Wise (one search)
  - Americas: EBANX, dLocal, Kueski, Ualá, Wealthsimple, Marqeta, Lithic
  - Asia: Juspay, Xendit, Tokopedia, Shopee, Toss, Careem, Talabat, CRED, Groww, Paystack, Moniepoint, Ant
  - Crypto: Fireblocks, Circle, Chainalysis, Gemini, Bitso, Binance, Sei, Celestia, Flashbots, OtterSec, Halborn
  - Big tech: Netflix, Shopify, Pinterest, Segment, Meta, Docker, Red Hat, Reddit, Slack, Elastic, Fly.io, Canonical, Dropbox
- **Discussion sites**: practitioner threads come from Hacker News only. Reddit r/golang, Lobsters and X are not covered.
- **No transcripts**: YouTube talks were not transcribed. Talks are covered only where a written page exists (InfoQ, slides).
- **Official Go tooling** (go.dev blog, x/tools analyzers, `go fix` modernizers, the Go 1.27 goroutine leak profile) is out of scope for this page.
- **Internal practice**: none of these companies publishes its internal Go golangci config. Most "config" evidence comes from OSS repos and may differ from internal policy.

## Sources

Dates and authors are given inline in the company files.

- https://abseil.io/resources/swe-book/html/ch20.html
- https://americanexpress.io/choosing-go/
- https://americanexpress.io/go-at-american-express-today/
- https://antithesis.com/blog/2025/formance/
- https://arxiv.org/abs/2504.15637
- https://blog.allegro.tech/2017/07/golang-slices-gotcha.html
- https://blog.cloudflare.com/dns-parser-meet-go-fuzzer/
- https://blog.cybozu.io/entry/2021/02/26/081013
- https://blog.cybozu.io/entry/2025/04/14/100000
- https://blog.khanacademy.org/statically-typed-context-in-go/
- https://blog.kyash.co/entry/2023/12/11/101512
- https://blog.trailofbits.com/2025/12/31/detect-gos-silent-arithmetic-bugs-with-go-panikint/
- https://blog.trailofbits.com/2026/05/12/go-fuzzing-was-missing-half-the-toolkit.-we-forked-the-toolchain-to-fix-it./
- https://brandur.org/fragments/goroutine-leaks
- https://brandur.org/idempotency-keys
- https://cacm.acm.org/research/lessons-from-building-static-analysis-tools-at-google/
- https://developers.cyberagent.co.jp/blog/archives/47402/
- https://developers.cyberagent.co.jp/blog/archives/47920/
- https://developers.cyberagent.co.jp/blog/archives/54440/
- https://developers.cyberagent.co.jp/blog/archives/60265/
- https://developers.freee.co.jp/entry/go-feature-toggle-cleaning
- https://developers.soundcloud.com/blog/go-at-soundcloud
- https://discord.com/blog/why-discord-is-switching-from-go-to-rust
- https://docs.chain.link/cre/concepts/non-determinism-go
- https://docs.gitlab.com/development/go_guide/
- https://docs.monzo.com/
- https://engineering.block.xyz/blog/ai-assisted-development-at-block
- https://engineering.countingup.com/custom-go-vet/
- https://engineering.grab.com/debugging-high-latency-market-store
- https://engineering.mercari.com/blog/entry/2018-12-16-150000/
- https://engineering.mercari.com/blog/entry/20201203-basis-point/
- https://engineering.mercari.com/blog/entry/20220406-eea588f493/
- https://engineering.mercari.com/blog/entry/20260616-0f89ad4c7b/
- https://engineering.mercari.com/blog/entry/20260630-b22667b4d6/
- https://engineering.mercari.com/en/blog/entry/20251016-e2e-tests/
- https://engineering.razorpay.com/achieving-reliable-dual-writes-in-distributed-systems-cb9ff3b9bfc1
- https://github.com/maratori/golangci-lint-config
- https://github.com/moov-io/infra/blob/master/go/lint-project.sh
- https://go-kratos.dev/docs/intro/layout/
- https://increase.com/documentation/idempotency-keys
- https://konradreiche.com/blog/excessive-nil-pointer-checks-in-go/
- https://leonh.fr/posts/go-transaction-linter/
- https://lucumr.pocoo.org/2025/6/12/agentic-coding/
- https://medium.com/grafana-labs/flint-a-linter-setup-that-doesnt-slow-down-your-ai-agent-e3a85044c4c2
- https://medium.com/mercadolibre-tech/for-devs-by-devs-67a395a03c3f
- https://monzo.com/blog/2022/02/08/processing-payments-safely-at-scale
- https://monzo.com/blog/2022/02/18/how-we-calculate-balances
- https://monzo.com/blog/2022/09/29/migrating-our-monorepo-seamlessly-from-dep-to-go-modules
- https://monzo.com/blog/building-a-processing-system-for-international-payments
- https://monzo.com/blog/building-agent-chip
- https://product.st.inc/entry/2020/12/11/104554
- https://qntm.org/ratchet
- https://research.google/blog/accelerating-code-migrations-with-ai/
- https://research.google/blog/resolving-code-review-comments-with-ml/
- https://robinhood.com/us/en/careers/blog/customer-journey-the-first-principles-approach-to-sdlc/
- https://robinhood.com/us/en/careers/blog/security-review-at-the-speed-of-agents/
- https://speakerdeck.com/tenntenn/analysis-conn22
- https://spf13.com/p/go-the-agentic-language/
- https://stripe.com/blog/idempotency
- https://stripe.dev/blog/ledger-stripe-system-for-tracking-and-validating-money-movement
- https://stripe.dev/blog/minions-stripes-one-shot-end-to-end-coding-agents
- https://studygolang.com/articles/29922
- https://swet.dena.com/entry/2018/09/18/142413
- https://syntax.fm/show/944/is-coinbase-really-writing-half-their-code-with-ai/transcript
- https://tech.layerx.co.jp/entry/2023/11/29/132325
- https://techblog.lycorp.co.jp/ja/20251113c
- https://tenntenn.dev/ja/posts/called/
- https://threedots.tech/post/introducing-clean-architecture/
- https://www.adyen.com/knowledge-hub/mirroring-go-vuln-database-for-airgapped-ci-environment
- https://www.cncf.io/blog/2023/07/17/plaid-pain-free-deployments-at-global-scale/
- https://www.coinbase.com/blog/how-coinbase-built-a-governed-platform-for-internal-operations
- https://www.digitalocean.com/blog/cthulhu-organizing-go-code-in-a-scalable-repo
- https://www.infoq.com/articles/cassandra-kubernetes-microservices/
- https://www.infoq.com/presentations/monzo-microservices-devex/
- https://www.infoq.com/presentations/monzo-microservices/
- https://www.uber.com/blog/leakprof-featherlight-in-production-goroutine-leak-detection/
- https://www.uber.com/us/en/blog/continuous-deployment/
- https://www.uber.com/us/en/blog/go-monorepo-bazel/
- https://www.uber.com/us/en/blog/ureview/
- https://zerodha.tech/blog/being-future-ready-with-common-sense/

GitHub repositories and directories cited (beyond the URLs above):

- Analyzers and checkers: cockroachdb/cockroach pkg/testutils/lint/passes, hashicorp/vault tools/codechecker and tools/semgrep/ci, pingcap/tidb build/linter, mattermost/mattermost-govet, tailscale/tailscale cmd/vet, google/gvisor tools/checklocks, temporalio/sdk-go contrib/tools/workflowcheck, sourcegraph/sourcegraph-public-snapshot dev/linters, kubernetes-sigs/logtools, kubernetes-sigs/kube-api-linter, Khan/typed-context, OffchainLabs/prysm tools/analyzers, OffchainLabs/nitro linters, lightningnetwork/lnd tools/linters, ethereum-optimism/optimism linter/analyzers/bigint, cosmos/gosec, crypto-com/cosmos-sdk-codeql, trailofbits/semgrep-rules, trailofbits/go-panikint, trailofbits/gosentry, trailofbits/skills, authzed/spicedb tools/analyzers, github/gh-aw pkg/linters and .github/skills/pr-to-go-linter, leonhfr/transactioncheck, gcpug/zagane, gostaticanalysis/{skeleton,nilerr,called,testutil}, adamdecaf/xmlencoderclose, daisuzu/gsc, maranqz/gofactory, uber-go/{nilaway,goleak,guide,fx}, uber/piranha, uber-research/drfix, grafana/flint
- Service code and lint configs: formancehq/ledger, moov-io/infra, moov-io/ach, stripe/stripe-go, block/spirit, block/codecrucible, cashapp/hermit, brexhq/substation, form3tech-oss/f1, form3tech-oss/go-ci-fuzz, PaddleHQ/go-aws-ssm, qonto/standards-insights, thought-machine/please, monzo/typhon, monzo/terrors, mercari/go-bps, mercari/spanner-autoscaler, DataDog/datadog-agent, reddit/baseplate.go, twitchtv/twirp, yarpc/yarpc-go, flashbots/go-template, coinbase/salus, maratori/golangci-lint-config, samber/cc-skills-golang, spf13/go-skills, JetBrains/go-modern-guidelines, ardanlabs/service, ThreeDotsLabs/wild-workouts-go-ddd-example, roblaszczak/go-cleanarch, fe3dback/go-arch-lint, OpenPeeDeeP/depguard
- GitLab: gitlab.com/thorchain/thornode tools/analyze

Private, missing or moved: PaddleHQ/coding-standards (private); razorpay/outboxer (internal); CyberAgent/reminder-lint and CyberAgent/iotyper-lint (unpublished); orgs rappi, ramp, pismo, HalbornSecurity and anchorage (404); gvisor-dev/gvisor (moved to google/gvisor); uber-go/yarpc-go (moved to yarpc/yarpc-go); lyft/protoc-gen-validate (moved to bufbuild, archived).

## Sources not read

- https://www.form3.tech/blog/engineering
- https://engineering.upvest.co/posts/
- https://go.dev/solutions/capital-one and medium.com/capital-one-tech
- https://www.coinbase.com/blog/migrating-namespaces-from-self-hosted-temporal-to-temporal-cloud
- https://doublefree.dev/go-race-mutex-blindspot/ returns 404. Its HN thread (item 44724072) is cited instead.
- arXiv 2308.10613: only the abstract was read.
- The Mercari post on preventing Spanner session leaks with static analysis (cited in tenntenn's deck) and Grab's "taming the monorepo beast" (2025-09-16): no URL was found.
- YouTube talks were not transcribed.
