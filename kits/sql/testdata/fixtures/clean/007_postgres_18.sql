-- PostgreSQL 18: a time-ordered uuidv7() key on a new table, and a VIRTUAL
-- generated column, which adds without a rewrite.
-- +goose Up
SET LOCAL lock_timeout = '1s';
SET LOCAL statement_timeout = '5s';
CREATE TABLE events (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    price bigint NOT NULL
);
ALTER TABLE orders ADD COLUMN total_cents bigint GENERATED ALWAYS AS (price * 100) VIRTUAL;
ALTER TABLE orders ADD COLUMN note text;
