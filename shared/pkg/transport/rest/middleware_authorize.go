package rest

import (
	"context"
	"strings"

	"github.com/gofiber/fiber/v3"

	"aft/shared/pkg/domain"
)

const (
	UserSessionKey = "user_session"
	UserKey        = "user"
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
		c.Locals(UserSessionKey, userSession)
		c.Locals(UserKey, userSession.User)
		ctx := context.WithValue(c.Context(), UserSessionKey, userSession)
		c.SetContext(ctx)
		return c.Next()
	}
}

func GetUserSession(c fiber.Ctx) *domain.UserSession {
	return fiber.Locals[*domain.UserSession](c, UserSessionKey)
}
