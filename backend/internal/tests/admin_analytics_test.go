package tests

import (
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"

	"aft/backend/pkg/api_client"
)

type AdminAnalyticsSuite struct {
	ApiSuite
}

func (s *AdminAnalyticsSuite) SetupSuite() {
	s.ClickhouseEnabled = true // Enable ClickHouse for analytics tests
	s.ApiSuite.SetupSuite()
}

func (s *AdminAnalyticsSuite) TestCreateAndRetrieve() {
	userApi, _ := s.UserApi()
	clientApi, clientSession := s.ClientApi()

	client := clientSession.GetClient()
	userId := client.GetId()
	sessionId := uuid.New().String()
	templateId := uuid.New().String()
	now := time.Now()
	eventTimestamp := now.Format(time.RFC3339)

	s.Run("create", func() {
		platform := "android"
		screenId := "intro_screen"
		screenType := "INTRO"
		timeSpent := int32(30)
		isComplete := true

		metrics := []api_client.Metric{
			{
				UserId:         userId,
				SessionId:      &sessionId,
				TemplateId:     &templateId,
				EventType:      "SCREEN_VIEW",
				EventTimestamp: &eventTimestamp,
				Platform:       &platform,
				ScreenId:       &screenId,
				ScreenType:     &screenType,
				TimeSpent:      &timeSpent,
				IsComplete:     &isComplete,
			},
		}

		createResult, resp, err := clientApi.ClientAnalyticsAPI.ApiV1AnalyticsMetricsPost(s.Ctx).
			Request(api_client.CreateMetricsRequest{
				Metrics: metrics,
			}).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusCreated, resp.StatusCode)
		s.Require().NotNil(createResult)
		s.Require().Equal("Metrics recorded successfully", createResult.GetMessage())
		s.Require().Equal(int32(1), createResult.GetCount())
	})

	s.Run("retrieve", func() {
		metricsResult, resp, err := userApi.AdminAnalyticsManagementAPI.ApiV1AdminAnalyticsMetricsGet(s.Ctx).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(metricsResult)
		s.Require().GreaterOrEqual(len(metricsResult.GetMetrics()), 1)
	})

	s.Run("filter user", func() {
		metricsResult, resp, err := userApi.AdminAnalyticsManagementAPI.ApiV1AdminAnalyticsMetricsGet(s.Ctx).
			UserId([]string{userId}).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(metricsResult)

		for _, metric := range metricsResult.GetMetrics() {
			s.Require().Equal(userId, metric.GetUserId())
		}
	})

	s.Run("filter session", func() {
		metricsResult, resp, err := userApi.AdminAnalyticsManagementAPI.ApiV1AdminAnalyticsMetricsGet(s.Ctx).
			SessionId([]string{sessionId}).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(metricsResult)

		for _, metric := range metricsResult.GetMetrics() {
			s.Require().Equal(sessionId, metric.GetSessionId())
		}
	})

	s.Run("filter template", func() {
		metricsResult, resp, err := userApi.AdminAnalyticsManagementAPI.ApiV1AdminAnalyticsMetricsGet(s.Ctx).
			TemplateId([]string{templateId}).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(metricsResult)

		for _, metric := range metricsResult.GetMetrics() {
			s.Require().Equal(templateId, metric.GetTemplateId())
		}
	})

	s.Run("filter events", func() {
		metricsResult, resp, err := userApi.AdminAnalyticsManagementAPI.ApiV1AdminAnalyticsMetricsGet(s.Ctx).
			EventType([]string{"SCREEN_VIEW"}).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(metricsResult)

		for _, metric := range metricsResult.GetMetrics() {
			s.Require().Equal("SCREEN_VIEW", metric.GetEventType())
		}
	})

	s.Run("filter platform", func() {
		metricsResult, resp, err := userApi.AdminAnalyticsManagementAPI.ApiV1AdminAnalyticsMetricsGet(s.Ctx).
			Platform([]string{"android"}).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(metricsResult)

		for _, metric := range metricsResult.GetMetrics() {
			if metric.HasPlatform() {
				s.Require().Equal("android", metric.GetPlatform())
			}
		}
	})

	s.Run("filter dates", func() {
		fromDate := now.Add(-1 * time.Hour).Format(time.RFC3339)
		toDate := now.Add(1 * time.Hour).Format(time.RFC3339)

		metricsResult, resp, err := userApi.AdminAnalyticsManagementAPI.ApiV1AdminAnalyticsMetricsGet(s.Ctx).
			FromDate(fromDate).
			ToDate(toDate).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(metricsResult)
	})

	s.Run("pagination", func() {
		firstPageResult, resp, err := userApi.AdminAnalyticsManagementAPI.ApiV1AdminAnalyticsMetricsGet(s.Ctx).
			Page(1).
			Size(1).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(firstPageResult)
		s.Require().LessOrEqual(len(firstPageResult.GetMetrics()), 1)

		secondPageResult, resp, err := userApi.AdminAnalyticsManagementAPI.ApiV1AdminAnalyticsMetricsGet(s.Ctx).
			Page(2).
			Size(1).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(secondPageResult)
	})
}

func (s *AdminAnalyticsSuite) TestMultiplePlatforms() {
	clientApi, clientSession := s.ClientApi()
	userApi, _ := s.UserApi()

	client := clientSession.GetClient()
	userId := client.GetId()
	now := time.Now()
	eventTimestamp := now.Format(time.RFC3339)

	s.Run("create different platforms", func() {
		platforms := []string{"android", "ios", "web"}

		for _, platform := range platforms {
			sessionId := uuid.New().String()

			metrics := []api_client.Metric{
				{
					UserId:         userId,
					SessionId:      &sessionId,
					EventType:      "SCREEN_VIEW",
					EventTimestamp: &eventTimestamp,
					Platform:       &platform,
				},
			}

			createResult, resp, err := clientApi.ClientAnalyticsAPI.ApiV1AnalyticsMetricsPost(s.Ctx).
				Request(api_client.CreateMetricsRequest{
					Metrics: metrics,
				}).
				Execute()
			s.Require().NoError(err)
			s.Require().Equal(fiber.StatusCreated, resp.StatusCode)
			s.Require().NotNil(createResult)
		}
	})

	s.Run("verify platforms", func() {
		for _, platform := range []string{"android", "ios", "web"} {
			metricsResult, resp, err := userApi.AdminAnalyticsManagementAPI.ApiV1AdminAnalyticsMetricsGet(s.Ctx).
				Platform([]string{platform}).
				Execute()
			s.Require().NoError(err)
			s.Require().Equal(fiber.StatusOK, resp.StatusCode)
			s.Require().NotNil(metricsResult)

			found := false
			for _, metric := range metricsResult.GetMetrics() {
				if metric.HasPlatform() && metric.GetPlatform() == platform {
					found = true
					break
				}
			}
			s.Require().True(found)
		}
	})
}

func (s *AdminAnalyticsSuite) TestErrorHandling() {
	clientApi, _ := s.ClientApi()

	s.Run("empty metrics", func() {
		_, resp, err := clientApi.ClientAnalyticsAPI.ApiV1AnalyticsMetricsPost(s.Ctx).
			Request(api_client.CreateMetricsRequest{
				Metrics: []api_client.Metric{},
			}).
			Execute()
		s.Require().Error(err)
		s.Require().Equal(fiber.StatusBadRequest, resp.StatusCode)
	})

	s.Run("invalid data", func() {
		metrics := []api_client.Metric{
			{
				// Invalid - missing required UserId and EventType
			},
		}

		_, resp, err := clientApi.ClientAnalyticsAPI.ApiV1AnalyticsMetricsPost(s.Ctx).
			Request(api_client.CreateMetricsRequest{
				Metrics: metrics,
			}).
			Execute()
		s.Require().Error(err)
		s.Require().Equal(fiber.StatusBadRequest, resp.StatusCode)
	})
}

func (s *AdminAnalyticsSuite) TestMultiUser() {
	client1Api, client1Session := s.ClientApi()
	client2Api, client2Session := s.ClientApi()
	userApi, _ := s.UserApi()

	client1 := client1Session.GetClient()
	client2 := client2Session.GetClient()
	user1Id := client1.GetId()
	user2Id := client2.GetId()

	now := time.Now()
	eventTimestamp := now.Format(time.RFC3339)

	s.Run("create for users", func() {
		// User 1
		metrics1 := []api_client.Metric{
			{
				UserId:         user1Id,
				EventType:      "SCREEN_VIEW",
				EventTimestamp: &eventTimestamp,
			},
		}

		createResult1, resp, err := client1Api.ClientAnalyticsAPI.ApiV1AnalyticsMetricsPost(s.Ctx).
			Request(api_client.CreateMetricsRequest{
				Metrics: metrics1,
			}).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusCreated, resp.StatusCode)
		s.Require().NotNil(createResult1)

		// User 2
		metrics2 := []api_client.Metric{
			{
				UserId:         user2Id,
				EventType:      "INTERACTION",
				EventTimestamp: &eventTimestamp,
			},
		}

		createResult2, resp, err := client2Api.ClientAnalyticsAPI.ApiV1AnalyticsMetricsPost(s.Ctx).
			Request(api_client.CreateMetricsRequest{
				Metrics: metrics2,
			}).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusCreated, resp.StatusCode)
		s.Require().NotNil(createResult2)
	})

	s.Run("filter users", func() {
		// User 1 only
		user1Metrics, resp, err := userApi.AdminAnalyticsManagementAPI.ApiV1AdminAnalyticsMetricsGet(s.Ctx).
			UserId([]string{user1Id}).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)

		for _, metric := range user1Metrics.GetMetrics() {
			s.Require().Equal(user1Id, metric.GetUserId())
		}

		// User 2 only
		user2Metrics, resp, err := userApi.AdminAnalyticsManagementAPI.ApiV1AdminAnalyticsMetricsGet(s.Ctx).
			UserId([]string{user2Id}).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)

		for _, metric := range user2Metrics.GetMetrics() {
			s.Require().Equal(user2Id, metric.GetUserId())
		}

		// Both users
		bothUsersMetrics, resp, err := userApi.AdminAnalyticsManagementAPI.ApiV1AdminAnalyticsMetricsGet(s.Ctx).
			UserId([]string{user1Id, user2Id}).
			Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)

		user1Found := false
		user2Found := false
		for _, metric := range bothUsersMetrics.GetMetrics() {
			if metric.GetUserId() == user1Id {
				user1Found = true
			}
			if metric.GetUserId() == user2Id {
				user2Found = true
			}
		}
		s.Require().True(user1Found)
		s.Require().True(user2Found)
	})
}

func TestAdminAnalyticsSuite(t *testing.T) {
	suite.Run(t, new(AdminAnalyticsSuite))
}
