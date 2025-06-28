-- +goose Up
-- +goose StatementBegin
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE license (
    id UUID PRIMARY KEY NOT NULL DEFAULT uuid_generate_v4(),
    capacity INTEGER NOT NULL,
    grace_period BIGINT NOT NULL,
    comment TEXT NOT NULL,
    type VARCHAR(255) NOT NULL,
    contract VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    starts_at TIMESTAMP WITH TIME ZONE NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    modules JSONB NULL,
    signature BYTEA NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE license;
-- +goose StatementEnd 