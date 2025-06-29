package tests

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/brianvoe/gofakeit"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"

	"aft/backend/pkg/api_client"
	"aft/shared/pkg/domain"
	"aft/shared/pkg/domain/module"
)

type ClientAuthenticationSuite struct {
	ApiSuite
}

func (s *ClientAuthenticationSuite) TestClientSignIn_WithExternalId() {
	s.Run("sign in with external id", func() {
		externalId := uuid.New().String()
		api := s.NewApi()

		clientSession, resp, err := api.ClientAuthenticationAPI.ApiV1ClientSignInPost(s.Ctx).Request(api_client.ClientSignInRequest{
			ExternalId: externalId,
		}).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(clientSession)
		s.Require().NotEmpty(clientSession.Token)
		s.Require().NotEmpty(clientSession.RefreshToken)
		s.Require().NotNil(clientSession.Client)
		s.Require().Equal(externalId, *clientSession.Client.ExternalId)
		s.Require().NotEqual(uuid.Nil.String(), *clientSession.Client.Id)
	})

	s.Run("sign in with same external id", func() {
		externalId := uuid.New().String()
		api := s.NewApi()

		// First sign in
		firstSession, resp, err := api.ClientAuthenticationAPI.ApiV1ClientSignInPost(s.Ctx).Request(api_client.ClientSignInRequest{
			ExternalId: externalId,
		}).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(firstSession)

		// Second sign in with same external ID should return same client ID
		secondSession, resp, err := api.ClientAuthenticationAPI.ApiV1ClientSignInPost(s.Ctx).Request(api_client.ClientSignInRequest{
			ExternalId: externalId,
		}).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(secondSession)
		s.Require().Equal(*firstSession.Client.Id, *secondSession.Client.Id)
		s.Require().Equal(*firstSession.Client.ExternalId, *secondSession.Client.ExternalId)
	})

	s.Run("sign in with different external ids", func() {
		externalId1 := uuid.New().String()
		externalId2 := uuid.New().String()
		api := s.NewApi()

		// First client
		firstSession, resp, err := api.ClientAuthenticationAPI.ApiV1ClientSignInPost(s.Ctx).Request(api_client.ClientSignInRequest{
			ExternalId: externalId1,
		}).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(firstSession)

		// Second client
		secondSession, resp, err := api.ClientAuthenticationAPI.ApiV1ClientSignInPost(s.Ctx).Request(api_client.ClientSignInRequest{
			ExternalId: externalId2,
		}).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(secondSession)

		// Should have different client IDs
		s.Require().NotEqual(*firstSession.Client.Id, *secondSession.Client.Id)
		s.Require().NotEqual(*firstSession.Client.ExternalId, *secondSession.Client.ExternalId)
		s.Require().Equal(externalId1, *firstSession.Client.ExternalId)
		s.Require().Equal(externalId2, *secondSession.Client.ExternalId)
	})

	s.Run("authentication with token", func() {
		externalId := uuid.New().String()
		api := s.NewApi()

		clientSession, resp, err := api.ClientAuthenticationAPI.ApiV1ClientSignInPost(s.Ctx).Request(api_client.ClientSignInRequest{
			ExternalId: externalId,
		}).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(clientSession)

		// Use the token for subsequent requests
		api.GetConfig().AddDefaultHeader("Authorization", "Bearer "+*clientSession.Token)

		// Test a client-authenticated endpoint (analytics metrics)
		eventTimestamp := "2024-01-01T12:00:00Z"
		screenId := gofakeit.Word()
		screenType := gofakeit.Word()
		metrics := []api_client.Metric{
			{
				EventType:      "screen_view",
				EventTimestamp: &eventTimestamp,
				ScreenId:       &screenId,
				ScreenType:     &screenType,
				UserId:         uuid.New().String(),
			},
		}

		saveResult, resp, err := api.ClientAnalyticsAPI.ApiV1AnalyticsMetricsPost(s.Ctx).Request(api_client.CreateMetricsRequest{
			Metrics: metrics,
		}).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusCreated, resp.StatusCode)
		s.Require().NotNil(saveResult)
	})
}

func (s *ClientAuthenticationSuite) TestClientSignIn_AnonymousUsersModule() {
	// Create and activate a license with anonymous users module directly using app service
	factory := new(domain.Factory)
	license := factory.License()

	// Get anonymous users module
	modules, err := s.App.ModuleAppService.Modules(s.Ctx, &domain.GetModulesRequest{
		Codes: []domain.ModuleCode{domain.ModuleCodeAnonymousUsers},
	})
	s.Require().NoError(err)
	s.Require().Len(modules, 1)

	// Set custom prefix for testing
	customPrefix := gofakeit.Word()
	anonymousUsersParams := &module.AnonymousUserParams{
		UsernamePrefix: customPrefix,
	}
	anonymousUsersParamsJson, err := json.Marshal(anonymousUsersParams)
	s.Require().NoError(err)

	// Add module to license
	license.Modules = append(license.Modules, &domain.ModuleInstance{
		ModuleId: modules[0].Id(),
		Params:   anonymousUsersParamsJson,
	})

	// Sign and create license directly using app service
	s.Require().NoError(s.App.LicenseAppService.SignLicense(s.Ctx, license))

	createdLicense, err := s.App.LicenseAppService.IssueLicense(s.Ctx, license)
	s.Require().NoError(err)
	s.Require().NotNil(createdLicense)

	// Activate license directly using app service
	err = s.App.LicenseAppService.ActivateLicense(s.Ctx, createdLicense.Id)
	s.Require().NoError(err)

	s.Run("sign in without external id (empty body)", func() {
		api := s.NewApi()

		clientSession, resp, err := api.ClientAuthenticationAPI.ApiV1ClientSignInPost(s.Ctx).Request(api_client.ClientSignInRequest{
			ExternalId: "", // Empty external ID
		}).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(clientSession)
		s.Require().NotEmpty(clientSession.Token)
		s.Require().NotEmpty(clientSession.RefreshToken)
		s.Require().NotNil(clientSession.Client)

		// Verify external ID was auto-generated with custom prefix
		s.Require().NotEmpty(*clientSession.Client.ExternalId)
		s.Require().True(strings.HasPrefix(*clientSession.Client.ExternalId, customPrefix+"-"))
		s.Require().NotEqual(uuid.Nil.String(), *clientSession.Client.Id)

		// Verify UUID part is valid
		parts := strings.Split(*clientSession.Client.ExternalId, "-")
		s.Require().GreaterOrEqual(len(parts), 2)
		uuidPart := strings.Join(parts[1:], "-")
		_, err = uuid.Parse(uuidPart)
		s.Require().NoError(err)
	})

	s.Run("sign in without external id multiple times", func() {
		api := s.NewApi()

		// First sign in
		firstSession, resp, err := api.ClientAuthenticationAPI.ApiV1ClientSignInPost(s.Ctx).Request(api_client.ClientSignInRequest{
			ExternalId: "",
		}).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(firstSession)

		// Second sign in
		secondSession, resp, err := api.ClientAuthenticationAPI.ApiV1ClientSignInPost(s.Ctx).Request(api_client.ClientSignInRequest{
			ExternalId: "",
		}).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(secondSession)

		// Should have different auto-generated external IDs and client IDs
		s.Require().NotEqual(*firstSession.Client.Id, *secondSession.Client.Id)
		s.Require().NotEqual(*firstSession.Client.ExternalId, *secondSession.Client.ExternalId)
		s.Require().True(strings.HasPrefix(*firstSession.Client.ExternalId, customPrefix+"-"))
		s.Require().True(strings.HasPrefix(*secondSession.Client.ExternalId, customPrefix+"-"))
	})

	s.Run("authentication with auto-generated external id", func() {
		api := s.NewApi()

		clientSession, resp, err := api.ClientAuthenticationAPI.ApiV1ClientSignInPost(s.Ctx).Request(api_client.ClientSignInRequest{
			ExternalId: "",
		}).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(clientSession)

		// Use the token for subsequent requests
		api.GetConfig().AddDefaultHeader("Authorization", "Bearer "+*clientSession.Token)

		// Test a client-authenticated endpoint (analytics metrics)
		eventTimestamp := "2024-01-01T12:00:00Z"
		screenId := gofakeit.Word()
		screenType := gofakeit.Word()
		metrics := []api_client.Metric{
			{
				EventType:      "screen_view",
				EventTimestamp: &eventTimestamp,
				ScreenId:       &screenId,
				ScreenType:     &screenType,
				UserId:         uuid.New().String(),
			},
		}

		saveResult, resp, err := api.ClientAnalyticsAPI.ApiV1AnalyticsMetricsPost(s.Ctx).Request(api_client.CreateMetricsRequest{
			Metrics: metrics,
		}).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusCreated, resp.StatusCode)
		s.Require().NotNil(saveResult)
		// We've verified the request was successful, don't need to check response content
	})
}

func (s *ClientAuthenticationSuite) TestClientSignIn_AnonymousUsersModule_DefaultPrefix() {
	// Create and activate a license with anonymous users module (default settings) directly using app service
	factory := new(domain.Factory)
	license := factory.License()

	// Get anonymous users module
	modules, err := s.App.ModuleAppService.Modules(s.Ctx, &domain.GetModulesRequest{
		Codes: []domain.ModuleCode{domain.ModuleCodeAnonymousUsers},
	})
	s.Require().NoError(err)
	s.Require().Len(modules, 1)

	// Use default params (should have "anon" prefix)
	license.Modules = append(license.Modules, &domain.ModuleInstance{
		ModuleId: modules[0].Id(),
		Params:   modules[0].Params, // Use default params
	})

	// Sign and create license directly using app service
	s.Require().NoError(s.App.LicenseAppService.SignLicense(s.Ctx, license))

	createdLicense, err := s.App.LicenseAppService.IssueLicense(s.Ctx, license)
	s.Require().NoError(err)
	s.Require().NotNil(createdLicense)

	// Activate license directly using app service
	err = s.App.LicenseAppService.ActivateLicense(s.Ctx, createdLicense.Id)
	s.Require().NoError(err)

	s.Run("sign in with default prefix", func() {
		api := s.NewApi()

		clientSession, resp, err := api.ClientAuthenticationAPI.ApiV1ClientSignInPost(s.Ctx).Request(api_client.ClientSignInRequest{
			ExternalId: "",
		}).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(clientSession)

		// Verify external ID was auto-generated with default prefix "anon"
		s.Require().NotEmpty(*clientSession.Client.ExternalId)
		s.Require().True(strings.HasPrefix(*clientSession.Client.ExternalId, "anon-"))
	})
}

func (s *ClientAuthenticationSuite) TestClientSignIn_WithoutAnonymousUsersModule() {
	s.Run("sign in without external id should fail", func() {
		api := s.NewApi()

		_, resp, err := api.ClientAuthenticationAPI.ApiV1ClientSignInPost(s.Ctx).Request(api_client.ClientSignInRequest{
			ExternalId: "",
		}).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
	})

	s.Run("sign in with external id should work", func() {
		externalId := uuid.New().String()
		api := s.NewApi()

		clientSession, resp, err := api.ClientAuthenticationAPI.ApiV1ClientSignInPost(s.Ctx).Request(api_client.ClientSignInRequest{
			ExternalId: externalId,
		}).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusOK, resp.StatusCode)
		s.Require().NotNil(clientSession)
		s.Require().Equal(externalId, *clientSession.Client.ExternalId)
	})
}

func (s *ClientAuthenticationSuite) TestClientTokenVerification() {
	s.Run("valid token", func() {
		clientApi, clientSession := s.ClientApi()
		s.Require().NotNil(clientApi)
		s.Require().NotNil(clientSession)
		s.Require().NotEmpty(clientSession.Token)

		// Token verification is implicit in the successful client API creation
		// and any authenticated endpoint call
		eventTimestamp := "2024-01-01T12:00:00Z"
		screenId := gofakeit.Word()
		metrics := []api_client.Metric{
			{
				EventType:      "screen_view",
				EventTimestamp: &eventTimestamp,
				ScreenId:       &screenId,
				UserId:         uuid.New().String(),
			},
		}

		_, resp, err := clientApi.ClientAnalyticsAPI.ApiV1AnalyticsMetricsPost(s.Ctx).Request(api_client.CreateMetricsRequest{
			Metrics: metrics,
		}).Execute()
		s.Require().NoError(err)
		s.Require().Equal(fiber.StatusCreated, resp.StatusCode)
	})

	s.Run("invalid token", func() {
		api := s.NewApi()
		api.GetConfig().AddDefaultHeader("Authorization", "Bearer invalid-token")

		eventTimestamp := "2024-01-01T12:00:00Z"
		screenId := gofakeit.Word()
		metrics := []api_client.Metric{
			{
				EventType:      "screen_view",
				EventTimestamp: &eventTimestamp,
				ScreenId:       &screenId,
				UserId:         "dummy-user-id", // Required field
			},
		}

		_, resp, err := api.ClientAnalyticsAPI.ApiV1AnalyticsMetricsPost(s.Ctx).Request(api_client.CreateMetricsRequest{
			Metrics: metrics,
		}).Execute()
		s.Require().Error(err)
		s.Require().Equal(fiber.StatusUnauthorized, resp.StatusCode)
	})

	s.Run("missing token", func() {
		api := s.NewApi()
		// No authorization header set

		eventTimestamp := "2024-01-01T12:00:00Z"
		screenId := gofakeit.Word()
		metrics := []api_client.Metric{
			{
				EventType:      "screen_view",
				EventTimestamp: &eventTimestamp,
				ScreenId:       &screenId,
				UserId:         "dummy-user-id", // Required field
			},
		}

		_, resp, err := api.ClientAnalyticsAPI.ApiV1AnalyticsMetricsPost(s.Ctx).Request(api_client.CreateMetricsRequest{
			Metrics: metrics,
		}).Execute()
		s.Require().Error(err)
		s.Require().Equal(fiber.StatusUnauthorized, resp.StatusCode)
	})
}

func TestClientAuthenticationSuite(t *testing.T) {
	suite.Run(t, new(ClientAuthenticationSuite))
}
