package application

import (
	"context"

	"aft/backend/internal/domain"
)

func NewAnalyticsAppService(
	analyticsStorage domain.AnalyticsStorage,
) domain.AnalyticsAppService {
	return &analyticsAppService{
		analyticsStorage: analyticsStorage,
	}
}

type analyticsAppService struct {
	analyticsStorage domain.AnalyticsStorage
}

func (s *analyticsAppService) CreateAnalyticsMetrics(ctx context.Context, metrics ...*domain.AnalyticsMetric) ([]*domain.AnalyticsMetric, error) {
	return s.analyticsStorage.CreateAnalyticsMetrics(ctx, metrics...)
}

func (s *analyticsAppService) AnalyticsMetrics(ctx context.Context, req *domain.GetAnalyticsMetricsRequest) ([]*domain.AnalyticsMetric, error) {
	return s.analyticsStorage.AnalyticsMetrics(ctx, req)
}
