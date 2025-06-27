package application

import (
	"context"

	"aft/backend/internal/domain"
	sharedDomain "aft/shared/pkg/domain"
)

func NewTemplateAppService(
	templateStorage domain.TemplateStorage,
	journalStorage sharedDomain.JournalStorage,
	templateArchiveService domain.TemplateArchiveService,
) domain.TemplateAppService {
	return &templateAppService{
		templateStorage:        templateStorage,
		journalStorage:         journalStorage,
		templateArchiveService: templateArchiveService,
	}
}

type templateAppService struct {
	templateStorage        domain.TemplateStorage
	journalStorage         sharedDomain.JournalStorage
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

	userSession, err := sharedDomain.GetUserSession(ctx)
	if err == nil {
		for _, template := range templates {
			_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewTemplateUploadJournalEntry(userSession, template))
		}
	}

	return templates, nil
}

func (s *templateAppService) Templates(ctx context.Context) ([]*domain.Template, error) {
	templates, err := s.templateStorage.Templates(ctx, &domain.GetTemplatesRequest{
		IncludeArchived: true,
	})
	if err != nil {
		return nil, err
	}

	userSession, err := sharedDomain.GetUserSession(ctx)
	if err == nil {
		_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewTemplateListJournalEntry(userSession))
	}

	return templates, nil
}

func (s *templateAppService) UpdateTemplate(ctx context.Context, req *domain.UpdateTemplateRequest) (*domain.Template, error) {
	template, err := s.templateStorage.UpdateTemplate(ctx, req)
	if err != nil {
		return nil, err
	}

	userSession, err := sharedDomain.GetUserSession(ctx)
	if err == nil {
		if req.UpdateArchivedAt {
			if req.ArchivedAt == nil {
				_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewTemplateActivateJournalEntry(userSession, template))
			} else {
				_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewTemplateDeactivateJournalEntry(userSession, template))
			}
		}

		_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewTemplateUpdateJournalEntry(userSession, template))
	}

	return template, nil
}
