package storage

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"aft/shared/pkg/domain"
)

type journalEntryDto struct {
	Id          uuid.UUID `db:"id"`
	UserId      string    `db:"user_id"`
	Action      string    `db:"action"`
	Entity      string    `db:"entity"`
	Description string    `db:"description"`
	Metadata    string    `db:"metadata"`
	CreatedAt   time.Time `db:"created_at"`
}

func (dto *journalEntryDto) toDomain() (*domain.JournalEntry, error) {
	entry := &domain.JournalEntry{
		Id:          dto.Id,
		Action:      dto.Action,
		Entity:      dto.Entity,
		Description: dto.Description,
		CreatedAt:   dto.CreatedAt,
	}

	userId, err := uuid.Parse(dto.UserId)
	if err != nil {
		return nil, err
	}
	entry.UserSession = &domain.UserSession{
		User: &domain.User{Id: userId, Authenticator: domain.AuthenticatorUser},
	}

	if dto.Metadata != "" {
		var metadata map[string]any
		if err := json.Unmarshal([]byte(dto.Metadata), &metadata); err != nil {
			return nil, err
		}
		entry.Metadata = metadata
	}

	return entry, nil
}

func toJournalEntryDto(entry *domain.JournalEntry) (*journalEntryDto, error) {
	dto := &journalEntryDto{
		Id:          entry.Id,
		UserId:      entry.UserSession.User.Id.String(),
		Action:      entry.Action,
		Entity:      entry.Entity,
		Description: entry.Description,
		CreatedAt:   entry.CreatedAt,
	}

	if len(entry.Metadata) != 0 {
		metadataJson, err := json.Marshal(entry.Metadata)
		if err != nil {
			return nil, err
		}
		dto.Metadata = string(metadataJson)
	}

	return dto, nil
}
