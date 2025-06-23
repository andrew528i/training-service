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
		err := s.storage.SetSmtpSettings(s.Ctx, smtpSettings)
		s.Require().NoError(err)
	})

	s.Run("get smtp settings", func() {
		result, err := s.storage.SmtpSettings(s.Ctx)
		s.Require().NoError(err)
		s.Equal(smtpSettings.Hostname, result.Hostname)
		s.Equal(smtpSettings.Port, result.Port)
		s.Equal(smtpSettings.Ssl, result.Ssl)
		s.Equal(smtpSettings.Username, result.Username)
		s.Equal(smtpSettings.Password, result.Password)
		s.Equal(smtpSettings.From, result.From)

		s.Run("get cached smtp settings", func() {
			result, err = s.storage.SmtpSettings(s.Ctx)
			s.Require().NoError(err)
			s.Equal(smtpSettings.Hostname, result.Hostname)
		})
	})

	s.Run("update smtp settings", func() {
		updatedSettings := new(domain.Factory).SmtpSettings()
		err := s.storage.SetSmtpSettings(s.Ctx, updatedSettings)
		s.Require().NoError(err)

		result, err := s.storage.SmtpSettings(s.Ctx)
		s.Require().NoError(err)
		s.Equal(updatedSettings.Hostname, result.Hostname)
		s.Equal(updatedSettings.Port, result.Port)
	})
}

func (s *SettingsStorageSuite) TestLdapSettings() {
	ldapSettings := new(domain.Factory).LdapSettings()

	s.Run("set ldap settings", func() {
		err := s.storage.SetLdapSettings(s.Ctx, ldapSettings)
		s.Require().NoError(err)
	})

	s.Run("get ldap settings", func() {
		result, err := s.storage.LdapSettings(s.Ctx)
		s.Require().NoError(err)
		s.Equal(ldapSettings.Hostname, result.Hostname)
		s.Equal(ldapSettings.Port, result.Port)
		s.Equal(ldapSettings.Ssl, result.Ssl)
		s.Equal(ldapSettings.Domain, result.Domain)
		s.Equal(ldapSettings.Username, result.Username)
		s.Equal(ldapSettings.Password, result.Password)

		s.Run("get cached ldap settings", func() {
			result, err = s.storage.LdapSettings(s.Ctx)
			s.Require().NoError(err)
			s.Equal(ldapSettings.Hostname, result.Hostname)
		})
	})

	s.Run("update ldap settings", func() {
		updatedSettings := new(domain.Factory).LdapSettings()
		err := s.storage.SetLdapSettings(s.Ctx, updatedSettings)
		s.Require().NoError(err)

		result, err := s.storage.LdapSettings(s.Ctx)
		s.Require().NoError(err)
		s.Equal(updatedSettings.Hostname, result.Hostname)
		s.Equal(updatedSettings.Port, result.Port)
	})
}

func (s *SettingsStorageSuite) TestSystemSettings() {
	systemSettings := new(domain.Factory).SystemSettings()

	s.Run("set system settings", func() {
		err := s.storage.SetSystemSettings(s.Ctx, systemSettings)
		s.Require().NoError(err)
	})

	s.Run("get system settings", func() {
		result, err := s.storage.SystemSettings(s.Ctx)
		s.Require().NoError(err)
		s.Equal(systemSettings.Ldap, result.Ldap)
		s.Equal(systemSettings.StaticBaseUrl, result.StaticBaseUrl)
		s.Equal(systemSettings.StaticVolumePath, result.StaticVolumePath)

		s.Run("get cached system settings", func() {
			result, err = s.storage.SystemSettings(s.Ctx)
			s.Require().NoError(err)
			s.Equal(systemSettings.Ldap, result.Ldap)
		})
	})

	s.Run("update system settings", func() {
		updatedSettings := new(domain.Factory).SystemSettings()
		err := s.storage.SetSystemSettings(s.Ctx, updatedSettings)
		s.Require().NoError(err)

		result, err := s.storage.SystemSettings(s.Ctx)
		s.Require().NoError(err)
		s.Equal(updatedSettings.Ldap, result.Ldap)
		s.Equal(updatedSettings.StaticBaseUrl, result.StaticBaseUrl)
	})
}

func (s *SettingsStorageSuite) TestEmptySettings() {
	s.Run("get empty smtp settings", func() {
		result, err := s.storage.SmtpSettings(s.Ctx)
		s.Require().NoError(err)
		s.NotNil(result)
		// Should return empty settings struct, not nil
	})

	s.Run("get empty ldap settings", func() {
		result, err := s.storage.LdapSettings(s.Ctx)
		s.Require().NoError(err)
		s.NotNil(result)
	})

	s.Run("get default system settings", func() {
		result, err := s.storage.SystemSettings(s.Ctx)
		s.Require().NoError(err)
		s.NotNil(result)
		// Should return default settings from config when no DB settings exist
		s.Equal("http://test.example.com/static", result.StaticBaseUrl)
		s.Equal("/tmp/test-static", result.StaticVolumePath)
		s.False(result.Ldap) // Should default to false
	})
}

func TestSettingsStorageSuite(t *testing.T) {
	suite.Run(t, new(SettingsStorageSuite))
}
