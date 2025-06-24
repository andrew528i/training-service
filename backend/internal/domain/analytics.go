package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type AnalyticsMetric struct {
	Id             uuid.UUID
	UserId         uuid.UUID
	SessionId      *string
	TemplateId     *uuid.UUID
	EventType      string
	EventTimestamp time.Time
	Platform       *string

	// Screen usage metrics
	ScreenId       *string
	ScreenType     *string
	EntryTimestamp *time.Time
	ExitTimestamp  *time.Time
	TimeSpent      *uint32
	IsComplete     *bool

	// Navigation metrics
	NavigationType      *string
	NavigationTimestamp *time.Time
	FromScreenId        *string
	ToScreenId          *string

	// Interactive element metrics
	ElementId         *string
	ElementType       *string
	ActionTimestamp   *time.Time
	InteractionType   *string
	InteractionResult *string
	TimeToInteract    *uint32

	// Media metrics
	MediaId           *string
	MediaType         *string
	PlaybackStarted   *time.Time
	PlaybackCompleted *time.Time
	PlaybackDuration  *uint32

	// Session metrics
	CompletionStatus *string
	DeviceInfo       *string
	AppVersion       *string

	CreatedAt time.Time
}

func (s *AnalyticsMetric) Validate() error {
	if s.Id == uuid.Nil {
		s.Id = uuid.New()
	}

	if s.Id == uuid.Nil {
		return ErrAnalyticsMissingUser
	}

	if s.CreatedAt.IsZero() {
		s.CreatedAt = time.Now()
	}

	return nil
}

type GetAnalyticsMetricsRequest struct {
	UserIds     []uuid.UUID
	SessionIds  []string
	TemplateIds []uuid.UUID
	EventTypes  []string
	Platforms   []string
	FromTime    *time.Time
	ToTime      *time.Time
	Limit       int
	Offset      int
}

type AnalyticsStorage interface {
	CreateAnalyticsMetrics(ctx context.Context, metrics ...*AnalyticsMetric) ([]*AnalyticsMetric, error)
	AnalyticsMetrics(ctx context.Context, req *GetAnalyticsMetricsRequest) ([]*AnalyticsMetric, error)
}

type AnalyticsAppService interface {
	CreateAnalyticsMetrics(ctx context.Context, metrics ...*AnalyticsMetric) ([]*AnalyticsMetric, error)
	AnalyticsMetrics(ctx context.Context, req *GetAnalyticsMetricsRequest) ([]*AnalyticsMetric, error)
}
