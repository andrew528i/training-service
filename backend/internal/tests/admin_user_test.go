package tests

import (
	"fmt"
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

func (s *AdminUserSuite) TestResetPassword_ConfirmPassword() {
	// Create a test user first
	username := gofakeit.Username()
	email := gofakeit.Email()
	password := gofakeit.Password(true, true, true, true, true, 16)

	userApi, _ := s.UserApi()
	createResult, resp, err := userApi.AdminUserManagementAPI.ApiV1AdminUserPost(s.Ctx).Request(api_client.CreateUserRequest{
		Username: username,
		Email:    email,
		Password: password,
	}).Execute()
	s.Require().NoError(err)
	s.Require().Equal(fiber.StatusCreated, resp.StatusCode)
	s.Require().Equal(email, *createResult.Email)

	var oneTimeToken string

	s.Run("reset request valid email", func() {
		api := s.NewApi() // No auth required for reset
		resp, err := api.AdminUserAuthenticationAPI.ApiV1AdminUserPasswordResetPost(s.Ctx).Request(api_client.ResetUserPasswordRequest{
			Email: email,
		}).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusNoContent, resp.StatusCode)

		// Get the one-time token from the database for testing
		credentialsReq := &domain.GetUserCredentialsRequest{Email: email}
		userCredentials, err := s.App.UserCredentialsStorage.UserCredentials(s.Ctx, credentialsReq)
		s.Require().NoError(err)
		s.Require().Len(userCredentials, 1)
		s.Require().NotEmpty(userCredentials[0].OneTimeToken)
		oneTimeToken = userCredentials[0].OneTimeToken.String()
		fmt.Println(oneTimeToken)
	})

	s.Run("reset request invalid email", func() {
		api := s.NewApi()
		resp, err := api.AdminUserAuthenticationAPI.ApiV1AdminUserPasswordResetPost(s.Ctx).Request(api_client.ResetUserPasswordRequest{
			Email: "nonexistent@example.com",
		}).Execute()
		s.Require().Error(err)
		s.Require().Equal(fiber.StatusInternalServerError, resp.StatusCode)
	})

	//s.Run("reset request empty email", func() {
	//	api := s.NewApi()
	//	resp, err := api.AdminUserAuthenticationAPI.ApiV1AdminUserPasswordResetPost(s.Ctx).Request(api_client.ResetUserPasswordRequest{
	//		Email: "",
	//	}).Execute()
	//	s.Require().Error(err)
	//	s.Require().Equal(fiber.StatusBadRequest, resp.StatusCode)
	//})
	//
	//s.Run("reset request malformed email", func() {
	//	api := s.NewApi()
	//	resp, err := api.AdminUserAuthenticationAPI.ApiV1AdminUserPasswordResetPost(s.Ctx).Request(api_client.ResetUserPasswordRequest{
	//		Email: "invalid-email-format",
	//	}).Execute()
	//	s.Require().Error(err)
	//	// Should still accept malformed email at API level, but fail at service level
	//	s.Require().Equal(fiber.StatusInternalServerError, resp.StatusCode)
	//})
	//
	//newPassword := gofakeit.Password(true, true, true, true, true, 20)
	//
	//s.Run("confirm password valid token", func() {
	//	api := s.NewApi() // No auth required for confirm
	//	resp, err := api.AdminUserAuthenticationAPI.ApiV1AdminUserPasswordConfirmPost(s.Ctx).Request(api_client.ConfirmUserPasswordRequest{
	//		OneTimeToken: oneTimeToken,
	//		NewPassword:  newPassword,
	//	}).Execute()
	//	s.Require().NoError(err)
	//	s.Require().Equal(fiber.StatusNoContent, resp.StatusCode)
	//})
	//
	//s.Run("verify new password works", func() {
	//	// Try to sign in with the new password
	//	api := s.NewApi()
	//	userSession, resp, err := api.AdminUserAuthenticationAPI.ApiV1AdminUserSignInPost(s.Ctx).Request(api_client.UserSignInRequest{
	//		Login:    email,
	//		Password: newPassword,
	//	}).Execute()
	//	s.Require().NoError(err)
	//	s.Require().Equal(fiber.StatusOK, resp.StatusCode)
	//	s.Require().NotNil(userSession.Token)
	//	s.Require().Equal(email, *userSession.User.Email)
	//})
	//
	//s.Run("verify old password doesn't work", func() {
	//	// Try to sign in with the old password - should fail
	//	api := s.NewApi()
	//	_, resp, err := api.AdminUserAuthenticationAPI.ApiV1AdminUserSignInPost(s.Ctx).Request(api_client.UserSignInRequest{
	//		Login:    email,
	//		Password: password, // old password
	//	}).Execute()
	//	s.Require().Error(err)
	//	s.Require().Equal(fiber.StatusUnauthorized, resp.StatusCode)
	//})
	//
	//s.Run("confirm password invalid token", func() {
	//	api := s.NewApi()
	//	resp, err := api.AdminUserAuthenticationAPI.ApiV1AdminUserPasswordConfirmPost(s.Ctx).Request(api_client.ConfirmUserPasswordRequest{
	//		OneTimeToken: "invalid-token-123",
	//		NewPassword:  gofakeit.Password(true, true, true, true, true, 16),
	//	}).Execute()
	//	s.Require().Error(err)
	//	s.Require().Equal(fiber.StatusInternalServerError, resp.StatusCode)
	//})
	//
	//s.Run("confirm password empty token", func() {
	//	api := s.NewApi()
	//	resp, err := api.AdminUserAuthenticationAPI.ApiV1AdminUserPasswordConfirmPost(s.Ctx).Request(api_client.ConfirmUserPasswordRequest{
	//		OneTimeToken: "",
	//		NewPassword:  gofakeit.Password(true, true, true, true, true, 16),
	//	}).Execute()
	//	s.Require().Error(err)
	//	s.Require().Equal(fiber.StatusBadRequest, resp.StatusCode)
	//})
	//
	//s.Run("confirm password empty password", func() {
	//	// First reset password again to get a fresh token
	//	api := s.NewApi()
	//	resp, err := api.AdminUserAuthenticationAPI.ApiV1AdminUserPasswordResetPost(s.Ctx).Request(api_client.ResetUserPasswordRequest{
	//		Email: email,
	//	}).Execute()
	//	s.Require().NoError(err)
	//	s.Require().Equal(fiber.StatusNoContent, resp.StatusCode)
	//
	//	// Get the fresh token
	//	credentialsReq := &domain.GetUserCredentialsRequest{Email: email}
	//	userCredentials, err := s.App.UserCredentialsStorage.UserCredentials(s.Ctx, credentialsReq)
	//	s.Require().NoError(err)
	//	s.Require().Len(userCredentials, 1)
	//	freshToken := userCredentials[0].OneTimeToken.String()
	//
	//	// Try to confirm with empty password
	//	resp, err = api.AdminUserAuthenticationAPI.ApiV1AdminUserPasswordConfirmPost(s.Ctx).Request(api_client.ConfirmUserPasswordRequest{
	//		OneTimeToken: freshToken,
	//		NewPassword:  "",
	//	}).Execute()
	//	s.Require().Error(err)
	//	s.Require().Equal(fiber.StatusBadRequest, resp.StatusCode)
	//})
	//
	//s.Run("confirm password reused token", func() {
	//	// Try to use the already used token again - should fail
	//	api := s.NewApi()
	//	resp, err := api.AdminUserAuthenticationAPI.ApiV1AdminUserPasswordConfirmPost(s.Ctx).Request(api_client.ConfirmUserPasswordRequest{
	//		OneTimeToken: oneTimeToken, // already used token
	//		NewPassword:  gofakeit.Password(true, true, true, true, true, 16),
	//	}).Execute()
	//	s.Require().Error(err)
	//	s.Require().Equal(fiber.StatusInternalServerError, resp.StatusCode)
	//})
}

func TestAdminUserSuite(t *testing.T) {
	suite.Run(t, new(AdminUserSuite))
}
