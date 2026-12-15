-- postgres: 19
-- REPACK (CONCURRENTLY) alone in its file, for a project that declares 19.
-- +goose NO TRANSACTION
-- +goose Up
SET lock_timeout = 0;
SET statement_timeout = 0;
REPACK (CONCURRENTLY) orders;
