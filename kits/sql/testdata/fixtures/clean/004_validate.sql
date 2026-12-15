-- +goose Up
SET LOCAL lock_timeout = '1s';
SET LOCAL statement_timeout = '5s';
ALTER TABLE accounts VALIDATE CONSTRAINT accounts_email_nn;
ALTER TABLE orders VALIDATE CONSTRAINT orders_account_fk;
