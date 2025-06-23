package tests

import (
	"fmt"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/suite"

	"aft/backend/pkg/api_client"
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

	s.Run("ldap sign in", func() {
		fmt.Println("ldap user session", ldapUserSession)
		fmt.Println("ldap user api", ldapUserApi)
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

func TestAdminUserSuite(t *testing.T) {
	suite.Run(t, new(AdminUserSuite))
}
