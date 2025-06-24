package storage

import (
	"context"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	sq "github.com/Masterminds/squirrel"

	"aft/backend/internal/domain"
)

var analyticsColumns = []string{
	"id",
	"user_id",
	"session_id",
	"template_id",
	"event_type",
	"event_timestamp",
	"platform",
	"screen_id",
	"screen_type",
	"entry_timestamp",
	"exit_timestamp",
	"time_spent",
	"is_complete",
	"navigation_type",
	"navigation_timestamp",
	"from_screen_id",
	"to_screen_id",
	"element_id",
	"element_type",
	"action_timestamp",
	"interaction_type",
	"interaction_result",
	"time_to_interact",
	"media_id",
	"media_type",
	"playback_started",
	"playback_completed",
	"playback_duration",
	"completion_status",
	"device_info",
	"app_version",
	"created_at",
}

func NewAnalyticsStorage(conn driver.Conn) domain.AnalyticsStorage {
	return &analyticsStorage{
		conn:  conn,
		chsql: sq.StatementBuilder.PlaceholderFormat(sq.Question),
	}
}

type analyticsStorage struct {
	conn  driver.Conn
	chsql sq.StatementBuilderType
}

func (s *analyticsStorage) CreateAnalyticsMetrics(ctx context.Context, metrics ...*domain.AnalyticsMetric) ([]*domain.AnalyticsMetric, error) {
	if len(metrics) == 0 {
		return metrics, nil
	}

	insertQuery := s.chsql.Insert("analytics_metrics").Columns(analyticsColumns...)

	for _, metric := range metrics {
		if err := metric.Validate(); err != nil {
			return nil, err
		}

		dto, err := toAnalyticsMetricDto(metric)
		if err != nil {
			return nil, err
		}

		insertQuery = insertQuery.Values(
			dto.Id,
			dto.UserId,
			dto.SessionId,
			dto.TemplateId,
			dto.EventType,
			dto.EventTimestamp,
			dto.Platform,
			dto.ScreenId,
			dto.ScreenType,
			dto.EntryTimestamp,
			dto.ExitTimestamp,
			dto.TimeSpent,
			dto.IsComplete,
			dto.NavigationType,
			dto.NavigationTimestamp,
			dto.FromScreenId,
			dto.ToScreenId,
			dto.ElementId,
			dto.ElementType,
			dto.ActionTimestamp,
			dto.InteractionType,
			dto.InteractionResult,
			dto.TimeToInteract,
			dto.MediaId,
			dto.MediaType,
			dto.PlaybackStarted,
			dto.PlaybackCompleted,
			dto.PlaybackDuration,
			dto.CompletionStatus,
			dto.DeviceInfo,
			dto.AppVersion,
			dto.CreatedAt,
		)
	}

	sql, args, err := insertQuery.ToSql()
	if err != nil {
		return nil, err
	}

	batch, err := s.conn.PrepareBatch(ctx, sql)
	if err != nil {
		return nil, err
	}

	for i := 0; i < len(metrics); i++ {
		startIdx := i * 32
		endIdx := startIdx + 32
		if endIdx > len(args) {
			endIdx = len(args)
		}

		if err := batch.Append(args[startIdx:endIdx]...); err != nil {
			return nil, err
		}
	}

	if err = batch.Send(); err != nil {
		return nil, err
	}

	return metrics, nil
}
func (s *analyticsStorage) AnalyticsMetrics(ctx context.Context, req *domain.GetAnalyticsMetricsRequest) ([]*domain.AnalyticsMetric, error) {
	query := s.chsql.Select(analyticsColumns...).From("analytics_metrics")

	if len(req.UserIds) > 0 {
		userIdStrings := make([]string, len(req.UserIds))
		for i, id := range req.UserIds {
			userIdStrings[i] = id.String()
		}
		query = query.Where(sq.Eq{"user_id": userIdStrings})
	}

	if len(req.SessionIds) > 0 {
		query = query.Where(sq.Eq{"session_id": req.SessionIds})
	}

	if len(req.TemplateIds) > 0 {
		templateIdStrings := make([]string, len(req.TemplateIds))
		for i, id := range req.TemplateIds {
			templateIdStrings[i] = id.String()
		}
		query = query.Where(sq.Eq{"template_id": templateIdStrings})
	}

	if len(req.EventTypes) > 0 {
		query = query.Where(sq.Eq{"event_type": req.EventTypes})
	}

	if len(req.Platforms) > 0 {
		query = query.Where(sq.Eq{"platform": req.Platforms})
	}

	if req.FromTime != nil {
		query = query.Where(sq.GtOrEq{"event_timestamp": *req.FromTime})
	}

	if req.ToTime != nil {
		query = query.Where(sq.LtOrEq{"event_timestamp": *req.ToTime})
	}

	query = query.OrderBy("event_timestamp DESC")

	limit := req.Limit
	if limit <= 0 {
		limit = 100
	}
	query = query.Limit(uint64(limit))

	if req.Offset > 0 {
		query = query.Offset(uint64(req.Offset))
	}

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := s.conn.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var metrics []*domain.AnalyticsMetric
	for rows.Next() {
		var dto analyticsMetricDto
		err := rows.Scan(
			&dto.Id,
			&dto.UserId,
			&dto.SessionId,
			&dto.TemplateId,
			&dto.EventType,
			&dto.EventTimestamp,
			&dto.Platform,
			&dto.ScreenId,
			&dto.ScreenType,
			&dto.EntryTimestamp,
			&dto.ExitTimestamp,
			&dto.TimeSpent,
			&dto.IsComplete,
			&dto.NavigationType,
			&dto.NavigationTimestamp,
			&dto.FromScreenId,
			&dto.ToScreenId,
			&dto.ElementId,
			&dto.ElementType,
			&dto.ActionTimestamp,
			&dto.InteractionType,
			&dto.InteractionResult,
			&dto.TimeToInteract,
			&dto.MediaId,
			&dto.MediaType,
			&dto.PlaybackStarted,
			&dto.PlaybackCompleted,
			&dto.PlaybackDuration,
			&dto.CompletionStatus,
			&dto.DeviceInfo,
			&dto.AppVersion,
			&dto.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		metrics = append(metrics, dto.toDomain())
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return metrics, nil
}
