package rest

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/rs/zerolog"
)

func LoggerMiddleware(logger zerolog.Logger) fiber.Handler {
	return func(c fiber.Ctx) error {
		startedAt := time.Now()
		err := c.Next()
		duration := time.Since(startedAt)
		statusCode := c.Response().StatusCode()
		level := statusCodeToLevel(statusCode)

		l := logger.WithLevel(level).Str("method", c.Method()).
			Str("path", c.Path()).
			Int("status", statusCode).
			Dur("duration", duration)

		if err != nil {
			l = l.Err(err)
		}

		l.Msg("")

		return nil
	}
}

func statusCodeToLevel(code int) zerolog.Level {
	if code >= 500 {
		return zerolog.ErrorLevel
	}
	if code >= 400 {
		return zerolog.WarnLevel
	}
	return zerolog.InfoLevel
}
