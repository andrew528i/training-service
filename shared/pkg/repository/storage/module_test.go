package storage

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"

	"aft/shared"
	"aft/shared/pkg/domain"
	"aft/shared/pkg/domain/module"
)

type ModuleStorageSuite struct {
	shared.Suite[any]
	storage domain.ModuleStorage
}

func (s *ModuleStorageSuite) SetupSuite() {
	s.Suite.SetupSuite()
	s.storage = NewModuleStorage()
}

func (s *ModuleStorageSuite) TestModules() {
	s.Run("get all modules", func() {
		modules, err := s.storage.Modules(s.Ctx, nil)
		s.Require().NoError(err)
		s.Require().Len(modules, 2)

		// Verify anonymous users module
		anonymousModule := s.findModuleByCode(modules, domain.ModuleCodeAnonymousUsers)
		s.Require().NotNil(anonymousModule)
		s.Equal("Анонимные пользователи", anonymousModule.Name)
		s.Equal("Модуль позволяет клиентам проходить аутентификацию без внешнего идентификатора", anonymousModule.Description)
		s.Equal(1, anonymousModule.Version)
		s.NotEqual(uuid.Nil, anonymousModule.Id())

		// Verify extended statistics module
		statsModule := s.findModuleByCode(modules, domain.ModuleCodeExtendedStatistics)
		s.Require().NotNil(statsModule)
		s.Equal("Расширенная статистика", statsModule.Name)
		s.Equal("Позволяет получать расширенную статистку по прохождения тренировок", statsModule.Description)
		s.Equal(1, statsModule.Version)
		s.NotEqual(uuid.Nil, statsModule.Id())
	})

	s.Run("get modules with empty request", func() {
		req := &domain.GetModulesRequest{}
		modules, err := s.storage.Modules(s.Ctx, req)
		s.Require().NoError(err)
		s.Len(modules, 2)
	})

	s.Run("filter by single code", func() {
		req := &domain.GetModulesRequest{
			Codes: []string{domain.ModuleCodeAnonymousUsers},
		}
		modules, err := s.storage.Modules(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(modules, 1)
		s.Equal(domain.ModuleCodeAnonymousUsers, modules[0].Code)
	})

	s.Run("filter by multiple codes", func() {
		req := &domain.GetModulesRequest{
			Codes: []string{domain.ModuleCodeAnonymousUsers, domain.ModuleCodeExtendedStatistics},
		}
		modules, err := s.storage.Modules(s.Ctx, req)
		s.Require().NoError(err)
		s.Len(modules, 2)
	})

	s.Run("filter by single id", func() {
		allModules, err := s.storage.Modules(s.Ctx, nil)
		s.Require().NoError(err)
		targetModule := allModules[0]

		req := &domain.GetModulesRequest{
			Ids: []uuid.UUID{targetModule.Id()},
		}
		modules, err := s.storage.Modules(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(modules, 1)
		s.Equal(targetModule.Id(), modules[0].Id())
		s.Equal(targetModule.Code, modules[0].Code)
	})

	s.Run("filter by multiple ids", func() {
		allModules, err := s.storage.Modules(s.Ctx, nil)
		s.Require().NoError(err)

		ids := []uuid.UUID{allModules[0].Id(), allModules[1].Id()}
		req := &domain.GetModulesRequest{Ids: ids}
		modules, err := s.storage.Modules(s.Ctx, req)
		s.Require().NoError(err)
		s.Len(modules, 2)
	})

	s.Run("combined filters - code and id", func() {
		allModules, err := s.storage.Modules(s.Ctx, nil)
		s.Require().NoError(err)
		targetModule := allModules[0]

		req := &domain.GetModulesRequest{
			Codes: []string{targetModule.Code},
			Ids:   []uuid.UUID{targetModule.Id()},
		}
		modules, err := s.storage.Modules(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(modules, 1)
		s.Equal(targetModule.Code, modules[0].Code)
	})

	s.Run("non-existing code", func() {
		req := &domain.GetModulesRequest{
			Codes: []string{"non_existing_module"},
		}
		modules, err := s.storage.Modules(s.Ctx, req)
		s.Require().NoError(err)
		s.Empty(modules)
	})

	s.Run("non-existing id", func() {
		req := &domain.GetModulesRequest{
			Ids: []uuid.UUID{uuid.New()},
		}
		modules, err := s.storage.Modules(s.Ctx, req)
		s.Require().NoError(err)
		s.Empty(modules)
	})

	s.Run("mixed existing and non-existing codes", func() {
		req := &domain.GetModulesRequest{
			Codes: []string{domain.ModuleCodeAnonymousUsers, "non_existing_module"},
		}
		modules, err := s.storage.Modules(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(modules, 1)
		s.Equal(domain.ModuleCodeAnonymousUsers, modules[0].Code)
	})
}

func (s *ModuleStorageSuite) TestModuleParameters() {
	s.Run("anonymous users params", func() {
		req := &domain.GetModulesRequest{
			Codes: []string{domain.ModuleCodeAnonymousUsers},
		}
		modules, err := s.storage.Modules(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(modules, 1)

		var params module.AnonymousUserParams
		err = json.Unmarshal(modules[0].Params, &params)
		s.Require().NoError(err)
		s.Equal("anon", params.UsernamePrefix)
	})

	s.Run("extended statistics params", func() {
		req := &domain.GetModulesRequest{
			Codes: []string{domain.ModuleCodeExtendedStatistics},
		}
		modules, err := s.storage.Modules(s.Ctx, req)
		s.Require().NoError(err)
		s.Require().Len(modules, 1)

		var params module.ExtendedStatisticsParams
		err = json.Unmarshal(modules[0].Params, &params)
		s.Require().NoError(err)
	})
}

func (s *ModuleStorageSuite) TestModuleIdGeneration() {
	s.Run("id consistency", func() {
		modules1, err := s.storage.Modules(s.Ctx, nil)
		s.Require().NoError(err)

		modules2, err := s.storage.Modules(s.Ctx, nil)
		s.Require().NoError(err)

		s.Require().Len(modules1, len(modules2))
		for i := range modules1 {
			s.Equal(modules1[i].Id(), modules2[i].Id(), "module IDs should be consistent across calls")
		}
	})

	s.Run("unique ids", func() {
		modules, err := s.storage.Modules(s.Ctx, nil)
		s.Require().NoError(err)

		ids := make(map[uuid.UUID]bool)
		for _, m := range modules {
			s.False(ids[m.Id()], "module IDs should be unique")
			ids[m.Id()] = true
		}
	})
}

func (s *ModuleStorageSuite) findModuleByCode(modules []*domain.Module, code string) *domain.Module {
	for _, m := range modules {
		if m.Code == code {
			return m
		}
	}
	return nil
}

func TestModuleStorageSuite(t *testing.T) {
	suite.Run(t, new(ModuleStorageSuite))
}
