-- A concurrent build alone in its file, with no timeout: one that stops the
-- build part way leaves an INVALID index behind.
-- +goose NO TRANSACTION
-- +goose Up
SET lock_timeout = 0;
SET statement_timeout = 0;
CREATE INDEX CONCURRENTLY orders_ref_idx ON orders (ref);
