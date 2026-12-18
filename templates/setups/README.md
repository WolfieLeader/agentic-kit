# Recommended Stack Setups

Copy-and-adapt golden-path starters matching [`packages/coding-kit/STACK.md`](../../packages/coding-kit/STACK.md) and [`kits/go/STACK.md`](../../kits/go/STACK.md).

Every TypeScript file here compiles cleanly under strict TypeScript 7 (`tsrs --noEmit`) with zero hidden assumptions.

| File | Stack piece | Highlights |
| --- | --- | --- |
| [`docker-compose.dev.yml`](docker-compose.dev.yml) | PostgreSQL 18 + Valkey 9.2 | Loopback-only ports (`127.0.0.1`), UTC timezone, healthchecks, `noeviction` vs `allkeys-lru` notes |
| [`drizzle.config.ts`](drizzle.config.ts) | Drizzle Kit 1.0 + `squawk` | PostgreSQL schema/migration layout + non-transactional `CONCURRENTLY` guidance |
| [`db.ts`](db.ts) | Drizzle 1.0 PostgreSQL pool | Explicit TLS (`verify-full` outside local dev), bounded `idleTimeoutMillis` & `connectTimeout`, Hyperdrive note |
| [`hono-service.ts`](hono-service.ts) | Hono 5 (+ optional Effect bridge) | Security headers, request timeout, structured error mapping, `/healthz` + `/readyz`, incremental Effect adapter |
| [`tanstack-start.ts`](tanstack-start.ts) | TanStack Start + Query + React 19 | Vite 8 plugin ordering with React Compiler & Tailwind 4, SSR `QueryClient` defaults |
| [`valkey.ts`](valkey.ts) | Valkey (`@valkey/valkey-glide` / `redis` v6) | Bounded request timeout, key-prefix isolation, fail-open cache helper, graceful shutdown hook |
| [`kits/go/templates/service/main.go.tmpl`](../../kits/go/templates/service/main.go.tmpl) | Go 1.27 service | `net/http` `ServeMux`, explicit `slog`, `signal.NotifyContext`, bounded HTTP timeouts, `pgxpool` + `valkey-go` hooks |
