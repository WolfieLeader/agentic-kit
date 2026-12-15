-- want: ban-drop-database
-- +goose NO TRANSACTION
-- +goose Up
SET lock_timeout = '1s';
SET statement_timeout = '5s';
DROP DATABASE staging;
