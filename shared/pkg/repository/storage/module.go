package storage

import (
	"context"
	"encoding/json"
	"slices"

	"aft/shared"
	"aft/shared/pkg/domain"
	"aft/shared/pkg/domain/module"
)

func NewModuleStorage() domain.ModuleStorage {
	return &moduleStorage{}
}

type moduleStorage struct{}

func (s *moduleStorage) Modules(ctx context.Context, req *domain.GetModulesRequest) ([]*domain.Module, error) {
	// Anonymous users
	anonymousUsersDefaultParams := &module.AnonymousUserParams{
		UsernamePrefix: "anon",
	}
	anonymousUsersDefaultParamsJson, err := json.Marshal(anonymousUsersDefaultParams)
	if err != nil {
		return nil, err
	}

	// Extended statistics
	extendedStatisticsDefaultParams := &module.ExtendedStatisticsParams{}
	extendedStatisticsDefaultParamsJson, err := json.Marshal(extendedStatisticsDefaultParams)
	if err != nil {
		return nil, err
	}

	modules := []*domain.Module{
		{
			Code:        domain.ModuleCodeAnonymousUsers,
			Name:        "Анонимные пользователи",
			Description: "Модуль позволяет клиентам проходить аутентификацию без внешнего идентификатора",
			Params:      anonymousUsersDefaultParamsJson,
			Version:     1,
		}, {
			Code:        domain.ModuleCodeExtendedStatistics,
			Name:        "Расширенная статистика",
			Description: "Позволяет получать расширенную статистку по прохождения тренировок",
			Params:      extendedStatisticsDefaultParamsJson,
			Version:     1,
		},
	}

	if req == nil {
		return modules, nil
	}

	return shared.Filter(modules, func(m *domain.Module) bool {
		// no filters
		if len(req.Codes)+len(req.Ids) == 0 {
			return true
		}

		if len(req.Ids) > 0 {
			if slices.Contains(req.Ids, m.Id()) {
				return true
			}
		}

		if len(req.Codes) > 0 {
			if slices.Contains(req.Codes, m.Code) {
				return true
			}
		}

		return false
	}), nil
}
