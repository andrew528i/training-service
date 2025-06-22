package storage

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"

	"aft/backend/internal/domain"
	"aft/shared"
	sharedDomain "aft/shared/pkg/domain"
	sharedStorage "aft/shared/pkg/repository/storage"
)

type ClientCredentialsStorageSuite struct {
	shared.Suite[any]
	storage domain.ClientCredentialsStorage
}

func (s *ClientCredentialsStorageSuite) SetupSuite() {
	s.PostgresEnabled = true
	s.Suite.SetupSuite()
	s.storage = NewClientCredentialsStorage(s.PostgresConn)
}

func (s *ClientCredentialsStorageSuite) createClientUser() uuid.UUID {
	user := &sharedDomain.User{
		Authenticator: sharedDomain.AuthenticatorClient,
		Active:        true,
	}

	userStorage := sharedStorage.NewUserStorage(s.PostgresConn)
	err := userStorage.CreateUser(s.Ctx, user)
	s.Require().NoError(err)
	s.Require().NotEqual(uuid.Nil, user.Id)

	return user.Id
}

func (s *ClientCredentialsStorageSuite) TestCreateClientCredentials_ClientCredentials() {
	// First create a user for the client credentials
	userId := s.createClientUser()

	credentials := &domain.ClientCredentials{
		UserId:     userId,
		ExternalId: "test-external-id-" + uuid.New().String(),
	}

	s.Run("create", func() {
		err := s.storage.CreateClientCredentials(s.Ctx, credentials)
		s.Require().NoError(err)
		s.NotEqual(uuid.Nil, credentials.Id)
		s.False(credentials.CreatedAt.IsZero())
	})

	s.Run("query single", func() {
		req := &domain.GetClientCredentialsRequest{
			ExternalIds: []string{credentials.ExternalId},
		}

		result, err := s.storage.ClientCredentials(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(result, 1)
		s.Equal(credentials.Id, result[0].Id)
		s.Equal(credentials.ExternalId, result[0].ExternalId)
		s.False(result[0].CreatedAt.IsZero())

		s.Run("cached", func() {
			result, err = s.storage.ClientCredentials(s.Ctx, req)
			s.Require().NoError(err)
			s.Require().Len(result, 1)
			s.Equal(credentials.Id, result[0].Id)
		})
	})

	s.Run("query multiple", func() {
		// Create another credentials
		userId2 := s.createClientUser()
		credentials2 := &domain.ClientCredentials{
			UserId:     userId2,
			ExternalId: "test-external-id-2-" + uuid.New().String(),
		}
		err := s.storage.CreateClientCredentials(s.Ctx, credentials2)
		s.Require().NoError(err)

		req := &domain.GetClientCredentialsRequest{
			ExternalIds: []string{credentials.ExternalId, credentials2.ExternalId},
		}

		result, err := s.storage.ClientCredentials(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(result, 2)

		// Check that both credentials are returned
		externalIds := make(map[string]bool)
		for _, cred := range result {
			externalIds[cred.ExternalId] = true
		}
		s.True(externalIds[credentials.ExternalId])
		s.True(externalIds[credentials2.ExternalId])
	})

	s.Run("query non-existent", func() {
		req := &domain.GetClientCredentialsRequest{
			ExternalIds: []string{"non-existent-external-id"},
		}

		result, err := s.storage.ClientCredentials(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(result, 0)
	})

	s.Run("query empty ids", func() {
		req := &domain.GetClientCredentialsRequest{
			ExternalIds: []string{},
		}

		result, err := s.storage.ClientCredentials(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(result, 0)
	})

	s.Run("duplicate external id fails", func() {
		duplicateCredentials := &domain.ClientCredentials{
			UserId:     userId,                 // Use same user, but same external ID should still fail
			ExternalId: credentials.ExternalId, // Same external ID
		}

		err := s.storage.CreateClientCredentials(s.Ctx, duplicateCredentials)
		s.Require().Error(err)
	})

	s.Run("preset id", func() {
		presetId := uuid.New()
		userIdPreset := s.createClientUser()
		credentialsWithId := &domain.ClientCredentials{
			Id:         presetId,
			UserId:     userIdPreset,
			ExternalId: "test-preset-id-" + uuid.New().String(),
		}

		err := s.storage.CreateClientCredentials(s.Ctx, credentialsWithId)
		s.Require().NoError(err)
		s.Equal(presetId, credentialsWithId.Id)
	})

	s.Run("preset created_at", func() {
		presetTime := time.Now().Add(-24 * time.Hour)
		userIdTime := s.createClientUser()
		credentialsWithTime := &domain.ClientCredentials{
			UserId:     userIdTime,
			ExternalId: "test-preset-time-" + uuid.New().String(),
			CreatedAt:  presetTime,
		}

		err := s.storage.CreateClientCredentials(s.Ctx, credentialsWithTime)
		s.Require().NoError(err)
		s.WithinDuration(presetTime, credentialsWithTime.CreatedAt, time.Second)
	})

	s.Run("cache cleared after create", func() {
		// First query to populate cache
		req := &domain.GetClientCredentialsRequest{
			ExternalIds: []string{credentials.ExternalId},
		}
		_, err := s.storage.ClientCredentials(s.Ctx, req)
		s.Require().NoError(err)

		// Create new credentials to clear cache
		userIdCache := s.createClientUser()
		newCredentials := &domain.ClientCredentials{
			UserId:     userIdCache,
			ExternalId: "test-cache-clear-" + uuid.New().String(),
		}
		err = s.storage.CreateClientCredentials(s.Ctx, newCredentials)
		s.Require().NoError(err)

		// Query should still work (cache cleared but data still in DB)
		result, err := s.storage.ClientCredentials(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(result, 1)
		s.Equal(credentials.ExternalId, result[0].ExternalId)
	})

	s.Run("get by external id", func() {
		req := &domain.GetClientCredentialsRequest{
			ExternalIds: []string{credentials.ExternalId},
		}
		result, err := s.storage.ClientCredentials(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(result, 1)
		s.Equal(credentials.ExternalId, result[0].ExternalId)

		s.Run("cached", func() {
			result, err = s.storage.ClientCredentials(s.Ctx, req)
			s.Require().NoError(err)
			s.Require().Len(result, 1)
			s.Equal(credentials.ExternalId, result[0].ExternalId)
		})
	})

	s.Run("get by id", func() {
		req := &domain.GetClientCredentialsRequest{
			Ids: []uuid.UUID{credentials.Id},
		}
		result, err := s.storage.ClientCredentials(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(result, 1)
		s.Equal(credentials.Id, result[0].Id)
		s.Equal(credentials.ExternalId, result[0].ExternalId)
		s.False(result[0].CreatedAt.IsZero())
	})

	s.Run("get by multiple ids", func() {
		// Create another credentials for testing multiple IDs
		userIdMultiple := s.createClientUser()
		credentials2 := &domain.ClientCredentials{
			UserId:     userIdMultiple,
			ExternalId: "test-external-id-multiple-" + uuid.New().String(),
		}
		err := s.storage.CreateClientCredentials(s.Ctx, credentials2)
		s.Require().NoError(err)

		req := &domain.GetClientCredentialsRequest{
			Ids: []uuid.UUID{credentials.Id, credentials2.Id},
		}
		result, err := s.storage.ClientCredentials(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(result, 2)

		// Verify both credentials are returned
		found1, found2 := false, false
		for _, cred := range result {
			if cred.Id == credentials.Id {
				found1 = true
				s.Equal(credentials.ExternalId, cred.ExternalId)
			}
			if cred.Id == credentials2.Id {
				found2 = true
				s.Equal(credentials2.ExternalId, cred.ExternalId)
			}
		}
		s.True(found1, "credentials1 not found")
		s.True(found2, "credentials2 not found")
	})

	s.Run("get by mixed criteria", func() {
		// Create another credentials for testing mixed search
		userIdMixed := s.createClientUser()
		credentials3 := &domain.ClientCredentials{
			UserId:     userIdMixed,
			ExternalId: "test-external-id-mixed-" + uuid.New().String(),
		}
		err := s.storage.CreateClientCredentials(s.Ctx, credentials3)
		s.Require().NoError(err)

		req := &domain.GetClientCredentialsRequest{
			Ids:         []uuid.UUID{credentials.Id},
			ExternalIds: []string{credentials3.ExternalId},
		}
		result, err := s.storage.ClientCredentials(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(result, 2)

		// Should return both credentials (OR condition)
		found1, found3 := false, false
		for _, cred := range result {
			if cred.Id == credentials.Id {
				found1 = true
			}
			if cred.Id == credentials3.Id {
				found3 = true
			}
		}
		s.True(found1, "credentials1 not found")
		s.True(found3, "credentials3 not found")
	})

	s.Run("get non-existent ids", func() {
		req := &domain.GetClientCredentialsRequest{
			Ids: []uuid.UUID{uuid.New()},
		}
		result, err := s.storage.ClientCredentials(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(result, 0)
	})

	s.Run("get by user id", func() {
		req := &domain.GetClientCredentialsRequest{
			UserIds: []uuid.UUID{credentials.UserId},
		}
		result, err := s.storage.ClientCredentials(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(result, 1)
		s.Equal(credentials.UserId, result[0].UserId)
		s.Equal(credentials.ExternalId, result[0].ExternalId)
	})

	s.Run("empty request", func() {
		req := &domain.GetClientCredentialsRequest{
			Ids:         []uuid.UUID{},
			UserIds:     []uuid.UUID{},
			ExternalIds: []string{},
		}
		result, err := s.storage.ClientCredentials(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(result, 0)
	})
}

func TestClientCredentialsStorageSuite(t *testing.T) {
	suite.Run(t, new(ClientCredentialsStorageSuite))
}
