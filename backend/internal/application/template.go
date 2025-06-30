package application

import (
	"context"

	"github.com/google/uuid"

	"aft/backend/internal/domain"
	sharedDomain "aft/shared/pkg/domain"
)

func NewTemplateAppService(
	templateStorage domain.TemplateStorage,
	journalStorage sharedDomain.JournalStorage,
	templateArchiveService domain.TemplateArchiveService,
	trainingStorage domain.TrainingStorage,
) domain.TemplateAppService {
	return &templateAppService{
		templateStorage:        templateStorage,
		journalStorage:         journalStorage,
		templateArchiveService: templateArchiveService,
		trainingStorage:        trainingStorage,
	}
}

type templateAppService struct {
	templateStorage        domain.TemplateStorage
	journalStorage         sharedDomain.JournalStorage
	templateArchiveService domain.TemplateArchiveService
	trainingStorage        domain.TrainingStorage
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

	for i := range templates {
		if err := s.enrichTemplateStatistics(ctx, templates[i]); err != nil {
			return nil, err
		}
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

	for i := range templates {
		if err := s.enrichTemplateStatistics(ctx, templates[i]); err != nil {
			return nil, err
		}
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

	if err = s.enrichTemplateStatistics(ctx, template); err != nil {
		return nil, err
	}

	return template, nil
}

func (s *templateAppService) enrichTemplateStatistics(ctx context.Context, template *domain.Template) error {
	if template.Statistics == nil {
		template.Statistics = &domain.TemplateStatistics{}
	}

	// Calculate started count (new + pending)
	startedCount, err := s.trainingStorage.CountTrainings(ctx, &domain.GetTrainingsRequest{
		TemplateIds: []uuid.UUID{template.Id},
		Statuses:    []domain.TrainingStatus{domain.TrainingStatusNew, domain.TrainingStatusPending},
	})
	if err != nil {
		return err
	}
	template.Statistics.StartedCount = startedCount

	// Calculate completed count
	completedCount, err := s.trainingStorage.CountTrainings(ctx, &domain.GetTrainingsRequest{
		TemplateIds: []uuid.UUID{template.Id},
		Statuses:    []domain.TrainingStatus{domain.TrainingStatusCompleted},
	})
	if err != nil {
		return err
	}
	template.Statistics.CompletedCount = completedCount
	return nil
}
