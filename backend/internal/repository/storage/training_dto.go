package storage

import (
	"time"

	"github.com/google/uuid"

	"aft/backend/internal/domain"
)

type trainingDto struct {
	Id          uuid.UUID  `db:"id"`
	TemplateId  uuid.UUID  `db:"template_id"`
	UserId      uuid.UUID  `db:"user_id"`
	Status      string     `db:"status"`
	CompletedAt *time.Time `db:"completed_at"`
	CreatedAt   time.Time  `db:"created_at"`
}

// Converter methods
func (dto *trainingDto) toDomain() (*domain.Training, error) {
	training := &domain.Training{
		Id:          dto.Id,
		TemplateId:  dto.TemplateId,
		UserId:      dto.UserId,
		Status:      dto.Status,
		CompletedAt: dto.CompletedAt,
	}

	return training, nil
}

func toTrainingDto(training *domain.Training) (*trainingDto, error) {
	dto := &trainingDto{
		Id:          training.Id,
		TemplateId:  training.TemplateId,
		UserId:      training.UserId,
		Status:      training.Status,
		CompletedAt: training.CompletedAt,
		CreatedAt:   time.Now(),
	}

	return dto, nil
}
