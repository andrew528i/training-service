package rest

import "github.com/gofiber/fiber/v3"

// getTrainings retrieves all training sessions
// @Summary Get training sessions
// @Description Retrieves a list of all training sessions
// @Tags Training
// @Security BearerAuth
// @Produce json
// @Success 200 {array} Training "Training sessions retrieved successfully"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Router /training [get]
func getTrainings(ctx fiber.Ctx) error {
	return nil
}

// startTraining creates a new training session
// @Summary Start new training
// @Description Creates and starts a new training session with specified template
// @Tags Training
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body StartTrainingRequest true "Training start request"
// @Success 201 {object} Training "Training session started successfully"
// @Failure 400 {object} ErrorResponse "Bad request or validation error"
// @Router /training [post]
func startTraining(ctx fiber.Ctx) error {
	return nil
}

// updateTraining updates an existing training session
// @Summary Update training session
// @Description Updates the status of an existing training session
// @Tags Training
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param training_id path string true "Training ID"
// @Param request body UpdateTrainingRequest true "Training update request"
// @Success 200 {object} Training "Training session updated successfully"
// @Failure 400 {object} ErrorResponse "Bad request or validation error"
// @Router /training/{training_id} [put]
func updateTraining(ctx fiber.Ctx) error {
	return nil
}
