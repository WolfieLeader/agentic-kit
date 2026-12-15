-- want: adding-field-with-default, adding-not-nullable-field, adding-required-field, adding-serial-primary-key-field, ban-alter-identity, ban-char-field, ban-drop-column, ban-drop-default, ban-drop-generated-expression, ban-drop-not-null, changing-column-type, prefer-bigint-over-int, prefer-bigint-over-smallint, prefer-identity, prefer-timestamp-tz, renaming-column, set-expression
-- +goose Up
SET LOCAL lock_timeout = '1s';
SET LOCAL statement_timeout = '5s';
ALTER TABLE accounts ADD COLUMN token uuid DEFAULT uuidv7();
ALTER TABLE accounts ALTER COLUMN email SET NOT NULL;
ALTER TABLE accounts ADD COLUMN plan text NOT NULL;
ALTER TABLE ledgers ADD COLUMN id serial PRIMARY KEY;
ALTER TABLE accounts ALTER COLUMN total SET EXPRESSION AS (price * 2);
ALTER TABLE accounts ALTER COLUMN id SET GENERATED ALWAYS;
CREATE TABLE codes (code char(4) PRIMARY KEY, n int, small smallint, made timestamp);
ALTER TABLE accounts DROP COLUMN nickname;
ALTER TABLE accounts ALTER COLUMN status DROP DEFAULT;
ALTER TABLE accounts ALTER COLUMN slug DROP EXPRESSION;
ALTER TABLE accounts ALTER COLUMN email DROP NOT NULL;
ALTER TABLE accounts ALTER COLUMN balance TYPE numeric(20, 2);
ALTER TABLE accounts RENAME COLUMN name TO full_name;
