package application

import (
	"context"
	"time"

	"aft/backend/internal/domain"

	"github.com/google/uuid"
)

func NewTemplateAppService(
	templateStorage domain.TemplateStorage,
	templateArchiveService domain.TemplateArchiveService,
) domain.TemplateAppService {
	return &templateAppService{
		templateStorage:        templateStorage,
		templateArchiveService: templateArchiveService,
	}
}

type templateAppService struct {
	templateStorage        domain.TemplateStorage
	templateArchiveService domain.TemplateArchiveService
}

func (s *templateAppService) UploadTemplates(ctx context.Context, files [][]byte) ([]*domain.Template, error) {
	var templates []*domain.Template

	for _, fileData := range files {
		template, err := s.templateArchiveService.ExtractArchive(ctx, fileData)
		if err != nil {
			return nil, err
		}

		if err := s.templateStorage.CreateTemplate(ctx, template); err != nil {
			return nil, err
		}

		templates = append(templates, template)
	}

	return templates, nil
}

func (s *templateAppService) GetTemplates(ctx context.Context) ([]*domain.Template, error) {
	return s.templateStorage.QueryTemplates(ctx)
}

func (s *templateAppService) UpdateTemplate(ctx context.Context, req *domain.UpdateTemplateRequest) (*domain.Template, error) {
	return s.templateStorage.UpdateTemplate(ctx, req)
}

func (s *templateAppService) ArchiveTemplate(ctx context.Context, id uuid.UUID) (*domain.Template, error) {
	now := time.Now()
	req := &domain.UpdateTemplateRequest{
		Id:         id,
		ArchivedAt: &now,
	}
	return s.templateStorage.UpdateTemplate(ctx, req)
}
