package storage

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"

	"aft/backend/internal/domain"
	"aft/shared"
	sharedDomain "aft/shared/pkg/domain"
)

type TrainingStorageSuite struct {
	shared.Suite[any]
	storage domain.TrainingStorage
}

func (s *TrainingStorageSuite) SetupSuite() {
	s.PostgresEnabled = true
	s.Suite.SetupSuite()
	s.storage = NewTrainingStorage(s.PostgresConn)
}

func (s *TrainingStorageSuite) TestCreateTraining_GetTrainings() {
	testUser1 := new(sharedDomain.Factory).User()
	testUser2 := new(sharedDomain.Factory).User()
	testTemplate := new(domain.Factory).Template()

	training1 := new(domain.Factory).Training(testTemplate.Id, testUser1.Id)
	training2 := new(domain.Factory).Training(testTemplate.Id, testUser2.Id)
	training2.Status = domain.TrainingStatusPending

	s.Run("create", func() {
		err := s.storage.CreateTraining(s.Ctx, training1)
		s.Require().NoError(err)

		err = s.storage.CreateTraining(s.Ctx, training2)
		s.Require().NoError(err)
	})

	s.Run("get", func() {
		req := &domain.GetTrainingsRequest{}
		trainings, err := s.storage.GetTrainings(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().GreaterOrEqual(len(trainings), 2)

		s.Run("get cached", func() {
			trainings, err = s.storage.GetTrainings(s.Ctx, req)
			s.Require().NoError(err)
			s.Require().GreaterOrEqual(len(trainings), 2)
		})
	})

	s.Run("get by template ids", func() {
		req := &domain.GetTrainingsRequest{
			TemplateIds: []uuid.UUID{testTemplate.Id},
		}
		trainings, err := s.storage.GetTrainings(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(trainings, 2)
	})

	s.Run("get by user ids", func() {
		req := &domain.GetTrainingsRequest{
			UserIds: []uuid.UUID{testUser1.Id},
		}
		trainings, err := s.storage.GetTrainings(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(trainings, 1)
		s.Equal(training1.Id, trainings[0].Id)
	})

	s.Run("get by both", func() {
		req := &domain.GetTrainingsRequest{
			TemplateIds: []uuid.UUID{testTemplate.Id},
			UserIds:     []uuid.UUID{testUser2.Id},
		}
		trainings, err := s.storage.GetTrainings(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(trainings, 1)
		s.Equal(training2.Id, trainings[0].Id)
	})
}

func (s *TrainingStorageSuite) TestUpdateTraining_CacheInvalidation() {
	testUser1 := new(sharedDomain.Factory).User()
	testUser2 := new(sharedDomain.Factory).User()
	testTemplate := new(domain.Factory).Template()

	training1 := new(domain.Factory).Training(testTemplate.Id, testUser1.Id)
	training2 := new(domain.Factory).Training(testTemplate.Id, testUser2.Id)

	err := s.storage.CreateTraining(s.Ctx, training1)
	s.Require().NoError(err)
	err = s.storage.CreateTraining(s.Ctx, training2)
	s.Require().NoError(err)

	s.Run("populate cache for different users", func() {
		// Cache trainings for user1
		req1 := &domain.GetTrainingsRequest{
			UserIds: []uuid.UUID{testUser1.Id},
		}
		trainings1, err := s.storage.GetTrainings(s.Ctx, req1)
		s.Require().NoError(err)
		s.Require().Len(trainings1, 1)
		s.Equal(domain.TrainingStatusNew, trainings1[0].Status)

		// Cache trainings for user2
		req2 := &domain.GetTrainingsRequest{
			UserIds: []uuid.UUID{testUser2.Id},
		}
		trainings2, err := s.storage.GetTrainings(s.Ctx, req2)
		s.Require().NoError(err)
		s.Require().Len(trainings2, 1)
		s.Equal(domain.TrainingStatusNew, trainings2[0].Status)
	})

	s.Run("update training1 and verify selective cache invalidation", func() {
		// Update training1 to completed
		updateReq := &domain.UpdateTrainingRequest{
			Id:     training1.Id,
			Status: domain.TrainingStatusCompleted,
		}
		err := s.storage.UpdateTraining(s.Ctx, updateReq)
		s.Require().NoError(err)

		// Verify user1's cache was invalidated (should get fresh data)
		req1 := &domain.GetTrainingsRequest{
			UserIds: []uuid.UUID{testUser1.Id},
		}
		trainings1, err := s.storage.GetTrainings(s.Ctx, req1)
		s.Require().NoError(err)
		s.Require().Len(trainings1, 1)
		s.Equal(domain.TrainingStatusCompleted, trainings1[0].Status)
		s.NotNil(trainings1[0].CompletedAt)

		// Verify user2's data is unchanged (but we should check if cache behavior is correct)
		req2 := &domain.GetTrainingsRequest{
			UserIds: []uuid.UUID{testUser2.Id},
		}
		trainings2, err := s.storage.GetTrainings(s.Ctx, req2)
		s.Require().NoError(err)
		s.Require().Len(trainings2, 1)
		s.Equal(domain.TrainingStatusNew, trainings2[0].Status)
	})
}

func (s *TrainingStorageSuite) TestCacheKeyGeneration() {
	// Create unique test data for this test
	testUser1 := new(sharedDomain.Factory).User()
	testUser2 := new(sharedDomain.Factory).User()
	testTemplate := new(domain.Factory).Template()

	s.Run("cache keys should be different for different requests", func() {
		req1 := &domain.GetTrainingsRequest{
			UserIds: []uuid.UUID{testUser1.Id},
		}
		req2 := &domain.GetTrainingsRequest{
			UserIds: []uuid.UUID{testUser2.Id},
		}
		req3 := &domain.GetTrainingsRequest{
			TemplateIds: []uuid.UUID{testTemplate.Id},
		}

		key1 := req1.CacheKey()
		key2 := req2.CacheKey()
		key3 := req3.CacheKey()

		s.NotEqual(key1, key2)
		s.NotEqual(key1, key3)
		s.NotEqual(key2, key3)
	})

	s.Run("cache keys should be same for same requests", func() {
		req1 := &domain.GetTrainingsRequest{
			UserIds: []uuid.UUID{testUser1.Id},
		}
		req2 := &domain.GetTrainingsRequest{
			UserIds: []uuid.UUID{testUser1.Id},
		}

		key1 := req1.CacheKey()
		key2 := req2.CacheKey()

		s.Equal(key1, key2)
	})
}

func TestTrainingStorageSuite(t *testing.T) {
	suite.Run(t, new(TrainingStorageSuite))
}
