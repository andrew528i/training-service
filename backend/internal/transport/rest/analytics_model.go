package rest

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"aft/backend/internal/domain"
	sharedRest "aft/shared/pkg/transport/rest"
)

// Metric represents a comprehensive analytics metric entry for user interactions and behavior tracking
type Metric struct {
	ID             string    `json:"id,omitempty" example:"metric_123456" description:"Unique metric identifier"`
	UserID         string    `json:"user_id" example:"user_789" description:"ID of the user who generated this metric" binding:"required"`
	SessionID      string    `json:"session_id,omitempty" example:"session_abc123" description:"Session identifier for grouping related metrics"`
	TemplateID     string    `json:"template_id,omitempty" example:"template_def456" description:"ID of the template being used"`
	EventType      string    `json:"event_type" example:"SCREEN_VIEW" description:"Type of event (SCREEN_VIEW, NAVIGATION, INTERACTION, MEDIA_PLAY, etc.)" binding:"required"`
	EventTimestamp time.Time `json:"event_timestamp,omitempty" example:"2024-01-01T12:00:00Z" description:"Timestamp when the event occurred"`
	Platform       string    `json:"platform,omitempty" example:"android" description:"Platform where the event occurred (android, ios, web)"`

	// Screen usage metrics
	ScreenID       *string    `json:"screen_id,omitempty" example:"screen_intro" description:"Unique identifier of the screen"`
	ScreenType     *string    `json:"screen_type,omitempty" example:"training" description:"Type of screen (training, quiz, info, etc.)"`
	EntryTimestamp *time.Time `json:"entry_timestamp,omitempty" example:"2024-01-01T12:00:00Z" description:"When user entered the screen"`
	ExitTimestamp  *time.Time `json:"exit_timestamp,omitempty" example:"2024-01-01T12:05:00Z" description:"When user exited the screen"`
	TimeSpent      *uint32    `json:"time_spent,omitempty" example:"300" description:"Time spent on screen in seconds"`
	IsComplete     *bool      `json:"is_complete,omitempty" example:"true" description:"Whether the screen was completed"`

	// Navigation metrics
	NavigationType      *string    `json:"navigation_type,omitempty" example:"FORWARD" description:"Type of navigation (FORWARD, BACKWARD, JUMP)"`
	NavigationTimestamp *time.Time `json:"navigation_timestamp,omitempty" example:"2024-01-01T12:05:00Z" description:"When navigation occurred"`
	FromScreenID        *string    `json:"from_screen_id,omitempty" example:"screen_intro" description:"Screen navigated from"`
	ToScreenID          *string    `json:"to_screen_id,omitempty" example:"screen_quiz" description:"Screen navigated to"`

	// Interactive element metrics
	ElementID         *string    `json:"element_id,omitempty" example:"button_next" description:"ID of the interactive element"`
	ElementType       *string    `json:"element_type,omitempty" example:"button" description:"Type of element (button, link, input, etc.)"`
	ActionTimestamp   *time.Time `json:"action_timestamp,omitempty" example:"2024-01-01T12:02:30Z" description:"When the interaction occurred"`
	InteractionType   *string    `json:"interaction_type,omitempty" example:"click" description:"Type of interaction (click, tap, swipe, etc.)"`
	InteractionResult *string    `json:"interaction_result,omitempty" example:"success" description:"Result of the interaction (success, error, timeout)"`
	TimeToInteract    *uint32    `json:"time_to_interact,omitempty" example:"15" description:"Time taken to interact with element in seconds"`

	// Media metrics
	MediaID           *string    `json:"media_id,omitempty" example:"video_training_001" description:"ID of the media content"`
	MediaType         *string    `json:"media_type,omitempty" example:"video" description:"Type of media (video, audio, image)"`
	PlaybackStarted   *time.Time `json:"playback_started,omitempty" example:"2024-01-01T12:03:00Z" description:"When media playback started"`
	PlaybackCompleted *time.Time `json:"playback_completed,omitempty" example:"2024-01-01T12:08:00Z" description:"When media playback completed"`
	PlaybackDuration  *uint32    `json:"playback_duration,omitempty" example:"300" description:"Duration of media playback in seconds"`

	// Session metrics
	CompletionStatus *string `json:"completion_status,omitempty" example:"completed" description:"Status of session completion (started, in_progress, completed, abandoned)"`
	DeviceInfo       *string `json:"device_info,omitempty" example:"iPhone 14 Pro" description:"Device information"`
	AppVersion       *string `json:"app_version,omitempty" example:"1.2.3" description:"Application version"`

	CreatedAt time.Time `json:"created_at,omitempty" example:"2024-01-01T12:00:00Z" description:"When the metric was recorded"`
} // @name Metric

// ToDomain converts REST Metric to domain AnalyticsMetric
func (m *Metric) ToDomain() *domain.AnalyticsMetric {
	// Validate required fields
	if m.UserID == "" || m.EventType == "" {
		return nil
	}

	userId, err := uuid.Parse(m.UserID)
	if err != nil {
		return nil
	}

	domainMetric := &domain.AnalyticsMetric{
		UserId:         userId,
		EventType:      m.EventType,
		EventTimestamp: m.EventTimestamp,
		CreatedAt:      m.CreatedAt,
	}

	if m.ID != "" {
		if id, err := uuid.Parse(m.ID); err == nil {
			domainMetric.Id = id
		}
	}

	if m.SessionID != "" {
		domainMetric.SessionId = &m.SessionID
	}

	if m.TemplateID != "" {
		if templateId, err := uuid.Parse(m.TemplateID); err == nil {
			domainMetric.TemplateId = &templateId
		}
	}

	if m.Platform != "" {
		domainMetric.Platform = &m.Platform
	}

	// Screen metrics
	domainMetric.ScreenId = m.ScreenID
	domainMetric.ScreenType = m.ScreenType
	domainMetric.EntryTimestamp = m.EntryTimestamp
	domainMetric.ExitTimestamp = m.ExitTimestamp
	domainMetric.TimeSpent = m.TimeSpent
	domainMetric.IsComplete = m.IsComplete

	// Navigation metrics
	domainMetric.NavigationType = m.NavigationType
	domainMetric.NavigationTimestamp = m.NavigationTimestamp
	domainMetric.FromScreenId = m.FromScreenID
	domainMetric.ToScreenId = m.ToScreenID

	// Interactive element metrics
	domainMetric.ElementId = m.ElementID
	domainMetric.ElementType = m.ElementType
	domainMetric.ActionTimestamp = m.ActionTimestamp
	domainMetric.InteractionType = m.InteractionType
	domainMetric.InteractionResult = m.InteractionResult
	domainMetric.TimeToInteract = m.TimeToInteract

	// Media metrics
	domainMetric.MediaId = m.MediaID
	domainMetric.MediaType = m.MediaType
	domainMetric.PlaybackStarted = m.PlaybackStarted
	domainMetric.PlaybackCompleted = m.PlaybackCompleted
	domainMetric.PlaybackDuration = m.PlaybackDuration

	// Session metrics
	domainMetric.CompletionStatus = m.CompletionStatus
	domainMetric.DeviceInfo = m.DeviceInfo
	domainMetric.AppVersion = m.AppVersion

	return domainMetric
}

// NewMetric converts domain AnalyticsMetric to REST Metric
func NewMetric(domainMetric *domain.AnalyticsMetric) *Metric {
	metric := &Metric{
		ID:             domainMetric.Id.String(),
		UserID:         domainMetric.UserId.String(),
		EventType:      domainMetric.EventType,
		EventTimestamp: domainMetric.EventTimestamp,
		CreatedAt:      domainMetric.CreatedAt,
	}

	if domainMetric.SessionId != nil {
		metric.SessionID = *domainMetric.SessionId
	}

	if domainMetric.TemplateId != nil {
		metric.TemplateID = domainMetric.TemplateId.String()
	}

	if domainMetric.Platform != nil {
		metric.Platform = *domainMetric.Platform
	}

	// Screen metrics
	metric.ScreenID = domainMetric.ScreenId
	metric.ScreenType = domainMetric.ScreenType
	metric.EntryTimestamp = domainMetric.EntryTimestamp
	metric.ExitTimestamp = domainMetric.ExitTimestamp
	metric.TimeSpent = domainMetric.TimeSpent
	metric.IsComplete = domainMetric.IsComplete

	// Navigation metrics
	metric.NavigationType = domainMetric.NavigationType
	metric.NavigationTimestamp = domainMetric.NavigationTimestamp
	metric.FromScreenID = domainMetric.FromScreenId
	metric.ToScreenID = domainMetric.ToScreenId

	// Interactive element metrics
	metric.ElementID = domainMetric.ElementId
	metric.ElementType = domainMetric.ElementType
	metric.ActionTimestamp = domainMetric.ActionTimestamp
	metric.InteractionType = domainMetric.InteractionType
	metric.InteractionResult = domainMetric.InteractionResult
	metric.TimeToInteract = domainMetric.TimeToInteract

	// Media metrics
	metric.MediaID = domainMetric.MediaId
	metric.MediaType = domainMetric.MediaType
	metric.PlaybackStarted = domainMetric.PlaybackStarted
	metric.PlaybackCompleted = domainMetric.PlaybackCompleted
	metric.PlaybackDuration = domainMetric.PlaybackDuration

	// Session metrics
	metric.CompletionStatus = domainMetric.CompletionStatus
	metric.DeviceInfo = domainMetric.DeviceInfo
	metric.AppVersion = domainMetric.AppVersion

	return metric
}

// CreateMetricsRequest represents the request body for saving analytics metrics
type CreateMetricsRequest struct {
	Metrics []Metric `json:"metrics" description:"Array of analytics metrics to record" validate:"required"`
} // @name CreateMetricsRequest

// SaveMetricsResponse represents the response for saving analytics metrics
type SaveMetricsResponse struct {
	Message string `json:"message" example:"Metrics recorded successfully" description:"Success message"`
	Count   int    `json:"count" example:"5" description:"Number of metrics recorded"`
} // @name SaveMetricsResponse

// MetricsResponse represents the response containing a list of metrics with pagination
type MetricsResponse struct {
	Metrics    []Metric               `json:"metrics" description:"List of analytics metrics"`
	Pagination *sharedRest.Pagination `json:"pagination" description:"Pagination information"`
} // @name MetricsResponse

// NewMetricsResponse creates a MetricsResponse from domain metrics and pagination
func NewMetricsResponse(domainMetrics []*domain.AnalyticsMetric, pagination sharedRest.Pagination) *MetricsResponse {
	metrics := make([]Metric, 0, len(domainMetrics))
	for _, domainMetric := range domainMetrics {
		metrics = append(metrics, *NewMetric(domainMetric))
	}

	return &MetricsResponse{
		Metrics:    metrics,
		Pagination: &pagination,
	}
}

// NewGetAnalyticsMetricsRequestFromQuery creates a domain GetAnalyticsMetricsRequest from fiber query params
func NewGetAnalyticsMetricsRequestFromQuery(c fiber.Ctx) (*domain.GetAnalyticsMetricsRequest, error) {
	req := &domain.GetAnalyticsMetricsRequest{}

	// Parse user IDs
	if userIds := c.Query("user_id"); userIds != "" {
		userIdStrings := strings.Split(userIds, ",")
		for _, userIdStr := range userIdStrings {
			if userId, err := uuid.Parse(strings.TrimSpace(userIdStr)); err == nil {
				req.UserIds = append(req.UserIds, userId)
			}
		}
	}

	// Parse session IDs
	if sessionIds := c.Query("session_id"); sessionIds != "" {
		req.SessionIds = strings.Split(sessionIds, ",")
		for i := range req.SessionIds {
			req.SessionIds[i] = strings.TrimSpace(req.SessionIds[i])
		}
	}

	// Parse template IDs
	if templateIds := c.Query("template_id"); templateIds != "" {
		templateIdStrings := strings.Split(templateIds, ",")
		for _, templateIdStr := range templateIdStrings {
			if templateId, err := uuid.Parse(strings.TrimSpace(templateIdStr)); err == nil {
				req.TemplateIds = append(req.TemplateIds, templateId)
			}
		}
	}

	// Parse event types
	if eventTypes := c.Query("event_type"); eventTypes != "" {
		req.EventTypes = strings.Split(eventTypes, ",")
		for i := range req.EventTypes {
			req.EventTypes[i] = strings.TrimSpace(req.EventTypes[i])
		}
	}

	// Parse platforms
	if platforms := c.Query("platform"); platforms != "" {
		req.Platforms = strings.Split(platforms, ",")
		for i := range req.Platforms {
			req.Platforms[i] = strings.TrimSpace(req.Platforms[i])
		}
	}

	// Parse date filters
	if fromDate := c.Query("from_date"); fromDate != "" {
		if parsedTime, err := time.Parse(time.RFC3339, fromDate); err == nil {
			req.FromTime = &parsedTime
		}
	}

	if toDate := c.Query("to_date"); toDate != "" {
		if parsedTime, err := time.Parse(time.RFC3339, toDate); err == nil {
			req.ToTime = &parsedTime
		}
	}

	// Parse pagination
	pagination := sharedRest.NewPaginationFromRequest(c)
	req.Limit = pagination.Limit()
	req.Offset = pagination.Offset()

	return req, nil
}
