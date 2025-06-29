package application

import (
	"context"

	sharedDomain "aft/shared/pkg/domain"
)

func NewModuleAppService(moduleStorage sharedDomain.ModuleStorage) sharedDomain.ModuleAppService {
	return &moduleAppService{moduleAppService: moduleStorage}
}

type moduleAppService struct {
	moduleAppService sharedDomain.ModuleAppService
}

func (s *moduleAppService) Modules(ctx context.Context, req *sharedDomain.GetModulesRequest) ([]*sharedDomain.Module, error) {
	return s.moduleAppService.Modules(ctx, req)
}
