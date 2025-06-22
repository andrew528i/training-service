package tests

import (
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

	s.Run("sign in", func() {
		s.Require().NotEmpty(userSession.Token)
		s.Require().NotEmpty(userSession.RefreshToken)
		s.Require().NotEmpty(userSession.User.Username)
		s.Require().NotEmpty(userSession.User.Id)
		s.Require().True(*userSession.User.Active)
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

func TestAdminUserSuite(t *testing.T) {
	suite.Run(t, new(AdminUserSuite))
}
