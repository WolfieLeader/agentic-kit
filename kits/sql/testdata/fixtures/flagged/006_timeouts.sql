-- want: require-lock-timeout, require-statement-timeout
-- +goose Up
ALTER TABLE orders ADD COLUMN note text;
