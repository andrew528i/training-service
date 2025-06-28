-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS journal_entries
(
    id UUID DEFAULT generateUUIDv4(),
    user_id String,
    action String,
    entity String,
    description String,
    metadata String,
    created_at DateTime64(3) DEFAULT now64()
)
    ENGINE = MergeTree()
    PARTITION BY toYYYYMM(created_at)
    ORDER BY (action, entity, user_id, created_at)
    SETTINGS index_granularity = 8192;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE journal_entries ADD INDEX IF NOT EXISTS idx_user_action (user_id, action) TYPE bloom_filter GRANULARITY 1;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE journal_entries ADD INDEX IF NOT EXISTS idx_entity (entity) TYPE bloom_filter GRANULARITY 1;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE journal_entries ADD INDEX IF NOT EXISTS idx_action (action) TYPE bloom_filter GRANULARITY 1;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS journal_entries;
-- +goose StatementEnd 