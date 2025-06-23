package application

import (
	"context"

	"github.com/google/uuid"

	"aft/backend/internal/domain"
)

func NewTrainingAppService(
	trainingService domain.TrainingService,
	trainingStorage domain.TrainingStorage,
	templateStorage domain.TemplateStorage,
) domain.TrainingAppService {
	return &trainingAppService{
		trainingService: trainingService,
		trainingStorage: trainingStorage,
		templateStorage: templateStorage,
	}
}

type trainingAppService struct {
	trainingService domain.TrainingService
	trainingStorage domain.TrainingStorage
	templateStorage domain.TemplateStorage
}

func (s *trainingAppService) Trainings(ctx context.Context, req *domain.GetTrainingsRequest) ([]*domain.Training, error) {
	return s.trainingService.Trainings(ctx, req)
}

func (s *trainingAppService) UpdateTraining(ctx context.Context, req *domain.UpdateTrainingRequest) (*domain.Training, *domain.Template, error) {
	templates, err := s.templateStorage.Templates(ctx, &domain.GetTemplatesRequest{
		IncludeArchived: false,
	})
	if err != nil {
		return nil, nil, err
	}

	// Find matching template
	var selectedTemplate *domain.Template
	for _, template := range templates {
		if template.Id == req.Id {
			selectedTemplate = template
			break
		}
	}

	if selectedTemplate == nil {
		return nil, nil, domain.ErrTemplateNotFound
	}

	// Update training in storage
	err = s.trainingStorage.UpdateTraining(ctx, req)
	if err != nil {
		return nil, nil, err
	}

	// Get updated training
	trainings, err := s.trainingStorage.GetTrainings(ctx, &domain.GetTrainingsRequest{
		Ids: []uuid.UUID{req.Id},
	})
	if err != nil {
		return nil, nil, err
	}

	if len(trainings) == 0 {
		return nil, nil, domain.ErrTrainingValidate
	}

	training := trainings[0]

	return training, selectedTemplate, nil
}

func (s *trainingAppService) StartTraining(ctx context.Context, templateId, userId uuid.UUID) (*domain.Training, *domain.Template, error) {
	templates, err := s.templateStorage.Templates(ctx, &domain.GetTemplatesRequest{
		IncludeArchived: false,
	})
	if err != nil {
		return nil, nil, err
	}

	// Find matching template
	var selectedTemplate *domain.Template
	for _, template := range templates {
		if template.Id == templateId {
			selectedTemplate = template
			break
		}
	}

	if selectedTemplate == nil {
		return nil, nil, domain.ErrTemplateNotFound
	}

	// Check if training already exists
	existingTrainings, err := s.trainingStorage.GetTrainings(ctx, &domain.GetTrainingsRequest{
		TemplateIds: []uuid.UUID{templateId},
		UserIds:     []uuid.UUID{userId},
	})
	if err != nil {
		return nil, nil, err
	}

	// If training exists and is not completed, return existing training
	for _, training := range existingTrainings {
		if training.Status != domain.TrainingStatusCompleted {
			return training, selectedTemplate, nil
		}
	}

	training := &domain.Training{
		TemplateId: templateId,
		UserId:     userId,
		Status:     domain.TrainingStatusNew,
	}

	err = training.Validate()
	if err != nil {
		return nil, nil, err
	}

	err = s.trainingStorage.CreateTraining(ctx, training)
	if err != nil {
		return nil, nil, err
	}

	return training, selectedTemplate, nil
}
