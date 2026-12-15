-- want: prefer-repack
-- postgres: 19
-- +goose NO TRANSACTION
-- +goose Up
SET lock_timeout = '1s';
SET statement_timeout = '5s';
VACUUM FULL orders;
