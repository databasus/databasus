-- +goose Up
ALTER TABLE storages_local
    ADD COLUMN sub_path TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE storages_local
    DROP COLUMN sub_path;
