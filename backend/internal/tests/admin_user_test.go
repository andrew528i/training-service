package tests

import (
	"testing"

	"github.com/brianvoe/gofakeit"
	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/suite"

	"aft/backend/pkg/api_client"
	"aft/shared/pkg/domain"
)

type AdminUserSuite struct {
	ApiSuite
}

func (s *AdminUserSuite) TestUserSignIn_Verify_RefreshToken() {
	userApi, userSession := s.UserApi()
	ldapUserApi, ldapUserSession := s.LdapUserApi()

	s.Run("sign in", func() {
		s.Require().NotEmpty(userSession.Token)
		s.Require().NotEmpty(userSession.RefreshToken)
		s.Require().NotEmpty(userSession.User.Username)
		s.Require().NotEmpty(userSession.User.Id)
		s.Require().True(*userSession.User.Active)
	})

	s.Run("sign in journal entry", func() {
		journalResult, resp, err := userApi.AdminJournalManagementAPI.ApiV1AdminJournalGet(s.Ctx).
			UserId(*userSession.User.Id).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotEmpty(journalResult.Entries)
		hasUserSignInEntry := false
		for _, entry := range journalResult.Entries {
			if *entry.Action == domain.JournalActionUserSignIn {
				hasUserSignInEntry = true
			}
		}
		s.Require().True(hasUserSignInEntry)
	})

	s.Run("ldap sign in", func() {
		s.Require().NotEmpty(ldapUserSession.Token)
		s.Require().NotEmpty(ldapUserSession.User.Username)
		s.Require().NotEmpty(ldapUserApi)
	})

	s.Run("verify", func() {
		verifyResult, resp, err := userApi.AdminUserAuthenticationAPI.ApiV1AdminUserVerifyGet(s.Ctx).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(verifyResult.Username)
	})

	s.Run("refresh", func() {
		refreshResult, resp, err := userApi.AdminUserAuthenticationAPI.ApiV1AdminUserRefreshPost(s.Ctx).
			Request(api_client.UserRefreshTokenRequest{
				RefreshToken: *userSession.RefreshToken,
			}).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(refreshResult.RefreshToken)
		s.Require().NotNil(refreshResult.Token)
	})
}

func (s *AdminUserSuite) TestGet_Update_Users() {
	userApi, userSession := s.UserApi()

	s.Run("list", func() {
		usersResult, resp, err := userApi.AdminUserManagementAPI.ApiV1AdminUserGet(s.Ctx).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().GreaterOrEqual(len(usersResult.Users), 1)

		s.NotEmpty(*usersResult.Users[0].Username)
		s.Greater(*usersResult.Pagination.Page, int32(0))
		s.Greater(*usersResult.Pagination.Size, int32(0))
	})

	newEmail := "updated-" + *userSession.User.Email
	newActive := false

	s.Run("update", func() {
		updateResult, resp, err := userApi.AdminUserManagementAPI.ApiV1AdminUserUserIdPut(
			s.Ctx,
			*userSession.User.Id,
		).Request(api_client.UpdateUserRequest{
			Email:  &newEmail,
			Active: &newActive,
		}).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().Equal(newEmail, *updateResult.Email)
		s.Require().Equal(newActive, *updateResult.Active)
		s.Require().Equal(*userSession.User.Id, *updateResult.Id)
		s.Require().Equal(*userSession.User.Username, *updateResult.Username)
	})

	s.Run("update journal entry", func() {
		journalResult, resp, err := userApi.AdminJournalManagementAPI.ApiV1AdminJournalGet(s.Ctx).
			UserId(*userSession.User.Id).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotEmpty(journalResult.Entries)
		hasUserChangeEmail := false
		for _, entry := range journalResult.Entries {
			if *entry.Action == domain.JournalActionUserChangeEmail {
				hasUserChangeEmail = true
			}
		}
		s.Require().True(hasUserChangeEmail)
	})

	s.Run("one", func() {
		userResult, resp, err := userApi.AdminUserManagementAPI.ApiV1AdminUserUserIdGet(
			s.Ctx,
			*userSession.User.Id,
		).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().Equal(*userSession.User.Username, *userResult.Username)
		s.Require().Equal(*userSession.User.Username, *userResult.Username)
		s.Require().Equal(newEmail, *userResult.Email)
		s.Require().False(*userResult.Active)
	})
}

func (s *AdminUserSuite) TestGet_SearchLdapUsers() {
	ldapUserApi, ldapUserSession := s.LdapUserApi()

	s.Run("username", func() {
		ldapResult, resp, err := ldapUserApi.AdminUserManagementAPI.ApiV1AdminUserLdapPost(s.Ctx).Request(api_client.SearchLdapUsersRequest{
			Login: *ldapUserSession.User.Username,
		}).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().Equal(*ldapUserSession.User.Username, *ldapResult.Users[0].Username)
		s.Require().Equal(*ldapUserSession.User.Email, *ldapResult.Users[0].Email)
	})

	s.Run("email", func() {
		ldapResult, resp, err := ldapUserApi.AdminUserManagementAPI.ApiV1AdminUserLdapPost(s.Ctx).Request(api_client.SearchLdapUsersRequest{
			Login: *ldapUserSession.User.Email,
		}).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().Equal(*ldapUserSession.User.Username, *ldapResult.Users[0].Username)
		s.Require().Equal(*ldapUserSession.User.Email, *ldapResult.Users[0].Email)
	})

	s.Run("empty", func() {
		ldapResult, resp, err := ldapUserApi.AdminUserManagementAPI.ApiV1AdminUserLdapPost(s.Ctx).Request(api_client.SearchLdapUsersRequest{
			Login: *ldapUserSession.User.Email,
		}).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotEmpty(ldapResult.Users)
	})
}

func (s *AdminUserSuite) TestCreateUser() {
	userApi, _ := s.UserApi()

	s.Run("regular", func() {
		username := gofakeit.Username()
		email := gofakeit.Email()
		password := gofakeit.Password(true, true, true, true, true, 16)

		createResult, resp, err := userApi.AdminUserManagementAPI.ApiV1AdminUserPost(s.Ctx).Request(api_client.CreateUserRequest{
			Username: username,
			Email:    email,
			Password: password,
		}).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusCreated, resp.StatusCode)
		s.Require().Equal(username, *createResult.Username)
		s.Require().Equal(email, *createResult.Email)
		s.Require().True(*createResult.Active)
		s.Require().Empty(*createResult.LdapDn)

		// Verify user can authenticate with the password
		api := s.NewApi()
		userSession, resp, err := api.AdminUserAuthenticationAPI.ApiV1AdminUserSignInPost(s.Ctx).Request(api_client.UserSignInRequest{
			Login:    username,
			Password: password,
		}).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(userSession.Token)
		s.Require().Equal(username, *userSession.User.Username)
	})

	s.Run("ldap with password", func() {
		username := gofakeit.Username()
		email := gofakeit.Email()
		password := gofakeit.Password(true, true, true, true, true, 16)
		ldapDn := s.CreateLdapUser(username, password, email)

		// Update LDAP settings to enable LDAP authentication
		err := s.App.SettingsStorage.SetLdapSettings(s.Ctx, &domain.LdapSettings{
			Hostname: "localhost",
			Port:     s.LdapPort,
			Ssl:      "none",
			Domain:   s.LdapDomain,
			Username: s.LdapUsername,
			Password: s.LdapPassword,
		})
		s.Require().NoError(err)
		systemSettings, err := s.App.SettingsStorage.SystemSettings(s.Ctx)
		s.Require().NoError(err)
		systemSettings.Ldap = true
		s.Require().NoError(s.App.SettingsStorage.SetSystemSettings(s.Ctx, systemSettings))

		// Create user via API with LDAP DN and password
		createResult, resp, err := userApi.AdminUserManagementAPI.ApiV1AdminUserPost(s.Ctx).Request(api_client.CreateUserRequest{
			Username: username,
			Email:    email,
			Password: password,
			LdapDn:   &ldapDn,
		}).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusCreated, resp.StatusCode)
		s.Require().Equal(username, *createResult.Username)
		s.Require().Equal(email, *createResult.Email)
		s.Require().True(*createResult.Active)
		s.Require().True(createResult.HasLdapDn())
		s.Require().Equal(ldapDn, *createResult.LdapDn)

		// Verify user can authenticate via LDAP with the password
		api := s.NewApi()
		userSession, resp, err := api.AdminUserAuthenticationAPI.ApiV1AdminUserSignInPost(s.Ctx).Request(api_client.UserSignInRequest{
			Login:    username,
			Password: password,
		}).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(userSession.Token)
		s.Require().Equal(username, *userSession.User.Username)
	})

	s.Run("ldap no password", func() {
		username := gofakeit.Username()
		email := gofakeit.Email()
		password := gofakeit.Password(true, true, true, true, true, 16)
		ldapDn := s.CreateLdapUser(username, password, email)

		// Create user via API with LDAP DN but without password
		createResult, resp, err := userApi.AdminUserManagementAPI.ApiV1AdminUserPost(s.Ctx).Request(api_client.CreateUserRequest{
			Username: username,
			Email:    email,
			Password: "", // Empty password
			LdapDn:   &ldapDn,
		}).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusCreated, resp.StatusCode)
		s.Require().Equal(username, *createResult.Username)
		s.Require().Equal(email, *createResult.Email)
		s.Require().True(*createResult.Active)
		s.Require().True(createResult.HasLdapDn())
		s.Require().Equal(ldapDn, *createResult.LdapDn)

		// Verify user can still authenticate via LDAP (LDAP server has the password)
		api := s.NewApi()
		userSession, resp, err := api.AdminUserAuthenticationAPI.ApiV1AdminUserSignInPost(s.Ctx).Request(api_client.UserSignInRequest{
			Login:    username,
			Password: password, // Use the password from LDAP
		}).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(userSession.Token)
		s.Require().Equal(username, *userSession.User.Username)
	})
}

func TestAdminUserSuite(t *testing.T) {
	suite.Run(t, new(AdminUserSuite))
}
