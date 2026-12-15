-- want: ban-add-composite-attribute, ban-alter-database-options, ban-alter-extension, ban-alter-function-options, ban-alter-policy-condition, ban-alter-policy-roles, ban-alter-role-options, ban-alter-row-level-security, ban-alter-sequence-values, ban-alter-view-options, ban-detach-inheritance, ban-disable-trigger, ban-duplicate-column-assignments, ban-replica-identity, ban-revoke, ban-set-schema, identifier-too-long, renaming-object, renaming-table
-- +goose Up
SET LOCAL lock_timeout = '1s';
SET LOCAL statement_timeout = '5s';
ALTER TYPE address ADD ATTRIBUTE zip text;
ALTER DATABASE app SET work_mem = '64MB';
ALTER EXTENSION citext UPDATE;
ALTER FUNCTION total(bigint) SECURITY DEFINER;
ALTER POLICY own_rows ON orders USING (true);
ALTER POLICY own_rows ON orders TO PUBLIC;
ALTER ROLE app SUPERUSER;
ALTER TABLE orders DISABLE ROW LEVEL SECURITY;
ALTER SEQUENCE order_numbers RESTART WITH 1;
ALTER VIEW active_orders SET (security_barrier = false);
ALTER TABLE orders_2026 NO INHERIT orders;
ALTER TABLE orders DISABLE TRIGGER orders_touch;
UPDATE orders SET status = 'open', status = 'closed' WHERE id = 1;
ALTER TABLE orders REPLICA IDENTITY FULL;
REVOKE SELECT ON orders FROM reporting;
ALTER TABLE orders SET SCHEMA archive;
CREATE TABLE a_table_whose_name_is_longer_than_postgres_keeps_sixty_three_bytes (id bigint PRIMARY KEY);
ALTER INDEX orders_ref_idx RENAME TO orders_reference_idx;
ALTER TABLE invoices RENAME TO bills;
