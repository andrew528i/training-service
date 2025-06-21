package rest

import "github.com/gofiber/fiber/v3"

func SendErrorResponse(c fiber.Ctx, err error, status int) error {
	if sendErr := c.SendStatus(status); sendErr != nil {
		return sendErr
	}
	return c.JSON(ErrorResponse{Error: err.Error()})
}

// ErrorResponse represents an error response from the API
// @description Standard error response format
type ErrorResponse struct {
	Error string `json:"error" example:"Invalid input data" description:"Error message describing what went wrong"`
} // @name ErrorResponse
