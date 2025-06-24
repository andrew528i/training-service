package storage

import (
	"time"

	"github.com/google/uuid"

	"aft/backend/internal/domain"
)

type analyticsMetricDto struct {
	Id             uuid.UUID `db:"id"`
	UserId         string    `db:"user_id"`
	SessionId      *string   `db:"session_id"`
	TemplateId     *string   `db:"template_id"`
	EventType      string    `db:"event_type"`
	EventTimestamp time.Time `db:"event_timestamp"`
	Platform       *string   `db:"platform"`

	// Screen usage metrics
	ScreenId       *string    `db:"screen_id"`
	ScreenType     *string    `db:"screen_type"`
	EntryTimestamp *time.Time `db:"entry_timestamp"`
	ExitTimestamp  *time.Time `db:"exit_timestamp"`
	TimeSpent      *uint32    `db:"time_spent"`
	IsComplete     *uint8     `db:"is_complete"`

	// Navigation metrics
	NavigationType      *string    `db:"navigation_type"`
	NavigationTimestamp *time.Time `db:"navigation_timestamp"`
	FromScreenId        *string    `db:"from_screen_id"`
	ToScreenId          *string    `db:"to_screen_id"`

	// Interactive element metrics
	ElementId         *string    `db:"element_id"`
	ElementType       *string    `db:"element_type"`
	ActionTimestamp   *time.Time `db:"action_timestamp"`
	InteractionType   *string    `db:"interaction_type"`
	InteractionResult *string    `db:"interaction_result"`
	TimeToInteract    *uint32    `db:"time_to_interact"`

	// Media metrics
	MediaId           *string    `db:"media_id"`
	MediaType         *string    `db:"media_type"`
	PlaybackStarted   *time.Time `db:"playback_started"`
	PlaybackCompleted *time.Time `db:"playback_completed"`
	PlaybackDuration  *uint32    `db:"playback_duration"`

	// Session metrics
	CompletionStatus *string `db:"completion_status"`
	DeviceInfo       *string `db:"device_info"`
	AppVersion       *string `db:"app_version"`

	CreatedAt time.Time `db:"created_at"`
}

func (dto *analyticsMetricDto) toDomain() *domain.AnalyticsMetric {
	metric := &domain.AnalyticsMetric{
		Id:             dto.Id,
		UserId:         uuid.MustParse(dto.UserId),
		SessionId:      dto.SessionId,
		EventType:      dto.EventType,
		EventTimestamp: dto.EventTimestamp,
		Platform:       dto.Platform,

		ScreenId:       dto.ScreenId,
		ScreenType:     dto.ScreenType,
		EntryTimestamp: dto.EntryTimestamp,
		ExitTimestamp:  dto.ExitTimestamp,
		TimeSpent:      dto.TimeSpent,

		NavigationType:      dto.NavigationType,
		NavigationTimestamp: dto.NavigationTimestamp,
		FromScreenId:        dto.FromScreenId,
		ToScreenId:          dto.ToScreenId,

		ElementId:         dto.ElementId,
		ElementType:       dto.ElementType,
		ActionTimestamp:   dto.ActionTimestamp,
		InteractionType:   dto.InteractionType,
		InteractionResult: dto.InteractionResult,
		TimeToInteract:    dto.TimeToInteract,

		MediaId:           dto.MediaId,
		MediaType:         dto.MediaType,
		PlaybackStarted:   dto.PlaybackStarted,
		PlaybackCompleted: dto.PlaybackCompleted,
		PlaybackDuration:  dto.PlaybackDuration,

		CompletionStatus: dto.CompletionStatus,
		DeviceInfo:       dto.DeviceInfo,
		AppVersion:       dto.AppVersion,

		CreatedAt: dto.CreatedAt,
	}

	if dto.TemplateId != nil {
		templateId := uuid.MustParse(*dto.TemplateId)
		metric.TemplateId = &templateId
	}

	if dto.IsComplete != nil {
		isComplete := *dto.IsComplete == 1
		metric.IsComplete = &isComplete
	}

	return metric
}

func toAnalyticsMetricDto(metric *domain.AnalyticsMetric) (*analyticsMetricDto, error) {
	dto := &analyticsMetricDto{
		Id:             metric.Id,
		UserId:         metric.UserId.String(),
		SessionId:      metric.SessionId,
		EventType:      metric.EventType,
		EventTimestamp: metric.EventTimestamp,
		Platform:       metric.Platform,

		ScreenId:       metric.ScreenId,
		ScreenType:     metric.ScreenType,
		EntryTimestamp: metric.EntryTimestamp,
		ExitTimestamp:  metric.ExitTimestamp,
		TimeSpent:      metric.TimeSpent,

		NavigationType:      metric.NavigationType,
		NavigationTimestamp: metric.NavigationTimestamp,
		FromScreenId:        metric.FromScreenId,
		ToScreenId:          metric.ToScreenId,

		ElementId:         metric.ElementId,
		ElementType:       metric.ElementType,
		ActionTimestamp:   metric.ActionTimestamp,
		InteractionType:   metric.InteractionType,
		InteractionResult: metric.InteractionResult,
		TimeToInteract:    metric.TimeToInteract,

		MediaId:           metric.MediaId,
		MediaType:         metric.MediaType,
		PlaybackStarted:   metric.PlaybackStarted,
		PlaybackCompleted: metric.PlaybackCompleted,
		PlaybackDuration:  metric.PlaybackDuration,

		CompletionStatus: metric.CompletionStatus,
		DeviceInfo:       metric.DeviceInfo,
		AppVersion:       metric.AppVersion,

		CreatedAt: metric.CreatedAt,
	}

	if metric.TemplateId != nil {
		templateIdStr := metric.TemplateId.String()
		dto.TemplateId = &templateIdStr
	}

	if metric.IsComplete != nil {
		var isComplete uint8
		if *metric.IsComplete {
			isComplete = 1
		}
		dto.IsComplete = &isComplete
	}

	return dto, nil
}
