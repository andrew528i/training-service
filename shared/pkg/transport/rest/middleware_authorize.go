package rest

import (
	"strings"

	"github.com/gofiber/fiber/v3"

	"aft/shared/pkg/domain"
)

func AuthorizeMiddleware(userService domain.UserService) fiber.Handler {
	return func(c fiber.Ctx) error {
		token := strings.TrimPrefix(c.Get(fiber.HeaderAuthorization), "Bearer ")
		if token == "" {
			return SendErrorResponse(c, domain.ErrUserUnauthorized, fiber.StatusUnauthorized)
		}
		user, err := userService.VerifyUserToken(c.Context(), token)
		if err != nil {
			return SendErrorResponse(c, err, fiber.StatusUnauthorized)
		}
		c.Locals("user", user)
		return c.Next()
	}
}
