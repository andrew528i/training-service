package storage

import (
	"testing"

	"github.com/brianvoe/gofakeit"
	"github.com/stretchr/testify/suite"

	"aft/shared"
	"aft/shared/pkg/domain"

	"github.com/google/uuid"
)

type UserCredentialsStorageSuite struct {
	shared.Suite[any]
	storage     domain.UserCredentialsStorage
	userStorage domain.UserStorage
}

func (s *UserCredentialsStorageSuite) SetupSuite() {
	s.PostgresEnabled = true
	s.Suite.SetupSuite()
	s.storage = NewUserCredentialsStorage(s.PostgresConn)
	s.userStorage = NewUserStorage(s.PostgresConn)
}

func (s *UserCredentialsStorageSuite) TestCreateUserCredentials_GetUserCredentials() {
	user1 := new(domain.Factory).User()
	password1 := gofakeit.Password(true, true, true, false, false, 32)
	user2 := new(domain.Factory).User()
	password2 := gofakeit.Password(true, true, true, false, false, 16)

	s.Run("create users first", func() {
		err := s.userStorage.CreateUser(s.Ctx, user1)
		s.Require().NoError(err)

		err = s.userStorage.CreateUser(s.Ctx, user2)
		s.Require().NoError(err)
	})

	credentials1 := new(domain.Factory).UserCredentials(user1.Id)
	credentials1.UserId = user1.Id
	s.Require().NoError(credentials1.SetPassword(s.Ctx, password1))

	credentials2 := new(domain.Factory).UserCredentials(user2.Id)
	credentials2.UserId = user2.Id
	s.Require().NoError(credentials2.SetPassword(s.Ctx, password2))
	credentials2.Username = "special_user"
	credentials2.Email = "special@example.com"

	s.Run("create user credentials", func() {
		s.Require().NoError(s.storage.CreateUserCredentials(s.Ctx, credentials1))
		s.Require().NoError(s.storage.CreateUserCredentials(s.Ctx, credentials2))
	})

	s.Run("get user credentials by id", func() {
		req := &domain.GetUserCredentialsRequest{
			Id: credentials1.Id,
		}
		result, err := s.storage.UserCredentials(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(result, 1)
		s.Equal(credentials1.Id, result[0].Id)
		s.Equal(credentials1.Username, result[0].Username)

		s.Run("get cached user credentials", func() {
			result, err = s.storage.UserCredentials(s.Ctx, req)
			s.Require().NoError(err)
			s.Require().Len(result, 1)
			s.Equal(credentials1.Id, result[0].Id)
		})
	})

	s.Run("get user credentials by user_id", func() {
		req := &domain.GetUserCredentialsRequest{
			UserIds: []uuid.UUID{credentials1.UserId},
		}
		result, err := s.storage.UserCredentials(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(result, 1)
		s.Equal(credentials1.UserId, result[0].UserId)
	})

	s.Run("get user credentials by username", func() {
		req := &domain.GetUserCredentialsRequest{
			Username: "special_user",
		}
		result, err := s.storage.UserCredentials(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(result, 1)
		s.Equal(credentials2.Username, result[0].Username)
	})

	s.Run("get user credentials by email", func() {
		req := &domain.GetUserCredentialsRequest{
			Email: "special@example.com",
		}
		result, err := s.storage.UserCredentials(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(result, 1)
		s.Equal(credentials2.Email, result[0].Email)
	})

	s.Run("rotate one time token", func() {
		req := &domain.GetUserCredentialsRequest{
			Id: credentials1.Id,
		}

		originalToken := credentials1.OneTimeToken

		err := s.storage.RotateOneTimeToken(s.Ctx, req)
		s.Require().NoError(err)

		result, err := s.storage.UserCredentials(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(result, 1)
		s.NotEqual(originalToken, result[0].OneTimeToken)
	})

	s.Run("get user credentials by user ids", func() {
		req := &domain.GetUserCredentialsRequest{
			UserIds: []uuid.UUID{credentials1.UserId, credentials2.UserId},
		}
		result, err := s.storage.UserCredentials(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(result, 2)

		// Check that we got both credentials
		userIdSet := make(map[uuid.UUID]bool)
		for _, cred := range result {
			userIdSet[cred.UserId] = true
		}
		s.True(userIdSet[credentials1.UserId])
		s.True(userIdSet[credentials2.UserId])
	})

	s.Run("update user credentials", func() {
		credentials1.Username = "updated_username"
		credentials1.Email = "updated@example.com"

		credentials1.LdapDn = ""
		newPassword := gofakeit.Password(true, true, true, false, false, 16)
		s.Require().NoError(credentials1.SetPassword(s.Ctx, newPassword))

		credentials1.LdapDn = "cn=updated,ou=users,dc=example,dc=com"

		err := s.storage.UpdateUserCredentials(s.Ctx, credentials1)
		s.Require().NoError(err)

		req := &domain.GetUserCredentialsRequest{
			Id: credentials1.Id,
		}
		result, err := s.storage.UserCredentials(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(result, 1)

		updated := result[0]
		s.Equal("updated_username", updated.Username)
		s.Equal("updated@example.com", updated.Email)
		s.Equal("cn=updated,ou=users,dc=example,dc=com", updated.LdapDn)

		s.Require().NoError(updated.VerifyPassword(s.Ctx, newPassword))
	})
}

func TestUserCredentialsStorageSuite(t *testing.T) {
	suite.Run(t, new(UserCredentialsStorageSuite))
}
