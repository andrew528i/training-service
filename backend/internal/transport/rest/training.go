package rest

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"aft/backend/internal/domain"
)

type trainingHandler struct {
	trainingAppService domain.TrainingAppService
	templateAppService domain.TemplateAppService
}

func newTrainingHandler(trainingAppService domain.TrainingAppService, templateAppService domain.TemplateAppService) *trainingHandler {
	return &trainingHandler{
		trainingAppService: trainingAppService,
		templateAppService: templateAppService,
	}
}

// getTrainings retrieves all training sessions
// @Summary Get training sessions
// @Description Retrieves a list of all training sessions for the authenticated client user
// @Tags Client - Training
// @Security BearerAuth
// @Produce json
// @Success 200 {array} Training "Training sessions retrieved successfully"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Router /training [get]
func (h *trainingHandler) getTrainings(c fiber.Ctx) error {
	// Get user ID from client context
	user, err := GetUserFromContext(c)
	if err != nil {
		return err
	}

	// Create request for trainings for this user
	req := &domain.GetTrainingsRequest{
		UserIds: []uuid.UUID{user.Id},
	}

	// Get trainings from app service
	trainings, err := h.trainingAppService.Trainings(c.Context(), req)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	// Get all templates to lookup by ID
	templates, err := h.templateAppService.Templates(c.Context())
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	// Create a map for quick template lookup
	templateMap := make(map[uuid.UUID]*domain.Template)
	for _, template := range templates {
		templateMap[template.Id] = template
	}

	// Convert to REST models
	var apiTrainings []*Training
	for _, training := range trainings {
		template, exists := templateMap[training.TemplateId]
		if !exists {
			// Skip trainings for templates that no longer exist
			continue
		}

		apiTraining := NewTrainingWithTemplate(training, template)
		apiTrainings = append(apiTrainings, apiTraining)
	}

	return c.JSON(apiTrainings)
}

// startTraining creates a new training session
// @Summary Start new training
// @Description Creates and starts a new training session with specified template
// @Tags Client - Training
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body StartTrainingRequest true "Training start request"
// @Success 201 {object} Training "Training session started successfully"
// @Failure 400 {object} ErrorResponse "Bad request or validation error"
// @Router /training [post]
func (h *trainingHandler) startTraining(c fiber.Ctx) error {
	// Get user ID from client context
	user, err := GetUserFromContext(c)
	if err != nil {
		return err
	}

	// Parse request
	var req StartTrainingRequest
	if err := c.Bind().JSON(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	// Parse template ID
	templateId, err := req.TemplateUUID()
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	// Start training - now returns both training and template
	training, template, err := h.trainingAppService.StartTraining(c.Context(), templateId, user.Id)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(NewTrainingWithTemplate(training, template))
}

// updateTraining updates an existing training session
// @Summary Update training session
// @Description Updates the status of an existing training session
// @Tags Client - Training
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param training_id path string true "Training ID"
// @Param request body UpdateTrainingRequest true "Training update request"
// @Success 200 {object} Training "Training session updated successfully"
// @Failure 400 {object} ErrorResponse "Bad request or validation error"
// @Router /training/{training_id} [put]
func (h *trainingHandler) updateTraining(c fiber.Ctx) error {
	// Get user ID from client context
	user, err := GetUserFromContext(c)
	if err != nil {
		return err
	}

	// Parse training ID from path
	trainingId, err := uuid.Parse(c.Params("training_id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	// Parse request body
	var req UpdateTrainingRequest
	if err = c.Bind().JSON(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	// Update training - now returns both training and template
	training, template, err := h.trainingAppService.UpdateTraining(c.Context(), req.ToDomain(trainingId, user.Id))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(NewTrainingWithTemplate(training, template))
}
