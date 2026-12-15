-- +goose Up
SET LOCAL lock_timeout = '1s';
SET LOCAL statement_timeout = '5s';
ALTER TABLE accounts VALIDATE CONSTRAINT accounts_name_nn;
ALTER TABLE accounts ALTER COLUMN name SET NOT NULL;
