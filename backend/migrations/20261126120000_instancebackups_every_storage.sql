-- +goose Up
ALTER TABLE instancebackups_destinations
    RENAME TO instancebackups_destination_states;

ALTER TABLE instancebackups_destination_states
    RENAME COLUMN selection_generation TO destination_generation;

ALTER TABLE instancebackups_destination_states
    RENAME COLUMN selected_at TO destination_since;

ALTER TABLE instancebackups_destination_states
    RENAME CONSTRAINT pk_instancebackups_destinations TO pk_instancebackups_destination_states;

ALTER TABLE instancebackups_destination_states
    RENAME CONSTRAINT fk_instancebackups_destinations_storage_id TO fk_instancebackups_destination_states_storage_id;

ALTER TABLE instancebackups_destination_states
    RENAME CONSTRAINT chk_instancebackups_destinations_selection_generation
    TO chk_instancebackups_destination_states_destination_generation;

CREATE TABLE instancebackups_selected_storages (
    storage_id  UUID        NOT NULL,
    selected_at TIMESTAMPTZ NOT NULL
);

ALTER TABLE instancebackups_selected_storages
    ADD CONSTRAINT pk_instancebackups_selected_storages
    PRIMARY KEY (storage_id);

ALTER TABLE instancebackups_selected_storages
    ADD CONSTRAINT fk_instancebackups_selected_storages_storage_id
    FOREIGN KEY (storage_id)
    REFERENCES storages (id)
    ON DELETE RESTRICT;

INSERT INTO instancebackups_selected_storages (storage_id, selected_at)
SELECT storage_id, destination_since FROM instancebackups_destination_states;

CREATE TABLE instancebackups_excluded_storages (
    storage_id  UUID        NOT NULL,
    excluded_at TIMESTAMPTZ NOT NULL
);

ALTER TABLE instancebackups_excluded_storages
    ADD CONSTRAINT pk_instancebackups_excluded_storages
    PRIMARY KEY (storage_id);

ALTER TABLE instancebackups_excluded_storages
    ADD CONSTRAINT fk_instancebackups_excluded_storages_storage_id
    FOREIGN KEY (storage_id)
    REFERENCES storages (id)
    ON DELETE RESTRICT;

ALTER TABLE instancebackups_configs
    RENAME COLUMN next_selection_generation TO next_destination_generation;

ALTER TABLE instancebackups_configs
    RENAME CONSTRAINT chk_instancebackups_configs_next_selection_generation
    TO chk_instancebackups_configs_next_destination_generation;

ALTER TABLE instancebackups_copies
    RENAME COLUMN selection_generation TO destination_generation;

ALTER TABLE instancebackups_copies
    RENAME CONSTRAINT chk_instancebackups_copies_selection_generation
    TO chk_instancebackups_copies_destination_generation;

ALTER TABLE instancebackups_configs
    ADD COLUMN should_back_up_every_storage BOOLEAN NOT NULL DEFAULT TRUE;

-- An installation with more than five storages likely serves many teams, so it keeps the manual
-- selection instead of backing up into every storage of every workspace.
UPDATE instancebackups_configs
SET should_back_up_every_storage = FALSE
WHERE (SELECT count(*) FROM storages) > 5;

-- +goose Down
DELETE FROM instancebackups_destination_states
WHERE storage_id NOT IN (SELECT storage_id FROM instancebackups_selected_storages);

INSERT INTO instancebackups_destination_states (storage_id, destination_generation, destination_since)
SELECT
    selected.storage_id,
    configs.next_destination_generation + row_number() OVER (ORDER BY selected.storage_id) - 1,
    now()
FROM instancebackups_selected_storages AS selected
CROSS JOIN instancebackups_configs AS configs
WHERE selected.storage_id NOT IN (SELECT storage_id FROM instancebackups_destination_states);

UPDATE instancebackups_configs
SET next_destination_generation = GREATEST(
    next_destination_generation,
    (SELECT COALESCE(max(destination_generation), 0) + 1 FROM instancebackups_destination_states)
);

ALTER TABLE instancebackups_configs
    DROP COLUMN should_back_up_every_storage;

ALTER TABLE instancebackups_copies
    RENAME CONSTRAINT chk_instancebackups_copies_destination_generation
    TO chk_instancebackups_copies_selection_generation;

ALTER TABLE instancebackups_copies
    RENAME COLUMN destination_generation TO selection_generation;

ALTER TABLE instancebackups_configs
    RENAME CONSTRAINT chk_instancebackups_configs_next_destination_generation
    TO chk_instancebackups_configs_next_selection_generation;

ALTER TABLE instancebackups_configs
    RENAME COLUMN next_destination_generation TO next_selection_generation;

DROP TABLE instancebackups_excluded_storages;

DROP TABLE instancebackups_selected_storages;

ALTER TABLE instancebackups_destination_states
    RENAME CONSTRAINT chk_instancebackups_destination_states_destination_generation
    TO chk_instancebackups_destinations_selection_generation;

ALTER TABLE instancebackups_destination_states
    RENAME CONSTRAINT fk_instancebackups_destination_states_storage_id TO fk_instancebackups_destinations_storage_id;

ALTER TABLE instancebackups_destination_states
    RENAME CONSTRAINT pk_instancebackups_destination_states TO pk_instancebackups_destinations;

ALTER TABLE instancebackups_destination_states
    RENAME COLUMN destination_since TO selected_at;

ALTER TABLE instancebackups_destination_states
    RENAME COLUMN destination_generation TO selection_generation;

ALTER TABLE instancebackups_destination_states
    RENAME TO instancebackups_destinations;
