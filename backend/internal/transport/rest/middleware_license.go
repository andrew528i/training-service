package rest

import (
	"github.com/gofiber/fiber/v3"

	"aft/shared/pkg/domain"
)

func LicenseMiddleware(licenseAppService domain.LicenseAppService) fiber.Handler {
	return func(c fiber.Ctx) error {
		activeLicense, err := licenseAppService.ActiveLicense(c.Context())
		if err != nil {
			return fiber.NewError(fiber.StatusPaymentRequired, err.Error())
		}

		if err = licenseAppService.IsValidLicense(c.Context(), activeLicense); err != nil {
			return fiber.NewError(fiber.StatusPaymentRequired, err.Error())
		}

		return c.Next()
	}
}
