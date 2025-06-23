package tests

import (
	"testing"

	"github.com/brianvoe/gofakeit"
	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/suite"

	"aft/backend/pkg/api_client"
)

type AdminSettingsSuite struct {
	ApiSuite
}

func (s *AdminSettingsSuite) TestSmtpSettings() {
	userApi, _ := s.UserApi()

	s.Run("get default", func() {
		smtpResult, resp, err := userApi.AdminSettingsManagementAPI.ApiV1AdminSettingsSmtpGet(s.Ctx).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(smtpResult)
		// Default empty settings should have empty values
		s.Require().Empty(smtpResult.GetHostname())
		s.Require().Empty(smtpResult.GetUsername())
		s.Require().Empty(smtpResult.GetPassword())
		s.Require().Empty(smtpResult.GetFrom())
		s.Require().Zero(smtpResult.GetPort())
		s.Require().False(smtpResult.GetSsl())
	})

	s.Run("update", func() {
		hostname := "smtp.example.com"
		port := int32(587)
		ssl := true
		username := gofakeit.Email()
		password := gofakeit.Password(true, true, true, true, true, 16)
		from := gofakeit.Email()

		updateResult, resp, err := userApi.AdminSettingsManagementAPI.ApiV1AdminSettingsSmtpPut(s.Ctx).
			Request(api_client.SmtpSettings{
				Hostname: hostname,
				Port:     port,
				Ssl:      &ssl,
				Username: username,
				Password: password,
				From:     from,
			}).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().Equal(hostname, updateResult.GetHostname())
		s.Require().Equal(port, updateResult.GetPort())
		s.Require().Equal(ssl, updateResult.GetSsl())
		s.Require().Equal(username, updateResult.GetUsername())
		s.Require().Equal(password, updateResult.GetPassword())
		s.Require().Equal(from, updateResult.GetFrom())
	})

	s.Run("get updated", func() {
		smtpResult, resp, err := userApi.AdminSettingsManagementAPI.ApiV1AdminSettingsSmtpGet(s.Ctx).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(smtpResult)
		s.Require().Equal("smtp.example.com", smtpResult.GetHostname())
		s.Require().Equal(int32(587), smtpResult.GetPort())
		s.Require().True(smtpResult.GetSsl())
		s.Require().NotEmpty(smtpResult.GetUsername())
		s.Require().NotEmpty(smtpResult.GetPassword())
		s.Require().NotEmpty(smtpResult.GetFrom())
	})
}

func (s *AdminSettingsSuite) TestLdapSettings() {
	userApi, _ := s.UserApi()

	s.Run("get default", func() {
		ldapResult, resp, err := userApi.AdminSettingsManagementAPI.ApiV1AdminSettingsLdapGet(s.Ctx).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(ldapResult)
		// Default empty settings should have empty values
		s.Require().Empty(ldapResult.GetHostname())
		s.Require().Empty(ldapResult.GetDomain())
		s.Require().Empty(ldapResult.GetUsername())
		s.Require().Empty(ldapResult.GetPassword())
		s.Require().Empty(ldapResult.GetSsl())
		s.Require().Zero(ldapResult.GetPort())
	})

	s.Run("update", func() {
		hostname := "ldap.example.com"
		port := int32(389)
		ssl := "tls"
		domain := "example.com"
		username := gofakeit.Email()
		password := gofakeit.Password(true, true, true, true, true, 16)

		updateResult, resp, err := userApi.AdminSettingsManagementAPI.ApiV1AdminSettingsLdapPut(s.Ctx).
			Request(api_client.LdapSettings{
				Hostname: hostname,
				Port:     port,
				Ssl:      ssl,
				Domain:   domain,
				Username: username,
				Password: password,
			}).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().Equal(hostname, updateResult.GetHostname())
		s.Require().Equal(port, updateResult.GetPort())
		s.Require().Equal(ssl, updateResult.GetSsl())
		s.Require().Equal(domain, updateResult.GetDomain())
		s.Require().Equal(username, updateResult.GetUsername())
		s.Require().Equal(password, updateResult.GetPassword())
	})

	s.Run("get updated", func() {
		ldapResult, resp, err := userApi.AdminSettingsManagementAPI.ApiV1AdminSettingsLdapGet(s.Ctx).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(ldapResult)
		s.Require().Equal("ldap.example.com", ldapResult.GetHostname())
		s.Require().Equal(int32(389), ldapResult.GetPort())
		s.Require().Equal("tls", ldapResult.GetSsl())
		s.Require().Equal("example.com", ldapResult.GetDomain())
		s.Require().NotEmpty(ldapResult.GetUsername())
		s.Require().NotEmpty(ldapResult.GetPassword())
	})
}

func (s *AdminSettingsSuite) TestSystemSettings() {
	userApi, _ := s.UserApi()

	s.Run("get default", func() {
		systemResult, resp, err := userApi.AdminSettingsManagementAPI.ApiV1AdminSettingsSystemGet(s.Ctx).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(systemResult)
		// Default settings from config should be present
		s.Require().False(systemResult.GetLdap())
		s.Require().Equal("http://localhost:8787/static", systemResult.GetStaticBaseUrl())
		s.Require().NotEmpty(systemResult.GetStaticVolumePath()) // From temp dir in tests
	})

	s.Run("update", func() {
		ldap := true
		staticBaseUrl := "https://cdn.example.com/static"
		staticVolumePath := "/var/www/static"

		updateResult, resp, err := userApi.AdminSettingsManagementAPI.ApiV1AdminSettingsSystemPut(s.Ctx).
			Request(api_client.SystemSettings{
				Ldap:             &ldap,
				StaticBaseUrl:    staticBaseUrl,
				StaticVolumePath: staticVolumePath,
			}).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().Equal(ldap, updateResult.GetLdap())
		s.Require().Equal(staticBaseUrl, updateResult.GetStaticBaseUrl())
		s.Require().Equal(staticVolumePath, updateResult.GetStaticVolumePath())
	})

	s.Run("get updated", func() {
		systemResult, resp, err := userApi.AdminSettingsManagementAPI.ApiV1AdminSettingsSystemGet(s.Ctx).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(systemResult)
		s.Require().True(systemResult.GetLdap())
		s.Require().Equal("https://cdn.example.com/static", systemResult.GetStaticBaseUrl())
		s.Require().Equal("/var/www/static", systemResult.GetStaticVolumePath())
	})

	s.Run("partial update", func() {
		// Only update LDAP setting, leave others unchanged
		ldap := false

		updateResult, resp, err := userApi.AdminSettingsManagementAPI.ApiV1AdminSettingsSystemPut(s.Ctx).
			Request(api_client.SystemSettings{
				Ldap:             &ldap,
				StaticBaseUrl:    "https://cdn.example.com/static", // Keep existing
				StaticVolumePath: "/var/www/static",                // Keep existing
			}).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().False(updateResult.GetLdap())
		s.Require().Equal("https://cdn.example.com/static", updateResult.GetStaticBaseUrl())
		s.Require().Equal("/var/www/static", updateResult.GetStaticVolumePath())
	})
}

func TestAdminSettingsSuite(t *testing.T) {
	suite.Run(t, new(AdminSettingsSuite))
}
