-- +goose Up
-- +goose StatementBegin
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE template (
    id UUID PRIMARY KEY NOT NULL DEFAULT uuid_generate_v4(),
    metadata JSONB NOT NULL,
    content JSONB NOT NULL,
    archived_at TIMESTAMP WITH TIME ZONE NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE template;
-- +goose StatementEnd
