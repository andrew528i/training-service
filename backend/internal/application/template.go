package application

import (
	"context"

	"aft/backend/internal/domain"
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

		if err = s.templateStorage.CreateTemplate(ctx, template); err != nil {
			return nil, err
		}

		templates = append(templates, template)
	}

	return templates, nil
}

func (s *templateAppService) Templates(ctx context.Context) ([]*domain.Template, error) {
	return s.templateStorage.Templates(ctx, &domain.GetTemplatesRequest{
		IncludeArchived: true,
	})
}

func (s *templateAppService) UpdateTemplate(ctx context.Context, req *domain.UpdateTemplateRequest) (*domain.Template, error) {
	return s.templateStorage.UpdateTemplate(ctx, req)
}
