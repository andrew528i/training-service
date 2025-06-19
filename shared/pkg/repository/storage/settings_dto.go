package storage

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"aft/shared/pkg/domain"
)

type settingsDto struct {
	Id           uuid.UUID       `db:"id"`
	Category     string          `db:"category"`
	SettingsData json.RawMessage `db:"settings_data"`
	CreatedAt    time.Time       `db:"created_at"`
	UpdatedAt    time.Time       `db:"updated_at"`
}

func (dto *settingsDto) toSmtpDomain() (*domain.SmtpSettings, error) {
	var smtpSettings domain.SmtpSettings
	if err := json.Unmarshal(dto.SettingsData, &smtpSettings); err != nil {
		return nil, err
	}
	return &smtpSettings, nil
}

func (dto *settingsDto) toLdapDomain() (*domain.LdapSettings, error) {
	var ldapSettings domain.LdapSettings
	if err := json.Unmarshal(dto.SettingsData, &ldapSettings); err != nil {
		return nil, err
	}
	return &ldapSettings, nil
}

func (dto *settingsDto) toSystemDomain() (*domain.SystemSettings, error) {
	var systemSettings domain.SystemSettings
	if err := json.Unmarshal(dto.SettingsData, &systemSettings); err != nil {
		return nil, err
	}
	return &systemSettings, nil
}

func toSmtpDto(smtpSettings *domain.SmtpSettings) (*settingsDto, error) {
	settingsData, err := json.Marshal(smtpSettings)
	if err != nil {
		return nil, err
	}

	dto := &settingsDto{
		Category:     "smtp",
		SettingsData: settingsData,
	}

	return dto, nil
}

func toLdapDto(ldapSettings *domain.LdapSettings) (*settingsDto, error) {
	settingsData, err := json.Marshal(ldapSettings)
	if err != nil {
		return nil, err
	}

	dto := &settingsDto{
		Category:     "ldap",
		SettingsData: settingsData,
	}

	return dto, nil
}

func toSystemDto(systemSettings *domain.SystemSettings) (*settingsDto, error) {
	settingsData, err := json.Marshal(systemSettings)
	if err != nil {
		return nil, err
	}

	dto := &settingsDto{
		Category:     "system",
		SettingsData: settingsData,
	}

	return dto, nil
}
