-- want: ban-alter-system-options
-- +goose NO TRANSACTION
-- +goose Up
SET lock_timeout = '1s';
SET statement_timeout = '5s';
ALTER SYSTEM SET work_mem = '64MB';
