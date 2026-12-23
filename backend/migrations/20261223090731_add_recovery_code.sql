-- +goose Up
-- modify "users" table
ALTER TABLE "users" ADD COLUMN "recovery_code_hash" character varying NULL;

-- +goose Down
-- reverse: modify "users" table
ALTER TABLE "users" DROP COLUMN "recovery_code_hash";
