-- +goose Up
-- +goose StatementBegin
CREATE TABLE training (
    id UUID PRIMARY KEY NOT NULL,
    template_id UUID NOT NULL,
    user_id UUID NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'new' CHECK (status IN ('new', 'pending', 'completed')),
    completed_at TIMESTAMP WITH TIME ZONE NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE(template_id, user_id)
);

CREATE INDEX idx_training_user_id ON training (user_id);
CREATE INDEX idx_training_template_id ON training (template_id);
CREATE INDEX idx_training_status ON training (status);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE training;
-- +goose StatementEnd 