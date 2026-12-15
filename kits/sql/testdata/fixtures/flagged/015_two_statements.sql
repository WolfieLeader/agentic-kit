-- want: no-transaction
-- +goose NO TRANSACTION
-- +goose Up
SET lock_timeout = 0;
SET statement_timeout = 0;
CREATE INDEX CONCURRENTLY orders_ref_idx ON orders (ref);
CREATE INDEX CONCURRENTLY orders_made_idx ON orders (made);
