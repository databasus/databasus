-- +goose Up
-- +goose StatementBegin
ALTER TABLE databases_mysql
    ADD COLUMN include_tables TEXT[] NOT NULL DEFAULT '{}';

ALTER TABLE databases_mariadb
    ADD COLUMN include_tables TEXT[] NOT NULL DEFAULT '{}';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE databases_mysql
    DROP COLUMN include_tables;

ALTER TABLE databases_mariadb
    DROP COLUMN include_tables;
-- +goose StatementEnd
