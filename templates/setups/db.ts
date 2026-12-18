// Copy-and-adapt PostgreSQL pool configuration for Drizzle ORM 1.0 (`drizzle-orm/postgres`).
//
// Important operational defaults (see atlases/picks/data-and-infra.md):
// 1. `drizzle-orm/postgres` defaults to `ssl: false` and `idleTimeoutMillis: 0` (never evict).
//    Always set both explicitly so production enforces TLS and releases idle connections.
// 2. On Cloudflare Workers with Hyperdrive: Hyperdrive recommends `pg` (`node-postgres`)
//    created per request rather than a long-lived global pool.

export interface PgPoolOptions {
  readonly connectionString: string;
  readonly requireTls: boolean;
  readonly maxConnections?: number;
  readonly idleTimeoutMillis?: number;
  readonly connectTimeoutMillis?: number;
  readonly acquireTimeoutMillis?: number;
}

export interface BuiltPgPoolConfig {
  readonly connectionString: string;
  readonly ssl: "verify-full" | false;
  readonly max: number;
  readonly idleTimeoutMillis: number;
  readonly connectTimeout: number;
  readonly acquireTimeoutMillis: number;
}

export function buildPgPoolConfig(options: PgPoolOptions): BuiltPgPoolConfig {
  if (options.connectionString.trim().length === 0) {
    throw new Error("DATABASE_URL is required to configure the PostgreSQL pool.");
  }

  return {
    connectionString: options.connectionString,
    ssl: options.requireTls ? "verify-full" : false,
    max: options.maxConnections ?? 10,
    idleTimeoutMillis: options.idleTimeoutMillis ?? 30_000,
    connectTimeout: options.connectTimeoutMillis ?? 10_000,
    acquireTimeoutMillis: options.acquireTimeoutMillis ?? 15_000,
  };
}
