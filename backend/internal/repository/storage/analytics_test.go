package storage

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"

	"aft/backend/internal/domain"
	"aft/shared"
	sharedDomain "aft/shared/pkg/domain"
)

type AnalyticsStorageSuite struct {
	shared.Suite[any]
	storage domain.AnalyticsStorage
}

func (s *AnalyticsStorageSuite) SetupSuite() {
	s.ClickhouseEnabled = true
	s.Suite.SetupSuite()
	s.storage = NewAnalyticsStorage(s.ClickhouseConn)
}

func (s *AnalyticsStorageSuite) TestCreate_GetAnalyticsMetrics() {
	user1 := new(sharedDomain.Factory).User()
	user2 := new(sharedDomain.Factory).User()
	template := new(domain.Factory).Template()
	metric1 := new(domain.Factory).AnalyticsMetric(user1.Id, &template.Id)
	metric2 := new(domain.Factory).AnalyticsMetric(user2.Id, &template.Id)

	s.Run("create", func() {
		metrics, err := s.storage.CreateAnalyticsMetrics(s.Ctx, metric1, metric2)
		s.NoError(err)
		s.Len(metrics, 2)
		s.Equal(metric1.Id, metrics[0].Id)
		s.Equal(metric2.Id, metrics[1].Id)
	})

	s.Run("list", func() {
		analyticsReq := &domain.GetAnalyticsMetricsRequest{}

		s.Run("user_id", func() {
			analyticsReq.UserIds = []uuid.UUID{user1.Id}
			metrics1, err := s.storage.AnalyticsMetrics(s.Ctx, analyticsReq)
			s.Require().NoError(err)
			s.Require().Len(metrics1, 1)

			analyticsReq.UserIds = []uuid.UUID{user2.Id}
			metrics2, err := s.storage.AnalyticsMetrics(s.Ctx, analyticsReq)
			s.Require().NoError(err)
			s.Require().Len(metrics2, 1)

			s.Require().NotEqual(metrics1[0].Id, metrics2[0].Id)
		})

		s.Run("user_id not existing", func() {
			analyticsReq.UserIds = []uuid.UUID{uuid.New()}
			metrics, err := s.storage.AnalyticsMetrics(s.Ctx, analyticsReq)
			s.Require().NoError(err)
			s.Require().Empty(metrics)
		})

		s.Run("pagination", func() {
			analyticsReq.UserIds = nil
			metrics, err := s.storage.AnalyticsMetrics(s.Ctx, analyticsReq)
			s.Require().NoError(err)
			s.Require().Len(metrics, 2)

			analyticsReq.Limit = 1
			metrics, err = s.storage.AnalyticsMetrics(s.Ctx, analyticsReq)
			s.Require().NoError(err)
			s.Require().Len(metrics, 1)

			analyticsReq.Limit = 1
			analyticsReq.Offset = 1
			metrics, err = s.storage.AnalyticsMetrics(s.Ctx, analyticsReq)
			s.Require().NoError(err)
			s.Require().Len(metrics, 1)

			analyticsReq.Offset = 2
			metrics, err = s.storage.AnalyticsMetrics(s.Ctx, analyticsReq)
			s.Require().NoError(err)
			s.Require().Empty(metrics)
		})
	})
}

func TestAnalyticsStorageSuite(t *testing.T) {
	suite.Run(t, new(AnalyticsStorageSuite))
}
