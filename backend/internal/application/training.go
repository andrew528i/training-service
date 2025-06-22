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
	// Update training in storage
	err := s.trainingStorage.UpdateTraining(ctx, req)
	if err != nil {
		return nil, nil, err
	}

	// Get the updated training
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

	// Get the template
	templates, err := s.templateStorage.Templates(ctx)
	if err != nil {
		return nil, nil, err
	}

	var template *domain.Template
	for _, t := range templates {
		if t.Id == training.TemplateId {
			template = t
			break
		}
	}

	if template == nil {
		return nil, nil, domain.ErrTrainingValidate // Template not found
	}

	return training, template, nil
}

func (s *trainingAppService) StartTraining(ctx context.Context, templateId, userId uuid.UUID) (*domain.Training, *domain.Template, error) {
	// First, get the template to validate it exists and is active
	templates, err := s.templateStorage.Templates(ctx)
	if err != nil {
		return nil, nil, err
	}

	var template *domain.Template
	for _, t := range templates {
		if t.Id == templateId {
			template = t
			break
		}
	}

	if template == nil {
		return nil, nil, domain.ErrTrainingValidate // Template not found
	}

	if template.ArchivedAt != nil {
		return nil, nil, domain.ErrTrainingValidate // Template is archived
	}

	// Create training with deterministic ID
	training := &domain.Training{
		TemplateId: templateId,
		UserId:     userId,
		Status:     domain.TrainingStatusPending,
	}

	// Validate to generate deterministic ID
	if err := training.Validate(); err != nil {
		return nil, nil, err
	}

	// Check if training already exists
	existingTrainings, err := s.trainingStorage.GetTrainings(ctx, &domain.GetTrainingsRequest{
		Ids: []uuid.UUID{training.Id},
	})
	if err != nil {
		return nil, nil, err
	}

	// If already exists, return existing training with template
	if len(existingTrainings) > 0 {
		return existingTrainings[0], template, nil
	}

	// Create new training in storage
	err = s.trainingStorage.CreateTraining(ctx, training)
	if err != nil {
		return nil, nil, err
	}

	return training, template, nil
}
