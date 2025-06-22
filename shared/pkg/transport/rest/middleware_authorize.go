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
			return fiber.NewError(fiber.StatusUnauthorized, domain.ErrUserUnauthorized.Error())
		}
		userSession, err := userService.VerifyUserToken(c.Context(), token)
		if err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, domain.ErrUserUnauthorized.Error())
		}
		c.Locals("user", userSession)
		return c.Next()
	}
}
