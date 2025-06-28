package rest

import (
	"encoding/json"

	"github.com/gofiber/fiber/v3"

	sharedDomain "aft/shared/pkg/domain"
)

func newLicenseHandler(licenseAppService sharedDomain.LicenseAppService) *licenseHandler {
	return &licenseHandler{licenseAppService: licenseAppService}
}

type licenseHandler struct {
	licenseAppService sharedDomain.LicenseAppService
}

// uploadLicense uploads a new license file and stores it in the system
// @Summary Upload license file
// @Description Upload a new license file as a JSON file containing license data, modules, and signature. The file is validated and stored in the system for license management.
// @Tags Admin - License Management
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param file formData file true "JSON file containing license data"
// @Success 200 {object} License "License uploaded and processed successfully"
// @Failure 400 {object} ErrorResponse "Bad request - invalid file format, missing file, or invalid license data"
// @Router /api/v1/admin/license [post]
func (h *licenseHandler) uploadLicense(c fiber.Ctx) error {
	file, err := c.FormFile("file")
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	fileContent, err := file.Open()
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	defer fileContent.Close()

	var license sharedDomain.License
	if err = json.NewDecoder(fileContent).Decode(&license); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	if err = h.licenseAppService.CreateLicense(c.Context(), &license); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(NewLicense(&license))
}

// getLicenses retrieves a list of licenses with optional filtering
// @Summary Get licenses list
// @Description Retrieve a list of all licenses in the system with their details, including status, expiration dates, and available modules. Supports filtering by license IDs.
// @Tags Admin - License Management
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param ids query []string false "License IDs to filter by (comma-separated UUIDs)"
// @Success 200 {object} LicensesResponse "List of licenses retrieved successfully"
// @Failure 400 {object} ErrorResponse "Bad request - invalid parameters or UUID format"
// @Router /api/v1/admin/license [get]
func (h *licenseHandler) getLicenses(c fiber.Ctx) error {
	req, err := NewGetLicensesRequestFromQuery(c)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	licenses, err := h.licenseAppService.Licenses(c.Context(), req)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(NewLicensesResponse(licenses))
}

// createLicense create a new license
// @Summary Create a new license
// @Description Creates a new license
// @Tags Admin - License Management
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body License true "License body"
// @Success 200 {object} LicensesResponse "List of licenses retrieved successfully"
// @Failure 400 {object} ErrorResponse "Bad request - invalid parameters"
// @Router /api/v1/admin/license [post]
func (h *licenseHandler) createLicense(c fiber.Ctx) error {
	var req License
	if err := c.Bind().JSON(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	//req.to

	//licenses, err := h.licenseAppService.CreateLicense(c.Context(), req)
	//if err != nil {
	//	return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	//}

	return c.JSON(NewLicensesResponse(nil))
}

// downloadLicense retrieves a list of licenses with optional filtering
// @Summary Get licenses list
// @Description Retrieve a list of all licenses in the system with their details, including status, expiration dates, and available modules. Supports filtering by license IDs.
// @Tags Admin - License Management
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param ids query []string false "License IDs to filter by (comma-separated UUIDs)"
// @Success 200 {object} LicensesResponse "List of licenses retrieved successfully"
// @Failure 400 {object} ErrorResponse "Bad request - invalid parameters or UUID format"
// @Router /api/v1/admin/license/download/{license_id} [get]
func (h *licenseHandler) downloadLicense(c fiber.Ctx) error {

	//licenses, err := h.licenseAppService.Licenses(c.Context(), req)
	//if err != nil {
	//	return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	//}

	return c.JSON(NewLicensesResponse(nil))
}
