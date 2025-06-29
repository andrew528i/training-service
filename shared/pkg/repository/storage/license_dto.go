package storage

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"aft/shared/pkg/domain"
)

type licenseDto struct {
	Id          uuid.UUID       `db:"id"`
	Capacity    int             `db:"capacity"`
	GracePeriod int64           `db:"grace_period"` // stored as seconds
	Comment     string          `db:"comment"`
	Type        string          `db:"type"`
	Contract    string          `db:"contract"`
	CreatedAt   time.Time       `db:"created_at"`
	StartsAt    time.Time       `db:"starts_at"`
	ExpiresAt   time.Time       `db:"expires_at"`
	Modules     json.RawMessage `db:"modules"`
	Signature   []byte          `db:"signature"`
}

// Converter methods
func (dto *licenseDto) toDomain() (*domain.License, error) {
	license := &domain.License{
		Id:          dto.Id,
		Capacity:    dto.Capacity,
		GracePeriod: time.Duration(dto.GracePeriod) * time.Second,
		Comment:     dto.Comment,
		Type:        dto.Type,
		Contract:    dto.Contract,
		CreatedAt:   dto.CreatedAt,
		StartsAt:    dto.StartsAt,
		ExpiresAt:   dto.ExpiresAt,
		Signature:   dto.Signature,
	}

	if len(dto.Modules) > 0 {
		var modules []*domain.ModuleInstance
		if err := json.Unmarshal(dto.Modules, &modules); err != nil {
			return nil, err
		}
		license.Modules = modules
	}

	return license, nil
}

func toDto(license *domain.License) (*licenseDto, error) {
	dto := &licenseDto{
		Id:          license.Id,
		Capacity:    license.Capacity,
		GracePeriod: int64(license.GracePeriod.Seconds()),
		Comment:     license.Comment,
		Type:        license.Type,
		Contract:    license.Contract,
		CreatedAt:   license.CreatedAt,
		StartsAt:    license.StartsAt,
		ExpiresAt:   license.ExpiresAt,
		Signature:   license.Signature,
	}

	if len(license.Modules) > 0 {
		modulesJson, err := json.Marshal(license.Modules)
		if err != nil {
			return nil, err
		}
		dto.Modules = modulesJson
	}

	return dto, nil
}
