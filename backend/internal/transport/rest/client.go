package rest

import (
	"github.com/gofiber/fiber/v3"
)

// clientSignIn authenticates client applications and returns access tokens
// @Summary Client application sign-in
// @Description Authenticate client applications (mobile apps, web clients, etc.) using external identifiers and return JWT tokens for API access. This endpoint is designed for programmatic access by client applications rather than human users.
// @Tags Client Authentication
// @Accept json
// @Produce json
// @Param request body ClientSignInRequest true "Client application credentials"
// @Success 200 {object} ClientSignInResponse "Client authentication successful, returns external ID and access token"
// @Failure 400 {object} ErrorResponse "Bad request - invalid external ID format or missing required fields"
// @Router /api/v1/admin/client/sign-in [post]
func clientSignIn(ctx fiber.Ctx) error {
	return nil
}
