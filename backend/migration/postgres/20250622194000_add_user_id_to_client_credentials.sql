-- +goose Up
-- +goose StatementBegin
ALTER TABLE client_credentials 
ADD COLUMN user_id UUID NOT NULL REFERENCES "user"(id) ON DELETE CASCADE;

CREATE INDEX idx_client_credentials_user_id ON client_credentials(user_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE client_credentials 
DROP COLUMN IF EXISTS user_id;
-- +goose StatementEnd 