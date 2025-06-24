-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS analytics_metrics
(
    id UUID DEFAULT generateUUIDv4(),
    user_id String,
    session_id Nullable(String),
    template_id Nullable(String),
    event_type String,
    event_timestamp DateTime64(3),
    platform Nullable(String),

    screen_id Nullable(String),
    screen_type Nullable(String),
    entry_timestamp Nullable(DateTime64(3)),
    exit_timestamp Nullable(DateTime64(3)),
    time_spent Nullable(UInt32),
    is_complete Nullable(UInt8),

    navigation_type Nullable(String),
    navigation_timestamp Nullable(DateTime64(3)),
    from_screen_id Nullable(String),
    to_screen_id Nullable(String),

    element_id Nullable(String),
    element_type Nullable(String),
    action_timestamp Nullable(DateTime64(3)),
    interaction_type Nullable(String),
    interaction_result Nullable(String),
    time_to_interact Nullable(UInt32),

    media_id Nullable(String),
    media_type Nullable(String),
    playback_started Nullable(DateTime64(3)),
    playback_completed Nullable(DateTime64(3)),
    playback_duration Nullable(UInt32),

    completion_status Nullable(String),
    device_info Nullable(String),
    app_version Nullable(String),

    created_at DateTime64(3) DEFAULT now64()
)
    ENGINE = MergeTree()
    PARTITION BY toYYYYMM(event_timestamp)
    ORDER BY (event_type, user_id, template_id, event_timestamp)
    SETTINGS allow_nullable_key = 1, index_granularity = 8192;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE analytics_metrics ADD INDEX IF NOT EXISTS idx_user_session (user_id, session_id) TYPE bloom_filter GRANULARITY 1;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE analytics_metrics ADD INDEX IF NOT EXISTS idx_template (template_id) TYPE bloom_filter GRANULARITY 1;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE analytics_metrics ADD INDEX IF NOT EXISTS idx_platform (platform) TYPE bloom_filter GRANULARITY 1;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS analytics_metrics;
-- +goose StatementEnd
