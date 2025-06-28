package storage

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"aft/shared"
	"aft/shared/pkg/domain"
)

type SettingsStorageSuite struct {
	shared.Suite[any]
	storage domain.SettingsStorage
}

func (s *SettingsStorageSuite) SetupSuite() {
	s.PostgresEnabled = true
	s.Suite.SetupSuite()
	s.storage = NewSettingsStorage(s.PostgresConn, "http://test.example.com/static", "/tmp/test-static")
}

func (s *SettingsStorageSuite) TestSmtpSettings() {
	smtpSettings := new(domain.Factory).SmtpSettings()

	s.Run("set smtp settings", func() {
		s.Require().NoError(s.storage.SetSettings(s.Ctx, domain.SettingCategorySmtp, smtpSettings))
	})

	s.Run("get smtp settings", func() {
		var result domain.SmtpSettings
		s.Require().NoError(s.storage.Settings(s.Ctx, domain.SettingCategorySmtp, &result))
		s.Equal(smtpSettings.Hostname, result.Hostname)
		s.Equal(smtpSettings.Port, result.Port)
		s.Equal(smtpSettings.Ssl, result.Ssl)
		s.Equal(smtpSettings.Username, result.Username)
		s.Equal(smtpSettings.Password, result.Password)
		s.Equal(smtpSettings.From, result.From)

		s.Run("get cached smtp settings", func() {
			var result domain.SmtpSettings
			s.Require().NoError(s.storage.Settings(s.Ctx, domain.SettingCategorySmtp, &result))
			s.Equal(smtpSettings.Hostname, result.Hostname)
		})
	})

	s.Run("update smtp settings", func() {
		updatedSettings := new(domain.Factory).SmtpSettings()
		err := s.storage.SetSettings(s.Ctx, domain.SettingCategorySmtp, updatedSettings)
		s.Require().NoError(err)

		var result domain.SmtpSettings
		s.Require().NoError(s.storage.Settings(s.Ctx, domain.SettingCategorySmtp, &result))
		s.Equal(updatedSettings.Hostname, result.Hostname)
		s.Equal(updatedSettings.Port, result.Port)
	})
}

func TestSettingsStorageSuite(t *testing.T) {
	suite.Run(t, new(SettingsStorageSuite))
}
