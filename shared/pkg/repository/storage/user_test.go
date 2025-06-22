package storage

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"aft/shared"
	"aft/shared/pkg/domain"

	"github.com/google/uuid"
)

type UserStorageSuite struct {
	shared.Suite[any]
	storage domain.UserStorage
}

func (s *UserStorageSuite) SetupSuite() {
	s.PostgresEnabled = true
	s.Suite.SetupSuite()
	s.storage = NewUserStorage(s.PostgresConn)
}

func (s *UserStorageSuite) TestCreateUser_GetUsers() {
	user1 := new(domain.Factory).User()
	user2 := new(domain.Factory).User()

	s.Run("create users", func() {
		err := s.storage.CreateUser(s.Ctx, user1)
		s.Require().NoError(err)

		err = s.storage.CreateUser(s.Ctx, user2)
		s.Require().NoError(err)
	})

	s.Run("get all users", func() {
		req := &domain.GetUsersRequest{}
		users, err := s.storage.Users(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(users, 2)

		s.Run("get cached users", func() {
			users, err = s.storage.Users(s.Ctx, req)
			s.Require().NoError(err)
			s.Require().Len(users, 2)
		})
	})

	s.Run("get users by ids", func() {
		req := &domain.GetUsersRequest{
			Ids: []uuid.UUID{user1.Id},
		}
		users, err := s.storage.Users(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(users, 1)
		s.Equal(user1.Id, users[0].Id)
	})

	s.Run("get users by authenticator", func() {
		req := &domain.GetUsersRequest{
			Authenticator: domain.AuthenticatorUser,
		}
		users, err := s.storage.Users(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().GreaterOrEqual(len(users), 2)

		userIds := make(map[uuid.UUID]bool)
		for _, user := range users {
			userIds[user.Id] = true
		}
		s.True(userIds[user1.Id], "user1 should be present")
		s.True(userIds[user2.Id], "user2 should be present")
	})

	s.Run("get users by both filters", func() {
		req := &domain.GetUsersRequest{
			Ids:           []uuid.UUID{user2.Id},
			Authenticator: domain.AuthenticatorUser,
		}
		users, err := s.storage.Users(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(users, 1)
		s.Equal(user2.Id, users[0].Id)
	})
}

func TestUserStorageSuite(t *testing.T) {
	suite.Run(t, new(UserStorageSuite))
}
