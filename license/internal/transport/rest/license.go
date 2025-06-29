package rest

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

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

// issueLicense uploads a new license file and stores it in the system
// @Summary Upload license file
// @Description Issue a new license.
// @Tags Admin - License Management
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param request body License true "License to issue params, signature not needed here"
// @Success 200 {object} License "License uploaded and processed successfully"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Router /api/v1/admin/license [post]
func (s *licenseHandler) issueLicense(c fiber.Ctx) error {
	var req License
	if err := c.Bind().JSON(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	license, err := req.ToDomain()
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	issuedLicense, err := s.licenseAppService.IssueLicense(c.Context(), license)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	apiLicense, err := sharedRest.NewLicense(c.Context(), s.moduleAppService, issuedLicense)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(apiLicense)
}

// downloadLicense retrieves a list of licenses with optional filtering
// @Summary Get licenses list
// @Description Retrieve a list of all licenses in the system with their details, including status, expiration dates, and available modules. Supports filtering by license IDs.
// @Tags Admin - License Management
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param license_id path string true "License ID (UUID)"
// @Success 200 {file} application/json "License downloaded successfully"
// @Failure 400 {object} ErrorResponse "Bad request - invalid license ID format"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /api/v1/admin/license/download/{license_id} [get]
func (s *licenseHandler) downloadLicense(c fiber.Ctx) error {
	licenseId, err := uuid.Parse(c.Params("license_id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid license id format")
	}

	licenseBytes, err := s.licenseAppService.DownloadLicense(c.Context(), licenseId)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	c.Set("Content-Type", "application/json")
	c.Set("Content-Disposition", `attachment; filename="`+licenseId.String()+`.json"`)
	return c.Send(licenseBytes)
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

	apiLicenses, err := sharedRest.NewLicensesResponse(c.Context(), s.moduleAppService, licenses)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(apiLicenses)
}

// getModules retrieves a list of licenses's available modules
// @Summary Get modules list
// @Description Retrieve a list of all modules
// @Tags Admin - License Management
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} LicenseModulesResponse "List of license modules retrieved successfully"
// @Failure 400 {object} ErrorResponse "Bad request - invalid parameters or UUID format"
// @Router /api/v1/admin/license/module [get]
func (s *licenseHandler) getModules(c fiber.Ctx) error {
	modules, err := s.moduleAppService.Modules(c.Context(), nil)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(sharedRest.NewLicenseModulesResponse(modules))
}

//// uploadLicense uploads a new license file and stores it in the system
//// @Summary Upload license file
//// @Description Upload a new license file as a JSON file containing license data, modules, and signature. The file is validated and stored in the system for license management.
//// @Tags Admin - License Management
//// @Accept multipart/form-data
//// @Produce json
//// @Security BearerAuth
//// @Param file formData file true "JSON file containing license data"
//// @Success 200 {object} License "License uploaded and processed successfully"
//// @Failure 400 {object} ErrorResponse "Bad request - invalid file format, missing file, or invalid license data"
//// @Router /api/v1/admin/license [post]
//func (h *licenseHandler) uploadLicense(c fiber.Ctx) error {
//	file, err := c.FormFile("file")
//	if err != nil {
//		return fiber.NewError(fiber.StatusBadRequest, err.Error())
//	}
//
//	fileContent, err := file.Open()
//	if err != nil {
//		return fiber.NewError(fiber.StatusBadRequest, err.Error())
//	}
//	defer fileContent.Close()
//
//	var license sharedDomain.License
//	if err = json.NewDecoder(fileContent).Decode(&license); err != nil {
//		return fiber.NewError(fiber.StatusBadRequest, err.Error())
//	}
//
//	if err = h.licenseAppService.CreateLicense(c.Context(), &license); err != nil {
//		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
//	}
//
//	return c.JSON(NewLicense(&license))
//}
