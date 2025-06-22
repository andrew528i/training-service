package rest

import (
	"errors"

	"github.com/gofiber/fiber/v3"
)

func ErrorMiddleware(c fiber.Ctx) error {
	err := c.Next()
	if err == nil {
		return nil
	}

	statusCode := c.Response().StatusCode()
	response := ErrorResponse{Error: err.Error()}

	var fiberErr *fiber.Error

	if errors.As(err, &fiberErr) {
		statusCode = fiberErr.Code
	}

	return c.Status(statusCode).JSON(response)
}
