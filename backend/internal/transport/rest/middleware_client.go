package rest

import (
	"strings"

	"github.com/gofiber/fiber/v3"

	"aft/backend/internal/domain"
	"aft/shared/pkg/transport/rest"
)

const ClientSessionKey = "client_session"

func NewClientMiddleware(clientAppService domain.ClientAppService) fiber.Handler {
	return func(c fiber.Ctx) error {
		token := strings.TrimPrefix(c.Get(fiber.HeaderAuthorization), "Bearer ")
		if token == "" {
			return fiber.NewError(fiber.StatusUnauthorized, domain.ErrClientUnauthorized.Error())
		}

		clientSession, err := clientAppService.VerifyClientToken(c.Context(), token)
		if err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, domain.ErrClientUnauthorized.Error())
		}

		// Store client session in context
		c.Locals(ClientSessionKey, clientSession)

		return c.Next()
	}
}

// GetUserFromContext retrieves the user from fiber context
func GetUserFromContext(c fiber.Ctx) (*rest.User, error) {
	session := fiber.Locals[*domain.ClientSession](c, ClientSessionKey)
	if session == nil {
		return nil, fiber.NewError(fiber.StatusInternalServerError, "client session not found in context")
	}

	// Create minimal Client from ClientCredentials
	user := &rest.User{
		Id:       session.ClientCredentials.UserId,
		Username: session.ClientCredentials.ExternalId,
		Email:    "",
		LdapDn:   "",
		Active:   nil,
	}

	return user, nil
}
