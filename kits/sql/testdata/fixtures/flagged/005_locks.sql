-- want: ban-detach-inheritance, ban-drop-index, require-concurrent-index-creation, require-concurrent-index-deletion, require-concurrent-partition-detach, require-concurrent-reindex
-- +goose Up
SET LOCAL lock_timeout = '1s';
SET LOCAL statement_timeout = '5s';
CREATE INDEX orders_ref_idx ON orders (ref);
DROP INDEX orders_old_idx;
REINDEX INDEX orders_ref_idx;
ALTER TABLE events DETACH PARTITION events_2025;
