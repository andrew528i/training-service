package rest

import (
	"github.com/gofiber/fiber/v3"
)

// uploadLicense uploads a new license file
// @Summary Upload license file
// @Description Upload a new license file as a JSON file. The license file should contain all necessary license information including modules, expiration dates, and signature.
// @Tags Admin - License Management
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "JSON file containing license data"
// @Success 200 {object} License "License uploaded and processed successfully"
// @Failure 400 {object} ErrorResponse "Bad request - invalid file format, missing file, or invalid license data"
// @Security BearerAuth
// @Router /api/v1/admin/license [post]
func uploadLicense(ctx fiber.Ctx) error {
	return nil
}

// getLicenses retrieves a list of all licenses
// @Summary Get licenses list
// @Description Retrieve a list of all licenses in the system with their details, including status, expiration dates, and available modules.
// @Tags Admin - License Management
// @Accept json
// @Produce json
// @Success 200 {object} LicensesResponse "List of licenses retrieved successfully"
// @Failure 400 {object} ErrorResponse "Bad request - invalid parameters"
// @Security BearerAuth
// @Router /api/v1/admin/license [get]
func getLicenses(ctx fiber.Ctx) error {
	return nil
}
