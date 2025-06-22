package rest

import (
	"github.com/gofiber/fiber/v3"

	"aft/backend/internal/domain"
)

func NewClientHandler(clientAppService domain.ClientAppService) *clientHandler {
	return &clientHandler{
		clientAppService: clientAppService,
	}
}

type clientHandler struct {
	clientAppService domain.ClientAppService
}

// clientSignIn handles client authentication requests
// @Summary Client sign-in
// @Description Authenticate a client using external ID and return session with tokens
// @Tags Client - Authentication
// @Accept json
// @Produce json
// @Param request body ClientSignInRequest true "Client sign-in credentials"
// @Success 200 {object} ClientSession "Client authenticated successfully"
// @Failure 400 {object} ErrorResponse "Bad request - invalid request body"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /api/v1/client/sign-in [post]
func (s *clientHandler) clientSignIn(c fiber.Ctx) error {
	var req ClientSignInRequest
	if err := c.Bind().JSON(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	clientSession, err := s.clientAppService.ClientSignIn(c.Context(), req.ToDomain())
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	c.Set(fiber.HeaderAuthorization, "Bearer "+clientSession.Token)

	return c.JSON(NewClientSession(clientSession))
}
