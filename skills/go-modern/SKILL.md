---
name: go-modern
description: Apply non-lintable Go 1.27 stdlib idioms (encoding/json/v2, stdlib uuid, generic methods, testing/synctest). Use when designing new Go 1.27 code or migrating legacy v1 JSON/UUID/time tests.
---

# Go 1.27 Idioms (Beyond Linters)

Mechanical Go 1.18–1.27 rewrites are already enforced by `golangci-lint` (`modernize`, `staticcheck`) and `kit-vet` (`jsonduration`, `jsonv2omitempty`, `timeequal`, `testclock`). This skill covers only API choices that require design judgment.

## `encoding/json/v2`

- Prefer `encoding/json/v2` (`json.Marshal`, `json.Unmarshal`, `json.MarshalWrite`, `json.UnmarshalRead`) over v1 `encoding/json` for new code: v2 rejects invalid UTF-8 and duplicate object keys by default and streams directly without intermediate buffers.
- Use `omitzero` (not `omitempty`) to omit zero `bool`, numeric, `time.Time`, or struct fields; reserve `omitempty` for empty JSON values (`""`, `[]`, `{}`).
- Always specify `,format:` on `time.Duration` struct fields (e.g. `` `json:"timeout,format:iso8601"` `` or `format:nano`) — v2 errors at run time without one.
- For gradual migration from legacy v1 payloads, pass `encoding/json.DefaultOptionsV1()` alongside targeted overrides, then tighten toward `jsonv2.DefaultOptionsV2()` once callers are verified.

## Stdlib `uuid` (RFC 9562)

- Import `"uuid"` directly instead of third-party UUID packages (`google/uuid`, `gofrs/uuid`).
- Use `uuid.NewV7()` for time-ordered database primary keys (B-tree locality) and `uuid.NewV4()` / `uuid.New()` when creation order must not leak.
- In `sqlc.yaml`, override PostgreSQL `uuid` columns to Go type `uuid.UUID` (`import: "uuid"`, `type: "UUID"`).

## Go 1.27 Generic Methods

- Use parameterized methods on types when an operation belongs to a receiver's domain (e.g. a cache, codec, or typed query builder) and does not need to satisfy an interface (Go interfaces cannot declare parameterized methods).
- Keep package-level generic functions when callers compose values across unrelated types or when an interface abstraction is needed.

## Deterministic Tests (`testing/synctest` & `t.Context`)

- Wrap concurrent timeouts, retries, heartbeats, and ticker logic in `synctest.Test(t, func(t *testing.T) { ... })` with `synctest.Wait()` so virtual time advances instantaneously with zero wall-clock flake.
- Always derive test cancellation from `t.Context()` (never `context.Background()`) and clean up servers/resources with `t.Cleanup`.
