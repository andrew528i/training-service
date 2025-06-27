package application

import (
	"context"

	"aft/shared/pkg/domain"
)

func NewSettingsAppService(settingsStorage domain.SettingsStorage, journalStorage domain.JournalStorage) domain.SettingsAppService {
	return &settingsAppService{
		settingsStorage: settingsStorage,
		journalStorage:  journalStorage,
	}
}

type settingsAppService struct {
	settingsStorage domain.SettingsStorage
	journalStorage  domain.JournalStorage
}

func (s *settingsAppService) SmtpSettings(ctx context.Context) (*domain.SmtpSettings, error) {
	userSession, err := domain.GetUserSession(ctx)
	if err == nil {
		_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewSettingsGetJournalEntry(userSession, "smtp"))
	}
	return s.settingsStorage.SmtpSettings(ctx)
}

func (s *settingsAppService) SetSmtpSettings(ctx context.Context, smtpSettings *domain.SmtpSettings) error {
	userSession, err := domain.GetUserSession(ctx)
	if err == nil {
		_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewSettingsUpdateJournalEntry(userSession, "smtp"))
	}
	return s.settingsStorage.SetSmtpSettings(ctx, smtpSettings)
}

func (s *settingsAppService) LdapSettings(ctx context.Context) (*domain.LdapSettings, error) {
	userSession, err := domain.GetUserSession(ctx)
	if err == nil {
		_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewSettingsGetJournalEntry(userSession, "ldap"))
	}
	return s.settingsStorage.LdapSettings(ctx)
}

func (s *settingsAppService) SetLdapSettings(ctx context.Context, ldapSettings *domain.LdapSettings) error {
	if err := ldapSettings.Validate(); err != nil {
		return err
	}
	userSession, err := domain.GetUserSession(ctx)
	if err == nil {
		_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewSettingsUpdateJournalEntry(userSession, "ldap"))
	}
	return s.settingsStorage.SetLdapSettings(ctx, ldapSettings)
}

func (s *settingsAppService) SystemSettings(ctx context.Context) (*domain.SystemSettings, error) {
	userSession, err := domain.GetUserSession(ctx)
	if err == nil {
		_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewSettingsGetJournalEntry(userSession, "system"))
	}
	return s.settingsStorage.SystemSettings(ctx)
}

func (s *settingsAppService) SetSystemSettings(ctx context.Context, systemSettings *domain.SystemSettings) error {
	if err := systemSettings.Validate(); err != nil {
		return err
	}
	userSession, err := domain.GetUserSession(ctx)
	if err == nil {
		_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewSettingsUpdateJournalEntry(userSession, "system"))
	}
	return s.settingsStorage.SetSystemSettings(ctx, systemSettings)
}
