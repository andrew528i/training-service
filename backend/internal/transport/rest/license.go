package rest

import (
	"github.com/gofiber/fiber/v3"

	sharedDomain "aft/shared/pkg/domain"
	sharedRest "aft/shared/pkg/transport/rest"
)

func newLicenseHandler(
	licenseAppService sharedDomain.LicenseAppService,
	moduleAppService sharedDomain.ModuleAppService,
) *licenseHandler {
	return &licenseHandler{
		licenseAppService: licenseAppService,
		moduleAppService:  moduleAppService,
	}
}

type licenseHandler struct {
	licenseAppService sharedDomain.LicenseAppService
	moduleAppService  sharedDomain.ModuleAppService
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
func (s *licenseHandler) uploadLicense(c fiber.Ctx) error {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	file, err := fileHeader.Open()
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	defer file.Close()

	license, err := s.licenseAppService.UploadLicense(c.Context(), file)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	licenseApi, err := sharedRest.NewLicense(c.Context(), s.moduleAppService, license)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(licenseApi)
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
func (s *licenseHandler) getLicenses(c fiber.Ctx) error {
	req, err := sharedRest.NewGetLicensesRequestFromQuery(c)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	licenses, err := s.licenseAppService.Licenses(c.Context(), req)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	apiLicenses, err := NewLicensesResponse(c.Context(), s.licenseAppService, s.moduleAppService, licenses)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(apiLicenses)
}

// activateLicense activates provided license if it is valid
// @Summary Activate license
// @Description Activate a new license
// @Tags Admin - License Management
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param request body ActivateLicenseRequest true "License to issue params, signature not needed here"
// @Success 200 {object} License "License uploaded and processed successfully"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Router /api/v1/admin/license/activate [post]
func (s *licenseHandler) activateLicense(c fiber.Ctx) error {
	var req ActivateLicenseRequest
	if err := c.Bind().JSON(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	if err := s.licenseAppService.ActivateLicense(c.Context(), req.LicenseId); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	activeLicense, err := s.licenseAppService.ActiveLicense(c.Context())
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	activeLicenseApi, err := sharedRest.NewLicense(c.Context(), s.moduleAppService, activeLicense)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(activeLicenseApi)
}
