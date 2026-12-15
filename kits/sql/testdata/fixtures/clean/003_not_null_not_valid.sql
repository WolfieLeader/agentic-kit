-- PostgreSQL 18: a NOT NULL constraint added NOT VALID, and validated by the
-- next migration, 004.
-- +goose Up
SET LOCAL lock_timeout = '1s';
SET LOCAL statement_timeout = '5s';
ALTER TABLE accounts ADD CONSTRAINT accounts_email_nn NOT NULL email NOT VALID;
ALTER TABLE orders ADD CONSTRAINT orders_account_fk FOREIGN KEY (account_id) REFERENCES accounts (id) NOT VALID;
