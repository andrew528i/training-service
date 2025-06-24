package rest

import (
	"aft/backend/internal/domain"
	sharedRest "aft/shared/pkg/transport/rest"

	"github.com/gofiber/fiber/v3"
)

type analyticsHandler struct {
	analyticsAppService domain.AnalyticsAppService
}

func newAnalyticsHandler(analyticsAppService domain.AnalyticsAppService) *analyticsHandler {
	return &analyticsHandler{
		analyticsAppService: analyticsAppService,
	}
}

// getMetrics retrieves analytics metrics with comprehensive filtering options
// @Summary Get analytics metrics
// @Description Retrieve detailed analytics metrics for user behavior analysis, training effectiveness, and system usage patterns. Supports extensive filtering by user, session, template, event type, platform, and date ranges for comprehensive analytics reporting.
// @Tags Admin - Analytics Management
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number for pagination" default(1) minimum(1)
// @Param size query int false "Number of metrics per page" default(10) minimum(1) maximum(100)
// @Param user_id query []string false "Filter by specific user IDs" example("user_789")
// @Param session_id query []string false "Filter by session IDs" example("session_abc123")
// @Param template_id query []string false "Filter by template IDs" example("template_def456")
// @Param event_type query []string false "Filter by event types" example("SCREEN_VIEW") enum(SCREEN_VIEW,NAVIGATION,INTERACTION,MEDIA,SESSION)
// @Param platform query []string false "Filter by platforms" example("android") enum(android,ios,web)
// @Param from_date query string false "Filter metrics from this date (ISO 8601)" example("2024-01-01T00:00:00Z")
// @Param to_date query string false "Filter metrics to this date (ISO 8601)" example("2024-12-31T23:59:59Z")
// @Success 200 {object} MetricsResponse "Analytics metrics retrieved successfully with applied filters and pagination"
// @Failure 400 {object} ErrorResponse "Bad request - invalid pagination parameters, date format, or filter values"
// @Router /api/v1/admin/analytics/metrics [get]
func (h *analyticsHandler) getMetrics(c fiber.Ctx) error {
	req, err := NewGetAnalyticsMetricsRequestFromQuery(c)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	metrics, err := h.analyticsAppService.AnalyticsMetrics(c.Context(), req)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	pagination := sharedRest.NewPaginationFromRequest(c)
	return c.JSON(NewMetricsResponse(metrics, *pagination))
}

// createMetrics records new analytics metrics from client applications
// @Summary Save analytics metrics
// @Description Record analytics metrics from client applications for user behavior tracking, training progress monitoring, and system usage analysis. Accepts batch submissions for efficient data collection.
// @Tags Client - Analytics
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateMetricsRequest true "Array of analytics metrics to record"
// @Success 201 {object} SaveMetricsResponse "Metrics recorded successfully"
// @Failure 400 {object} ErrorResponse "Bad request - invalid metrics data or missing required fields"
// @Router /api/v1/analytics/metrics [post]
func (h *analyticsHandler) createMetrics(c fiber.Ctx) error {
	var req CreateMetricsRequest
	if err := c.Bind().JSON(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	if len(req.Metrics) == 0 {
		return fiber.NewError(fiber.StatusBadRequest, "No metrics provided")
	}

	domainMetrics := make([]*domain.AnalyticsMetric, 0, len(req.Metrics))
	for _, metric := range req.Metrics {
		domainMetric := metric.ToDomain()
		if domainMetric == nil {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid metric data: missing required fields")
		}
		domainMetrics = append(domainMetrics, domainMetric)
	}

	_, err := h.analyticsAppService.CreateAnalyticsMetrics(c.Context(), domainMetrics...)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(SaveMetricsResponse{
		Message: "Metrics recorded successfully",
		Count:   len(req.Metrics),
	})
}
