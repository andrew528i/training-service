package application

import (
	"context"

	"aft/shared/pkg/domain"
)

func NewSettingsAppService(settingsStorage domain.SettingsStorage) domain.SettingsAppService {
	return &settingsAppService{
		settingsStorage: settingsStorage,
	}
}

type settingsAppService struct {
	settingsStorage domain.SettingsStorage
}

func (s *settingsAppService) SmtpSettings(ctx context.Context) (*domain.SmtpSettings, error) {
	return s.settingsStorage.SmtpSettings(ctx)
}

func (s *settingsAppService) SetSmtpSettings(ctx context.Context, smtpSettings *domain.SmtpSettings) error {
	return s.settingsStorage.SetSmtpSettings(ctx, smtpSettings)
}

func (s *settingsAppService) LdapSettings(ctx context.Context) (*domain.LdapSettings, error) {
	return s.settingsStorage.LdapSettings(ctx)
}

func (s *settingsAppService) SetLdapSettings(ctx context.Context, ldapSettings *domain.LdapSettings) error {
	if err := ldapSettings.Validate(); err != nil {
		return err
	}
	return s.settingsStorage.SetLdapSettings(ctx, ldapSettings)
}

func (s *settingsAppService) SystemSettings(ctx context.Context) (*domain.SystemSettings, error) {
	return s.settingsStorage.SystemSettings(ctx)
}

func (s *settingsAppService) SetSystemSettings(ctx context.Context, systemSettings *domain.SystemSettings) error {
	if err := systemSettings.Validate(); err != nil {
		return err
	}
	return s.settingsStorage.SetSystemSettings(ctx, systemSettings)
}
