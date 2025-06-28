package storage

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type settingsDto struct {
	Id           uuid.UUID       `db:"id"`
	Category     string          `db:"category"`
	SettingsData json.RawMessage `db:"settings_data"`
	CreatedAt    time.Time       `db:"created_at"`
	UpdatedAt    time.Time       `db:"updated_at"`
}
