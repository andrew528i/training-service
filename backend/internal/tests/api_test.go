package tests

import (
	"crypto/ed25519"
	"encoding/json"
	"net"
	"os"
	"time"

	"github.com/brianvoe/gofakeit"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"aft/backend/internal/bootstrap"
	"aft/backend/internal/config"
	"aft/backend/pkg/api_client"
	"aft/shared"
	"aft/shared/pkg/application"
	"aft/shared/pkg/domain"
)

type ApiSuite struct {
	shared.Suite[config.Service]

	App *bootstrap.Application
}

func (s *ApiSuite) SetupSuite() {
	s.PostgresEnabled = true
	s.ClickhouseEnabled = true
	s.LdapEnabled = true
	s.MailhogEnabled = true
	s.Suite.SetupSuite()

	// config
	s.Config.Service = new(config.Service)
	s.Config.Service.TokenLifetime = time.Hour
	s.Config.Service.RefreshTokenLifetime = time.Hour * 24
	s.Config.Service.Host = "localhost"
	s.Config.Service.Port = 8989
	s.Config.Service.JwtSecret = "58e906a80450f88c7224b72718db5e0626c64878aa312e485c71475f63d05d6d" // TODO: generate this random
	s.Config.Service.StaticFilePath = s.T().TempDir()
	s.Config.Service.StaticBaseUrl = "http://localhost:8787/static" // TODO: run nginx

	s.App = bootstrap.NewApp()
	s.App.Config = s.Config
	s.Require().NoError(s.App.Initialize())
	// generate both public and secret keys for test
	publicKey, privateKey, err := ed25519.GenerateKey(nil)
	s.Require().NoError(err)
	s.App.LicenseAppService = application.NewLicenseAppService(
		publicKey,
		privateKey,
		s.App.LicenseStorage,
		s.App.SettingsStorage,
		s.App.ModuleStorage,
		s.App.UserStorage,
		s.App.JournalStorage,
	)

	// TODO: validate config

	go func() {
		s.Require().NoError(s.App.Start())
	}()

	for {
		conn, err := net.DialTimeout("tcp", s.Config.Service.RestListenAddress(), time.Millisecond*250)
		if err == nil {
			defer conn.Close()
			zerolog.Ctx(s.Ctx).Info().Msg("application is running")
			break
		}

		time.Sleep(time.Millisecond * 50)
	}
}

func (s *ApiSuite) LdapUserApi() (*api_client.APIClient, *api_client.UserSession) {
	// create ldap user
	username := gofakeit.Username()
	password := gofakeit.Password(true, true, true, true, true, 16)
	email := gofakeit.Email()

	ldapUserDn := s.CreateLdapUser(username, password, email)

	// update ldap settings
	err := s.App.SettingsAppService.SetLdapSettings(s.Ctx, &domain.LdapSettings{
		Hostname: "localhost",
		Port:     s.LdapPort,
		Ssl:      "none",
		Domain:   s.LdapDomain,
		Username: s.LdapUsername,
		Password: s.LdapPassword,
	})
	s.Require().NoError(err)

	systemSettings, err := s.App.SettingsAppService.SystemSettings(s.Ctx)
	s.Require().NoError(err)
	systemSettings.Ldap = true
	s.Require().NoError(s.App.SettingsAppService.SetSystemSettings(s.Ctx, systemSettings))

	// update smtp settings
	err = s.App.SettingsAppService.SetSmtpSettings(s.Ctx, &domain.SmtpSettings{
		Hostname: "localhost",
		Port:     s.MailhogPort,
		Ssl:      false,
		Username: gofakeit.Email(),
		Password: gofakeit.Password(true, true, true, true, true, 16),
		From:     gofakeit.Email(),
	})
	s.Require().NoError(err)

	_, err = s.App.UserAppService.CreateUser(s.Ctx, &domain.CreateUserRequest{
		Username: username,
		Password: "", // Password can be empty for ldap users
		Email:    email,
		LdapDn:   &ldapUserDn,
	})
	s.Require().NoError(err)

	// authenticate user
	api := s.NewApi()
	userSession, resp, err := api.AdminUserAuthenticationAPI.ApiV1AdminUserSignInPost(s.Ctx).Request(api_client.UserSignInRequest{
		Login:    username,
		Password: password,
	}).Execute()
	s.Require().NoError(err)
	s.Require().Equal(fiber.StatusOK, resp.StatusCode)
	s.Require().NotNil(userSession)
	api.GetConfig().AddDefaultHeader("Authorization", "Bearer "+*userSession.Token)

	return api, userSession
}

func (s *ApiSuite) UserApi() (*api_client.APIClient, *api_client.UserSession) {
	// create user
	username := gofakeit.Username()
	password := gofakeit.Password(true, true, true, true, true, 16)
	email := gofakeit.Email()

	_, err := s.App.UserAppService.CreateUser(s.Ctx, &domain.CreateUserRequest{
		Username: username,
		Password: password,
		Email:    email,
		LdapDn:   nil,
	})
	s.Require().NoError(err)

	// authenticate user
	api := s.NewApi()
	userSession, resp, err := api.AdminUserAuthenticationAPI.ApiV1AdminUserSignInPost(s.Ctx).Request(api_client.UserSignInRequest{
		Login:    username,
		Password: password,
	}).Execute()
	s.Require().NoError(err)
	s.Require().Equal(fiber.StatusOK, resp.StatusCode)
	s.Require().NotNil(userSession)
	api.GetConfig().AddDefaultHeader("Authorization", "Bearer "+*userSession.Token)

	// issue license
	license := new(domain.Factory).License()
	s.Require().NoError(s.App.LicenseAppService.SignLicense(s.Ctx, license))

	tmpFile, err := os.CreateTemp("", "license-*.json")
	s.Require().NoError(err)
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	// write license as JSON to file
	licenseData, err := json.Marshal(license)
	s.Require().NoError(err)
	_, err = tmpFile.Write(licenseData)
	s.Require().NoError(err)
	_, err = tmpFile.Seek(0, 0)
	s.Require().NoError(err)

	// upload license
	uploadResult, resp, err := api.AdminLicenseManagementAPI.ApiV1AdminLicensePost(s.Ctx).
		File(tmpFile).
		Execute()
	s.Require().NoError(err)
	s.Require().Equal(fiber.StatusOK, resp.StatusCode)
	s.Require().NotNil(uploadResult)

	// activate license
	licenseId := license.Id.String()
	_, resp, err = api.AdminLicenseManagementAPI.ApiV1AdminLicenseActivatePost(s.Ctx).Request(api_client.ActivateLicenseRequest{
		LicenseId: &licenseId,
	}).Execute()
	s.Require().NoError(err)
	s.Require().Equal(fiber.StatusOK, resp.StatusCode)

	return api, userSession
}

// TODO: use this for license middleware tests
func (s *ApiSuite) UserApiNoLicense() (*api_client.APIClient, *api_client.UserSession) {
	// create user
	username := gofakeit.Username()
	password := gofakeit.Password(true, true, true, true, true, 16)
	email := gofakeit.Email()

	_, err := s.App.UserAppService.CreateUser(s.Ctx, &domain.CreateUserRequest{
		Username: username,
		Password: password,
		Email:    email,
		LdapDn:   nil,
	})
	s.Require().NoError(err)

	// authenticate user
	api := s.NewApi()
	userSession, resp, err := api.AdminUserAuthenticationAPI.ApiV1AdminUserSignInPost(s.Ctx).Request(api_client.UserSignInRequest{
		Login:    username,
		Password: password,
	}).Execute()
	s.Require().NoError(err)
	s.Require().Equal(fiber.StatusOK, resp.StatusCode)
	s.Require().NotNil(userSession)
	api.GetConfig().AddDefaultHeader("Authorization", "Bearer "+*userSession.Token)

	return api, userSession
}

func (s *ApiSuite) ClientApi() (*api_client.APIClient, *api_client.ClientSession) {
	api := s.NewApi()
	clientSession, resp, err := api.ClientAuthenticationAPI.ApiV1ClientSignInPost(s.Ctx).Request(api_client.ClientSignInRequest{
		ExternalId: uuid.New().String(),
	}).Execute()
	s.Require().NoError(err)
	s.Require().Equal(fiber.StatusOK, resp.StatusCode)
	s.Require().NotEmpty(clientSession)
	api.GetConfig().AddDefaultHeader("Authorization", "Bearer "+*clientSession.Token)

	return api, clientSession
}

func (s *ApiSuite) NewApi() *api_client.APIClient {
	apiConfig := api_client.NewConfiguration()
	apiConfig.Host = s.Config.Service.RestListenAddress()
	apiConfig.Scheme = "http"

	return api_client.NewAPIClient(apiConfig)
}

func (s *ApiSuite) TearDownSuite() {
	if s.App != nil && s.App.Cancel != nil {
		s.App.Cancel()
	}
	s.Suite.TearDownSuite()
}
