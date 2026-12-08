# Data store and API clients

This file covers published lint rules, analyzers, wrappers and documented client pitfalls for Kafka and NATS, Valkey and Redis, DynamoDB and the AWS SDK, and webhooks and third-party APIs. Sources were read on 2026-11-10. Go clients come first; a JavaScript library appears only where it is the public check or wrapper for the same pitfall.

## Kafka and NATS

No Semgrep, CodeQL or go/analysis rule for franz-go, sarama or nats.go was found. The teams and projects below prevent client bugs in two ways: a wrapper that owns the client (Cloudflare, Uber, Monzo, Grab, Agoda, Pinterest), or a few import or symbol bans (Grafana Mimir's faillint, spinifex's forbidigo).

### Sources

| Who | Link | Date | Quote | Mechanism |
| --- | --- | --- | --- | --- |
| Grafana Mimir (AGPL-3.0, 5.3k★) | github.com/grafana/mimir/blob/4cdfd39/Makefile L408-435; PR #10101 | merged 2024-12-06 | "We don't use topic auto-creation because we don't control the num.partitions." | faillint bans `kgo.{AllowAutoTopicCreation}` |
| Grafana Mimir | pkg/storage/ingest/writer_client.go | main 2026-11-09 | "With the default config it would retry infinitely." | wrapper sets `RecordRetries`, `RecordDeliveryTimeout` and acks=all; avoided `MaxBufferedBytes` because of franz-go #777 (fixed in v1.17.1) |
| Grafana Loki (AGPL-3.0) | pkg/kafka/partition/reader.go L203-213 | main 2026-11-09 | `fetches.EachError(...)` returns "fetch errors" before any record is used | wrapper code shape; no Kafka lint in .golangci.yml |
| Grafana Tempo | Makefile, .golangci | main 2026-11-09 | (no Kafka rule found) | none |
| CockroachDB (CSL, NOASSERTION) | pkg/ccl/changefeedccl/sink_kafka_v2.go L309-313 | master 2026-11-06 | "KafkaClientV2 is a small interface restricting the functionality in *kgo.Client" | narrow interface; `ProduceSync(...).FirstErr()` checked; no Kafka rule in lint_test.go |
| Redpanda Connect (mixed licence, no SPDX) | internal/impl/kafka/franz_reader_ordered.go L329-337, commit 7057e7c | 2026-06-02 | "a late MarkCommitRecords here would silently re-insert it ... causing data loss" | wrapper (revoked flag under a mutex); its ruleguard file has no Kafka rules |
| Watermill (MIT, 9.9k★) | message/router.go L23-28; message/pubsub.go L30 | master 1911646 | "To receive the next message, `Ack()` must be called" / "When HandlerFunc returns error, msg.Nack() is called." | wrapper type: the handler's return value is the ack |
| franz-go godoc (BSD-3) | pkg.go.dev/github.com/twmb/franz-go/pkg/kgo; config.go L1997, L2346; client.go L1378 | v1.22.3, 2026-11-09 | "It is important to check all partition errors in the returned fetches." | docs only; repo ships no user lint |
| franz-go CHANGELOG | CHANGELOG.md L202, L1270 | v1.22.0 2026-09-18; v1.20.0 2025-10-16 | "`ConsumeResetOffset` defaults to `RewindOffset(time.Minute)`"; "lingers by default for 10ms" | docs |
| librdkafka | CONFIGURATION.md `partitioner` | master | "`consistent_random` - CRC32 hash of key" is the default | config |
| Cloudflare | blog.cloudflare.com/using-apache-kafka-to-process-1-trillion-messages | 2022-07-19 | "only allow one proto message per topic ... enforced by the Messagebus-Client" | wrapper plus prototool in CI |
| Cloudflare | blog.cloudflare.com/intelligent-automatic-restarts-for-unhealthy-kafka-consumers | 2023-01-24 | "If the value for the committed offset has not changed since the last run of the health check, fail liveness probe." | liveness probe in the library |
| Uber | uber.com/blog/kafka-async-queuing-with-consumer-proxy | 2021-08-31 | "only commits to Kafka when all previous messages have been acknowledged" | push proxy replaces the client |
| uber-go/kafka-client (MIT, archived) | README | archived | "Competing consumer semantics with dead letter queue (DLQ)" | wrapper: every topic config carries a DLQ |
| Monzo | monzo.com/blog/how-we-built-a-queue-on-top-of-kafka | 2024-01-25 | "Any invalid combination in options results in a compile error." | generated typed consumer API |
| Grab | engineering.grab.com/zero-traffic-cost | 2023-07-07 | the SDK "streamlines how service teams ... utilise Coban Kafka clusters" | SDK sets `client.rack` (cross-AZ cost) |
| Agoda | medium.com/agoda-engineering/...1d6c3f4a7ad1 | 2023-09-18 | "our client libs can enforce AVRO serialization of ALL events" | wrapper plus schema registry |
| Pinterest PSC (Apache-2.0) | medium.com/pinterest-engineering/...64ae2e721daa | 2023-11-07 | ">80% reduction in Flink application restarts caused by remediable client exceptions" | wrapper with platform-owned config |
| Zalando guidelines (CC-BY-4.0) | zalando/restful-api-guidelines chapters/events.adoc | main 19a1905 | "{MUST} be robust against duplicates when consuming events" | review checklist; Zally has no event rules |
| mulgadc/spinifex (AGPL-3.0, 413★) | .golangci.yml L100-105 | pushed 2026-11-09 | "legacy nc.JetStream() is superseded; construct with jetstream.New(nc)." | forbidigo `analyze-types` |
| nats.go (Apache-2.0) | js.go; jetstream/message.go | main 4880fb8 | "JetStreamContext is part of legacy API" (no `Deprecated:` tag) | docs only; SA1019 will not fire |
| Synadia Insights | synadia.com/insights/checks/nats-workqueue-discard-new-with-aggressive-consumer-settings | undated | "This is silent data loss." | automated config checker |
| Conduktor Gateway | conduktor/conduktor-gateway-demos audit/Readme.md | main 1b18679 | "invalid value for 'acks': 1. Valid value is one of the values: -1." | proxy policy (commercial) |
| Small repos (0–6★) | smallnest/matex, bricerising/rising-intelligence | various | "use pkg/core/kafka"; "App code must use ... transport interfaces instead of kafkajs directly." | depguard; ESLint `no-restricted-imports` |

### Client pitfalls

#### franz-go

Latest release: v1.22.3, tagged 2026-11-09.

| Pitfall | Source |
| --- | --- |
| `TransactionalID` and `AllowIdempotentProduceCancellation` ("may land on the broker twice") | godoc |
| Only the first record's ctx in a batch is checked | godoc Produce |
| Delivery is unbounded by default (`RecordRetries`, `RecordDeliveryTimeout`) | godoc; Mimir comment |
| Linger default became 10 ms in v1.20.0 | CHANGELOG |
| Close without Flush fails buffered records with `ErrClientClosed` | source client.go |
| Topic auto-creation picks the wrong partition count | Mimir #10101 |
| `GreedyAutoCommit` ("may result in message loss"); `DisableIdempotentWrite`, `NoAck` and `LeaderAck`, each of which undoes a safe default | godoc |
| Ignoring `fetches.Errors()`, since errors and records arrive together | godoc; twmb #1215 (2026-01-12) |
| Auto-commit commits the *previous* poll, so goroutine hand-off commits unprocessed records | godoc config.go L1997 |
| `MarkCommitRecords` is a no-op without `AutoCommitMarks` | source; twmb #598 |
| Late mark after revoke re-inserts the partition, and the next auto-commit skips records | Redpanda Connect 7057e7c |
| `DisableAutoCommit` without a revoke commit lets "member A ... rewind member B's commit" | godoc L2346 |
| Overriding `OnPartitionsRevoked` drops the final commit on Close | godoc client.go L1378 |
| `CommitOffsets` needs Offset+1; out-of-order `CommitRecords` rewinds | twmb #443; godoc |
| `ConsumeResetOffset` default changed in v1.22.0 | CHANGELOG L202 |
| `BlockRebalanceOnPoll` without `AllowRebalance` hangs Close | godoc; twmb #753 |
| Close/LeaveGroup inside `OnPartitions*` deadlocks | godoc |
| Blocking Produce/Flush inside a promise deadlocks | godoc Produce |
| `ProduceSync` result dropped; `Produce(..., nil)` swallows errors | godoc; source |
| `ConsumeRegex` loads all topics on every metadata request | godoc |
| The godoc forbids mutating a `StringRecord` | godoc |
| Topic recreation is a hard failure since v1.22.0 | CHANGELOG |
| franz-go hashes keys with murmur2, while librdkafka-based clients default to `consistent_random` (CRC32), so the same key can land on different partitions | librdkafka CONFIGURATION.md; franz-go partitioner.go |

### Coverage limits

- No named-company postmortem was found for these Kafka bugs: auto-commit-before-processing loss, acks=1 loss, missing-key ordering, or a slow-handler rebalance storm. Uber mentions a "rebalance storm" from rolling restarts but gives no incident.
- None of the wrapper posts above cites an incident.
- Grafana Mimir's `AllowAutoTopicCreation` ban is the only public franz-go symbol ban found.
- Sonar rules were not checked. No public ruleguard rule for Kafka clients was found; the search was not exhaustive.
- The CockroachDB licence is the CockroachDB Software License, which GitHub reports as NOASSERTION. The Redpanda Connect licence is mixed per directory.

## Valkey and Redis

No Redis lint rule for application code was found: Semgrep's registry has only Terraform rules (auth, TLS, backups), and no ESLint plugin or go-redis/valkey-go ruleguard rule turned up. The projects below ship a wrapper that owns the client, plus a few bans and test-time checks: GitLab's cop, cluster validator and N+1 recorder, Discourse's namespace wrapper, Sourcegraph's `KeyValue` interface and Mattermost's named cache.

### Sources

GitHub facts were read on 2026-11-10. "Date" is the last commit on the file unless stated otherwise.

| Who | Link | Date | Exact quote | Mechanism | Licence |
| --- | --- | --- | --- | --- | --- |
| GitLab | gitlabhq/gitlabhq `rubocop/cop/gitlab/avoid_rails_cache_delete_matched.rb` (24.5k★) | 2026-02-02 | "`Rails.cache.delete_matched` scans the entire Redis cluster to find keys matching the pattern, which can cause severe performance issues, timeouts, and production incidents" | custom RuboCop cop, enabled in `.rubocop.yml:1403` and excluded for specs | MIT outside `ee/` |
| GitLab | `rubocop/cop/redis_queue_usage.rb`, `rubocop/cop/sidekiq_redis_call.rb` | 2025-08-04 | "Gitlab::Redis::Queues should only be used by Sidekiq initializers"; "Refrain from directly using Sidekiq.redis" | cop that confines a client to one owner | MIT outside `ee/` |
| GitLab | `lib/gitlab/instrumentation/redis_cluster_validator.rb` + `doc/development/redis.md` | since 2020-06-24; doc 2026-09-04 | "we validate this in the development and test environments with the `RedisClusterValidator`"; it raises `CrossSlotError` | runtime check in dev/test | MIT outside `ee/` |
| GitLab | `doc/development/redis.md` | 2026-09-04 | "Ensure you always set a TTL for keys when using this class as it does not set a default TTL"; "keys should always be globally unique across all categories"; `RedisCommands::Recorder` "for detecting Redis N+1 calls problem from tests" | doc + test helper | MIT outside `ee/` |
| Discourse | discourse/discourse `lib/discourse_redis.rb` (48k★) | 2026-02-19 | "A wrapper around redis that namespaces keys with the current site id"; `keys` and `scan_each` prefix the pattern too | wrapper | GPL-2.0 |
| Sourcegraph | sourcegraph-public-snapshot `internal/redispool/keyvalue.go` (archived) | 2024-08-14 | "KeyValue is a key value store modeled after the most common usage we have of redis"; `WithPrefix` "prefixes all keys with 'prefix:'"; `Keys` "should not be run over large keyspaces" | narrow interface wrapper; no depguard ban found in `dev/linters/depguard` | NOASSERTION |
| Mattermost | mattermost/mattermost `server/platform/services/cache/redis.go` (rueidis v1.0.79) | 2026-06-09 | `NewRedis` returns "no name specified for cache"; every key is `r.name + ":" + key` | wrapper forces a prefix; every call uses `context.Background()`, and `ttl <= 0` silently stores with no expiry | NOASSERTION |
| SpiceDB | authzed/spicedb `tools/analyzers/singleflightcheck` | — | "reports uses of golang.org/x/sync/singleflight.Group.Do in functions that have a context.Context parameter" | custom analyzer | Apache-2.0 |
| Redis docs | redis.io/docs/latest/develop/clients/patterns/distributed-locks/ | undated, fetched 2026-11-10 | "This value must be unique across all clients and all lock requests"; "Using just DEL is not safe as a client may remove another client's lock"; "You should implement fencing tokens" | pattern | n/a |
| Martin Kleppmann | martin.kleppmann.com/2016/02/08/how-to-do-distributed-locking.html | 2016-02-08 | "you need to include a fencing token with every write request to the storage service"; "if you need locks for correctness, please don't use Redlock" | essay | n/a |
| antirez | antirez.com/news/101 "Is Redlock safe?" | undated (the page shows a relative date) | "a unique identifier for each lock can be used for the same goals, but is much more practical" | essay | n/a |
| Valkey | valkey-io/valkey release 9.0.0-rc1 | 2025-08-14 | "Add DELIFEQ command" | server feature | BSD-3 |
| Valkey docs | valkey.io/topics/eval-intro/ | fetched 2026-11-10 | "all names of keys that a script accesses must be explicitly provided as input key arguments"; "Scripts should never access keys with programmatically-generated names" | doc | n/a |
| Valkey docs | valkey.io/commands/keys/ | fetched 2026-11-10 | "Don't use `KEYS` in your regular application code." ACL: `@dangerous @keyspace @read @slow` | doc | n/a |
| AWS | docs.aws.amazon.com/AmazonElastiCache/latest/dg/Clusters.RBAC.html | fetched 2026-11-10 | example `on ~app::* -@all +@read`; "Assign the user group to a cache that has in-transit encryption enabled" | server ACL | n/a |
| AWS | …/dg/ParameterGroups.Engine.html | fetched 2026-11-10 | `maxmemory-policy` "Default: volatile-lru" | config default | n/a |
| AWS | …/dg/BestPractices.Clients.Redis.LuaScripts.html | fetched 2026-11-10 | "as soon as the Lua script performs a write operation, it becomes unkillable and must run to completion" | doc | n/a |
| Redis | redis.io/learn/howtos/antipatterns | 2026-02-25, upd. 2026-05-21 | "it is recommended to set TTLs on all caching keys"; "when we use commands that delete or overwrite the contents of the key, it will clear the timeout" | doc | n/a |
| Twilio | twilio.com/en-us/blog/…/billing-incident-post-mortem… | 2013-07-23 | "Twilio's billing system uses an in-memory Redis cluster to store in-flight account balances"; fix: "if billing balances don't exist or cannot be written, the system will not suspend accounts or charge credit cards" | incident → fail-closed rule | n/a |
| Grab | engineering.grab.com/preventing-pipeline-calls-from-crashing-redis-clusters | 2019-05-05 | "a single error in all cmds could cause the entire pipeline to fail"; suggests to "check for errors on individual queries" | incident → wrapper advice | n/a |
| valkey-go | valkey-io/valkey-go README (695★, Apache-2.0, pushed 2026-11-07) | 2026-11-07 | "You SHOULD NOT reuse the command … because it has been recycled"; "Write commands can set Retryable … only use this feature with idempotent operations"; "a dedicated connection should be used" for WATCH/MULTI/EXEC | maintainer doc | Apache-2.0 |
| valkey-go | `valkeylock/README.md` | 2025-12-16 | "Use KeyMajority=1 if you have only one Valkey instance. Also make sure that all your `Locker`s share the same KeyMajority."; default `KeyValidity: 5s`. No fencing token in `lock.go` | library | Apache-2.0 |
| rueidis maintainer | redis/rueidis#534 (comment by rueian) | 2024-04-18 | invalidations arrive "after command replies, resulting in a `client.Do(ctx, client.B().Set()...)` call to return first and leave the local cache staled" | issue | n/a |
| rueidis | redis/rueidis PR #1010 (merged 2026-08-31) | 2026-08-31 | "`CacheAsideClient.Get` can return `context.Canceled` while a side-effecting lock command is still queued" | fix | Apache-2.0 |
| Semgrep | semgrep/semgrep-rules tree (develop) | pushed 2026-11-05 | Redis/ElastiCache rules are only Terraform: `aws-elasticache-automatic-backup-not-enabled`, Azure non-SSL port, GCP auth/in-transit | stock rules (infra only) | NOASSERTION |
| go-redis | redis/go-redis `internal/customvet/checks/setval` | — | "find Cmder types that are missing a SetVal method" | analyzer for the library itself, not for users | BSD-2 |

### Client pitfalls

#### valkey-go

| Pitfall | Source |
| --- | --- |
| SET with no expiry, or `SET XX`, which clears the TTL | builder `gen_string.go:2043`, anti-patterns doc |
| Lock via `SETNX` then `EXPIRE` (crash between them = lock forever) | builder `Setnx()` at `gen_string.go:2089` |
| `KEYS`, `FLUSHALL`, `FLUSHDB` in app code | Valkey KEYS doc |
| No ctx deadline: a call waits for `ConnWriteTimeout` (default `KeepAlive × 10`, about 10 s) | `valkey.go:225-231` |
| Reusing a built command after `Do` (recycled to `sync.Pool`) | README |
| `valkey.Nil` treated as an error, or ignored so a miss looks like a hit | README `IsValkeyNil` |
| `DoCache` read-your-writes gap: a GET right after SET can return the old value | rueidis#534 |
| `ToRetryable()` on a non-idempotent write (the write can run twice) | README |
| A canceled or timed-out ctx does not mean the command did not run | rueidis PR #1010 |
| WATCH/MULTI on a shared pipelined connection: EXEC may not fail as expected | README CAS section |
| Lua via raw `EVAL` strings; keys built inside the script | Valkey eval-intro |
| `valkeylock` with the default `KeyMajority: 2` on one node; no fencing | valkeylock README |

### Coverage limits

- No company postmortem blaming `KEYS` was found. GitLab's cop text says "production incidents" without a link.
- No public Redis lint rule or wrapper was found for Shopify, Uber, Twitter/X, Discord, Cloudflare, Pinterest, Stripe, Slack or Instacart.
- The search of `.golangci.yml` files for Redis bans is incomplete.
- Whether valkey-go carries every rueidis fix, such as PR #1010, was not checked.

## DynamoDB and the AWS SDK

Source ids in the table below are not consecutive.

No DynamoDB lint plugin was found. npm has no `eslint-plugin-aws-sdk`, `eslint-plugin-dynamodb` or `eslint-plugin-aws` (registry 404, 2026-11-10), and the semgrep registry has one DynamoDB rule, an injection rule. The projects below use a wrapper that makes the safe call the only call (ElectroDB `create`/`patch`, Powertools idempotency, Teleport's DynamoDB backend), and atmos confines `aws-sdk-go-v2` imports with depguard.

### Sources

| # | Who | Link | Date | Quote | Mechanism |
| --- | --- | --- | --- | --- | --- |
| S1 | AWS DynamoDB guide | https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/bp-query-scan.html | fetched 2026-11-10 | "If possible, you should avoid using a `Scan` operation on a large table or index with a filter that removes many results." | guidance |
| S6 | AWS BatchWriteItem API | https://docs.aws.amazon.com/amazondynamodb/latest/APIReference/API_BatchWriteItem.html | fetched 2026-11-10 | "*we strongly recommend that you use an exponential backoff algorithm*" | guidance |
| S7 | AWS PutItem / UpdateItem API | https://docs.aws.amazon.com/amazondynamodb/latest/APIReference/API_UpdateItem.html | fetched 2026-11-10 | UpdateItem: "Edits an existing item's attributes, or adds a new item to the table if it does not already exist." PutItem: "the new item completely replaces the existing item." | guidance |
| S8 | AWS TTL | https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/TTL.html | fetched 2026-11-10 | "Items with a TTL attribute that is not a Number type are ignored by the TTL process." "Use filter expressions to remove expired items from Scan and Query results." | guidance |
| S9 | AWS expression names | https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Expressions.ExpressionAttributeNames.html | fetched 2026-11-10 | "If an attribute name begins with a number, contains a space or contains a reserved word, you *must* use an expression attribute name" | guidance |
| S10 | AWS GSI / partitions | https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/GSI.html ; .../bp-partition-key-design.html | fetched 2026-11-10 | GSIs are "updated asynchronously, using an eventually consistent model"; each partition: "3,000 read units per second and 1,000 write units per second" | guidance |
| S11 | AWS SDK for Go v2 guide | https://docs.aws.amazon.com/sdk-for-go/v2/developer-guide/configure-retries-timeouts.html | fetched 2026-11-10 | "You use the context package to set timeouts or deadlines"; default "Max Number of Attempts 3"; `AddWithMaxAttempts(..., 0)` "may result in runaway workloads" | guidance |
| S12 | aws/aws-sdk-go-v2 attributevalue (Apache-2.0, 3,686 stars) | `feature/dynamodb/attributevalue/encode.go:101-174` @b7336f3fad | 2026-10-14 | "The `time.Time` type is marshaled as `time.RFC3339Nano` format."; unixtime zero "is not 0 seconds ... but -62135596800"; "A nil value encodes as the AttributeValue NULL value unless `omitempty`" | source docs |
| S13 | aws-sdk-go-v2 expression | `feature/dynamodb/expression/doc.go:40-46` | 2026-11-10 | "all item attribute names and values are aliased"; without Names()/Values() "the DynamoDB operation will run into a logic error" | wrapper type |
| S16 | gravitational/teleport DynamoDB backend (AGPL-3.0) | `lib/backend/dynamo/dynamodbbk.go:598-600, 685-715, 1162-1169` @3a321a1b55 | 2026-07-02 | "filter out expired items, otherwise they might show up in the query"; BatchWrite retry uses `NewExponentialDriver` + `FullJitter`; create = `attribute_not_exists(FullPath) OR Expires < :now` | wrapper |
| S17 | cloudposse/atmos (Apache-2.0, 1,418 stars) | `.golangci.yml` depguard @90648de78e | 2026-10-28 | "AWS SDK imports forbidden in provider-agnostic auth code; use pkg/auth/providers/aws/ ..." | stock linter (depguard) |
| S18 | semgrep/semgrep-rules (Semgrep Rules License v1.0) | `javascript/aws-lambda/security/dynamodb-request-object.yaml` | 2023-03-17 | "This could lead to NoSQL injection if the variable is user-controlled" | semgrep (taint, Lambda `exports.handler` only) |
| S19 | bridgecrewio/checkov (Apache-2.0) | `checkov/terraform/checks/resource/aws/DynamodbRecovery.py` | 2026-11-10 | "Ensure DynamoDB point in time recovery (backup) is enabled" (CKV_AWS_28); CKV_AWS_119 for KMS CMK. No DynamoDB deletion-protection check in the tree. | IaC check |
| S20 | AWS S3 presigned URLs | https://docs.aws.amazon.com/AmazonS3/latest/userguide/using-presigned-url.html | fetched 2026-11-10 | "If you created a presigned URL using a temporary credential, the URL expires when the credential expires." | guidance |
| S21 | AWS Firehose PutRecordBatch | https://docs.aws.amazon.com/firehose/latest/APIReference/API_PutRecordBatch.html | fetched 2026-11-10 | "Even if the PutRecordBatch call succeeds, the value of `FailedPutCount` may be greater than 0" | guidance |
| S22 | AWS Lambda best practices | https://docs.aws.amazon.com/lambda/latest/dg/best-practices.html | fetched 2026-11-10 | "Initialize SDK clients and database connections outside of the function handler" | guidance |
| S23 | npm registry | https://registry.npmjs.org/eslint-plugin-aws-sdk (and `-dynamodb`, `-aws`, `-aws-sdk-v3`) | 2026-11-10 | "Not found" for all four | absence |

### Client pitfalls

#### aws-sdk-go-v2 (service/dynamodb, feature/dynamodb/attributevalue)

| Pitfall | Source |
| --- | --- |
| `time.Time` marshals as a string, so TTL ignores it; `unixtime` turns a zero time into -62135596800 | S8, S12 |
| `omitempty` drops a zero number. A nil pointer without `omitempty` writes NULL, which breaks a GSI key attribute. | S12 |
| Hand-written expressions hit reserved words | S9, S13 |
| Builder output used without `expr.Names()`/`expr.Values()` | S13 |
| No deadline unless ctx carries one | S11 |
| `retry.AddWithMaxAttempts(r, 0)` means infinite retries | S11 |
| `BatchWriteItem` `UnprocessedItems` and `BatchGetItem` `UnprocessedKeys` are partial failures, not errors | S6 |

#### Other AWS services

- S3 presigned URLs created with a temporary credential expire when the credential expires (S20).
- A Firehose `PutRecordBatch` call can succeed while `FailedPutCount` is greater than 0 (S21).

### Coverage limits

- No post about a DynamoDB lint rule or check was found from Duolingo, Disney+, Zalando, Lyft, Airbnb or Datadog. Segment's "million-dollar engineering problem" post (hot partitions) now redirects to a Twilio page and was not quoted.
- Alex DeBrie's posts on condition expressions and filter expressions were not quoted. The DynamoDB Book was not checked.
- Trek10, dynamoose and dynamodb-toolbox were not read in depth (dynamodb-toolbox: MIT, 2,001 stars, pushed 2026-11-07).
- No public ruleguard or semgrep rule for Scan bans, pagination or `ConditionExpression` was found.

## Webhooks and third-party APIs

No public lint rule for third-party API calls or webhook receivers was found (see Coverage limits). The enforced wrappers found are GitLab's `Gitlab::HTTP` with a RuboCop cop, Twilio's `webhook()`, Octokit's `verifyAndReceive`, Standard Webhooks' `verify()`, and Stripe's smokescreen as an egress proxy.

### Sources

Dates are the page's date when shown, otherwise the access date (2026-11-10).

| # | Who | Link | Date | Quote | Mechanism |
| --- | --- | --- | --- | --- | --- |
| 1 | Stripe docs | https://docs.stripe.com/webhooks | accessed 2026-11-10 | "Stripe requires the raw body of the request to perform signature verification." | docs |
| 2 | Stripe docs | same | same | "Don't use a tolerance value of `0`. Using a tolerance value of `0` disables the recency check entirely." | docs |
| 3 | Stripe docs | same | same | "You can guard against duplicated event receipts by logging the event IDs you've processed" | docs |
| 4 | Stripe docs | same | same | "Quickly returns a successful status code (`2xx`) before any complex logic that might cause a timeout." | docs |
| 5 | stripe-node (MIT, 4.5k stars) | github.com/stripe/stripe-node `src/Webhooks.ts` @ dacc716 | pushed 2026-11-09 | "Webhook payload must be provided as a string or a Buffer ... representing the *raw* request body." `DEFAULT_TOLERANCE: 300` | wrapper (runtime check) |
| 6 | stripe-node | `src/RequestSender.ts` @ dacc716 | same | "Key every POST, including when maxNetworkRetries is 0." Retries on 409, >=500, obeys `stripe-should-retry` | wrapper |
| 7 | stripe-go (MIT, 2.6k stars) | github.com/stripe/stripe-go `stripe.go` @ 2e403fa | pushed 2026-11-09 | `else if isHTTPWriteMethod(method) { req.Header.Add("Idempotency-Key", NewIdempotencyKey()) }`; "response not known to be safe for retry" | wrapper |
| 8 | stripe-go | `webhook/client.go` @ 2e403fa | same | "DefaultTolerance indicates that signatures older than this will be rejected"; `IgnoreAPIVersionMismatch` | wrapper |
| 9 | Standard Webhooks (Apache-2.0, 1.8k stars) | github.com/standard-webhooks/standard-webhooks `spec/standard-webhooks.md` @ ab68441 | 2026-10-30 | "use a constant time comparison function"; "Use the `webhook-id` header as an idempotency key" | spec |
| 10 | Standard Webhooks JS lib | `libraries/javascript/src/index.ts` | same | `WEBHOOK_TOLERANCE_IN_SECONDS = 5 * 60`; `verify()` returns "JSON-parsed input data" | wrapper |
| 11 | GitHub docs | https://docs.github.com/en/webhooks/using-webhooks/validating-webhook-deliveries | accessed | "Never use a plain `==` operator." | docs |
| 12 | GitHub docs | https://docs.github.com/en/webhooks/using-webhooks/best-practices-for-using-webhooks | accessed | "To protect against replay attacks, you can use the `X-GitHub-Delivery` header"; "respond with a 2XX response within 10 seconds" | docs |
| 13 | Octokit (MIT) | github.com/octokit/webhooks.js README | pushed 2026-11-06 | `webhooks.verifyAndReceive({ id, name, payload, signature })` | wrapper |
| 14 | Shopify docs | https://shopify.dev/docs/apps/build/webhooks/ignore-duplicates | accessed | "use the `X-Shopify-Webhook-Id` header to detect and skip duplicates" | docs |
| 15 | Adyen docs | https://docs.adyen.com/development-resources/webhooks/handle-webhook-events | accessed | "Store the webhook message in your database or a queue so you can process it later."; duplicates "have the same values in the eventCode and pspReference fields" | docs |
| 16 | Square API ref | https://developer.squareup.com/reference/square/payments-api/create-payment | accessed | `idempotency_key` marked Required: "A unique string that identifies this `CreatePayment` request." | API type |
| 17 | Twilio docs | https://www.twilio.com/docs/usage/webhooks/webhooks-security | accessed | "Don't implement your own signature validation." | docs |
| 18 | twilio-node (MIT) | github.com/twilio/twilio-node `src/webhooks/webhooks.ts` | pushed 2026-11-06 | "If there is no configured auth token and validate=true, this is an error condition, so we will return a 500." | wrapper (fails closed) |
| 19 | GHSA-xff3-5c9p-2mr4 / CVE-2026-41432 (QuantumNous new-api, Go) | https://github.com/advisories/GHSA-xff3-5c9p-2mr4 | 2026-04-24 | "The Stripe webhook endpoint does not reject requests when `StripeWebhookSecret` is empty (the default)." | incident |
| 20 | GHSA-jf52-3f2h-h9j5 / CVE-2026-21894 (n8n) | https://github.com/advisories/GHSA-jf52-3f2h-h9j5 | 2026-01-07 | "incoming webhook requests were not verified against this secret" | incident |
| 21 | GitLab (gitlabhq mirror) | github.com/gitlabhq/gitlabhq `rubocop/cop/gitlab/httparty.rb` @ d7b9a61 | pushed 2026-10-23 | "Avoid calling `HTTParty` directly. Instead, use the Gitlab::HTTP wrapper." Wrapper sets open 10 s, read 20 s, write 30 s and the local-request block | lint + wrapper |
| 22 | Stripe smokescreen (MIT, 1.4k stars) | github.com/stripe/smokescreen README | pushed 2026-11-07 | "ensures that it is a publicly routable IP address ... This prevents a class of attacks where ... our own webhooks infrastructure is used to scan Stripe's internal network." | egress proxy |
| 23 | eslint-plugin-security (Apache-2.0, 2.4k stars) | github.com/eslint-community/eslint-plugin-security `rules/detect-possible-timing-attacks.js` | pushed 2026-10-30 | "Detects insecure comparisons (`==`, `!=`, `!==` and `===`)" on names like `secret`, `token`, `hash` | stock lint rule |

### Coverage limits

- No public lint rule was found for third-party API calls. Searches of `semgrep/semgrep-rules`, GitHub code search and the web found none for "idempotency key required", "verify before parse" or "tolerance 0". Semgrep's registry has only secret detectors for Stripe (`detected-stripe-api-key.yaml`) and Slack webhooks.
- No public post-mortem that led to a lint check for webhook handling was found. The two GHSA advisories in the table are the closest incidents.
- Shopify app wrappers (`authenticate.webhook`) and Adyen's HMAC validator class were not checked in source.
