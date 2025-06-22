package rest

import (
	"github.com/google/uuid"

	"aft/backend/internal/domain"
)

// TODO: status can have only values `new` `pending` and `completed`

// Training represents a phishing training session
// @Description Training session with template and status information
type Training struct {
	// Training ID
	// @Description Unique identifier for the training session
	// @Example 123e4567-e89b-12d3-a456-426614174000
	Id uuid.UUID `json:"id" binding:"required" validate:"required" example:"123e4567-e89b-12d3-a456-426614174000" swaggertype:"string"`

	// Training status
	// @Description Current status of the training (new, pending, completed)
	// @Example pending
	Status string `json:"status" binding:"required" validate:"required,oneof=new pending completed" example:"pending"`

	// Training template
	// @Description Template used for this training session
	Template *Template `json:"template" binding:"required" validate:"required"`
} // @name Training

// StartTrainingRequest represents request to start a new training
// @Description Request payload for starting a new training session
type StartTrainingRequest struct {
	// Template ID
	// @Description ID of the template to use for training
	// @Example 456e7890-e12b-34d5-a678-901234567890
	TemplateId string `json:"template_id" binding:"required" validate:"required" example:"456e7890-e12b-34d5-a678-901234567890" swaggertype:"string"`
} // @name StartTrainingRequest

func (req *StartTrainingRequest) TemplateUUID() (uuid.UUID, error) {
	return uuid.Parse(req.TemplateId)
}

// UpdateTrainingRequest represents request to update training status
// @Description Request payload for updating training status
type UpdateTrainingRequest struct {
	// Training status
	// @Description New status for the training (new, pending, completed)
	// @Example completed
	Status string `json:"status" binding:"required" validate:"required,oneof=new pending completed" example:"completed"`
} // @name UpdateTrainingRequest

func (req *UpdateTrainingRequest) ToDomain(trainingId, userId uuid.UUID) *domain.UpdateTrainingRequest {
	return &domain.UpdateTrainingRequest{
		Id:     trainingId,
		UserId: userId,
		Status: req.Status,
	}
}

func NewTrainingWithTemplate(domainTraining *domain.Training, domainTemplate *domain.Template) *Training {
	return &Training{
		Id:       domainTraining.Id,
		Status:   domainTraining.Status,
		Template: NewTemplate(domainTemplate),
	}
}
