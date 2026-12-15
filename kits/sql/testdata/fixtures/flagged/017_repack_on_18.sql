-- want: postgres-19
-- +goose NO TRANSACTION
-- +goose Up
SET lock_timeout = 0;
SET statement_timeout = 0;
REPACK (CONCURRENTLY) orders;
