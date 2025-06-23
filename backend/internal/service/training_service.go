package service

import (
	"context"

	"github.com/google/uuid"

	"aft/backend/internal/domain"
)

// TrainingWithTemplate represents a training with its associated template
type TrainingWithTemplate struct {
	Training *domain.Training
	Template *domain.Template
}

func NewTrainingService(
	templateStorage domain.TemplateStorage,
	trainingStorage domain.TrainingStorage,
) domain.TrainingService {
	return &trainingService{
		templateStorage: templateStorage,
		trainingStorage: trainingStorage,
	}
}

type trainingService struct {
	templateStorage domain.TemplateStorage
	trainingStorage domain.TrainingStorage
}

func (s *trainingService) Trainings(ctx context.Context, req *domain.GetTrainingsRequest) ([]*domain.Training, error) {
	// Get all active templates (non-archived)
	templates, err := s.templateStorage.Templates(ctx, &domain.GetTemplatesRequest{
		IncludeArchived: false,
	})
	if err != nil {
		return nil, err
	}

	// Filter active templates and get their IDs
	var activeTemplateIds []uuid.UUID
	for _, template := range templates {
		if template.ArchivedAt == nil {
			activeTemplateIds = append(activeTemplateIds, template.Id)
		}
	}

	if len(activeTemplateIds) == 0 {
		return []*domain.Training{}, nil
	}

	// Get existing trainings from database
	existingTrainings, err := s.trainingStorage.GetTrainings(ctx, &domain.GetTrainingsRequest{
		TemplateIds: activeTemplateIds,
		UserIds:     req.UserIds,
	})
	if err != nil {
		return nil, err
	}

	// Create map of existing trainings
	existingMap := make(map[uuid.UUID]bool)
	for _, training := range existingTrainings {
		existingMap[training.Id] = true
	}

	// Build complete result: existing + virtual trainings
	var result []*domain.Training
	result = append(result, existingTrainings...)

	// Add virtual trainings for missing combinations
	for _, templateId := range activeTemplateIds {
		for _, userId := range req.UserIds {
			virtualTraining := &domain.Training{
				TemplateId: templateId,
				UserId:     userId,
				Status:     domain.TrainingStatusNew,
			}

			// Let validate generate the deterministic ID
			if err := virtualTraining.Validate(); err != nil {
				return nil, err
			}

			// Only add if not already in database
			if !existingMap[virtualTraining.Id] {
				result = append(result, virtualTraining)
			}
		}
	}

	return result, nil
}
