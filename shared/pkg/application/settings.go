package application

import (
	"context"

	"aft/shared/pkg/domain"
)

func NewSettingsAppService(
	settingsStorage domain.SettingsStorage,
	journalStorage domain.JournalStorage,
	staticBaseUrl string,
	staticVolumePath string,
) domain.SettingsAppService {
	return &settingsAppService{
		settingsStorage:  settingsStorage,
		journalStorage:   journalStorage,
		staticBaseUrl:    staticBaseUrl,
		staticVolumePath: staticVolumePath,
	}
}

type settingsAppService struct {
	settingsStorage  domain.SettingsStorage
	journalStorage   domain.JournalStorage
	staticBaseUrl    string
	staticVolumePath string
}

func (s *settingsAppService) SmtpSettings(ctx context.Context) (*domain.SmtpSettings, error) {
	userSession, err := domain.GetUserSession(ctx)
	if err == nil {
		_ = s.journalStorage.CreateJournalEntry(
			ctx,
			domain.NewSettingsGetJournalEntry(userSession, domain.SettingCategorySmtp),
		)
	}
	var settings domain.SmtpSettings
	if err = s.settingsStorage.Settings(ctx, domain.SettingCategorySmtp, &settings); err != nil {
		return nil, err
	}
	return &settings, nil
}

func (s *settingsAppService) SetSmtpSettings(ctx context.Context, smtpSettings *domain.SmtpSettings) error {
	userSession, err := domain.GetUserSession(ctx)
	if err == nil {
		_ = s.journalStorage.CreateJournalEntry(
			ctx,
			domain.NewSettingsUpdateJournalEntry(userSession, domain.SettingCategorySmtp),
		)
	}
	return s.settingsStorage.SetSettings(ctx, domain.SettingCategorySmtp, smtpSettings)
}

func (s *settingsAppService) LdapSettings(ctx context.Context) (*domain.LdapSettings, error) {
	userSession, err := domain.GetUserSession(ctx)
	if err == nil {
		_ = s.journalStorage.CreateJournalEntry(
			ctx,
			domain.NewSettingsGetJournalEntry(userSession, domain.SettingsCategoryLdap),
		)
	}
	var settings domain.LdapSettings
	if err = s.settingsStorage.Settings(ctx, domain.SettingsCategoryLdap, &settings); err != nil {
		return nil, err
	}
	return &settings, nil
}

func (s *settingsAppService) SetLdapSettings(ctx context.Context, ldapSettings *domain.LdapSettings) error {
	if err := ldapSettings.Validate(); err != nil {
		return err
	}
	userSession, err := domain.GetUserSession(ctx)
	if err == nil {
		_ = s.journalStorage.CreateJournalEntry(
			ctx,
			domain.NewSettingsUpdateJournalEntry(userSession, domain.SettingsCategoryLdap),
		)
	}
	return s.settingsStorage.SetSettings(ctx, domain.SettingsCategoryLdap, ldapSettings)
}

func (s *settingsAppService) SystemSettings(ctx context.Context) (*domain.SystemSettings, error) {
	userSession, err := domain.GetUserSession(ctx)
	if err == nil {
		_ = s.journalStorage.CreateJournalEntry(
			ctx,
			domain.NewSettingsGetJournalEntry(userSession, domain.SettingsCategorySystem),
		)
	}
	var settings domain.SystemSettings
	if err = s.settingsStorage.Settings(ctx, domain.SettingsCategorySystem, &settings); err != nil {
		return nil, err
	}
	if settings.StaticBaseUrl == "" {
		settings.StaticBaseUrl = s.staticBaseUrl
	}
	if settings.StaticVolumePath == "" {
		settings.StaticVolumePath = s.staticVolumePath
	}
	return &settings, nil
}

func (s *settingsAppService) SetSystemSettings(ctx context.Context, systemSettings *domain.SystemSettings) error {
	if err := systemSettings.Validate(); err != nil {
		return err
	}
	userSession, err := domain.GetUserSession(ctx)
	if err == nil {
		_ = s.journalStorage.CreateJournalEntry(
			ctx,
			domain.NewSettingsUpdateJournalEntry(userSession, domain.SettingsCategorySystem),
		)
	}
	return s.settingsStorage.SetSettings(ctx, domain.SettingsCategorySystem, systemSettings)
}

func (s *settingsAppService) LicenseSettings(ctx context.Context) (*domain.LicenseSettings, error) {
	userSession, err := domain.GetUserSession(ctx)
	if err == nil {
		_ = s.journalStorage.CreateJournalEntry(
			ctx,
			domain.NewSettingsGetJournalEntry(userSession, domain.SettingsCategoryLicense),
		)
	}
	var settings domain.LicenseSettings
	if err = s.settingsStorage.Settings(ctx, domain.SettingsCategoryLicense, &settings); err != nil {
		return nil, err
	}
	return &settings, nil
}

func (s *settingsAppService) SetLicenseSettings(ctx context.Context, licenseSettings *domain.LicenseSettings) error {
	if err := licenseSettings.Validate(); err != nil {
		return err
	}
	userSession, err := domain.GetUserSession(ctx)
	if err == nil {
		_ = s.journalStorage.CreateJournalEntry(
			ctx,
			domain.NewSettingsUpdateJournalEntry(userSession, domain.SettingsCategoryLicense),
		)
	}
	return s.settingsStorage.SetSettings(ctx, domain.SettingsCategoryLicense, licenseSettings)
}
