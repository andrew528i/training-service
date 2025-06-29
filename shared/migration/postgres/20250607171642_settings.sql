-- +goose Up
-- +goose StatementBegin
CREATE TABLE settings (
    id UUID PRIMARY KEY NOT NULL DEFAULT uuid_generate_v4(),
    category VARCHAR(50) NOT NULL UNIQUE CHECK (category IN ('smtp', 'ldap', 'system', 'license')),
    settings_data JSONB NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_settings_category ON settings(category);
CREATE INDEX idx_settings_updated_at ON settings(updated_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE settings;
-- +goose StatementEnd 