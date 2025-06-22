package rest

import (
	"io"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"aft/backend/internal/domain"
)

func newTemplateHandler(templateAppService domain.TemplateAppService) *templateHandler {
	return &templateHandler{templateAppService: templateAppService}
}

type templateHandler struct {
	templateAppService domain.TemplateAppService
}

// uploadTemplates uploads multiple template bundles
// @Summary Upload template bundles
// @Description Upload multiple template bundles as zip files. Each zip file should contain all template assets including images, metadata, and configuration files.
// @Tags Admin - Template Management
// @Accept multipart/form-data
// @Produce json
// @Param files formData []file true "Array of zip files containing template bundles"
// @Success 200 {object} TemplatesResponse "Templates uploaded and created successfully"
// @Failure 400 {object} ErrorResponse "Bad request - invalid file format, missing files, or corrupted zip archives"
// @Security BearerAuth
// @Router /api/v1/admin/template/upload [post]
func (s *templateHandler) uploadTemplates(c fiber.Ctx) error {
	form, err := c.MultipartForm()
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	files := form.File["files"]
	if len(files) == 0 {
		return fiber.NewError(fiber.StatusBadRequest, domain.ErrNoTemplateArchiveFiles.Error())
	}

	var fileData [][]byte
	for _, file := range files {
		src, err := file.Open()
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, err.Error())
		}
		defer src.Close()

		data, err := io.ReadAll(src)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, err.Error())
		}

		fileData = append(fileData, data)
	}

	// Upload templates using service
	templates, err := s.templateAppService.UploadTemplates(c.Context(), fileData)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(NewTemplatesResponse(templates))
}

// getTemplates retrieves a paginated list of templates
// @Summary Get templates list
// @Description Retrieve a paginated list of all templates with their metadata, content information, and usage statistics. Supports filtering and pagination.
// @Tags Admin - Template Management
// @Accept json
// @Produce json
// @Param archived query bool false "Filter by archived status" default(false)
// @Success 200 {object} TemplatesResponse "List of templates with pagination information"
// @Failure 400 {object} ErrorResponse "Bad request - invalid pagination parameters"
// @Security BearerAuth
// @Router /api/v1/admin/template [get]
func (s *templateHandler) getTemplates(c fiber.Ctx) error {
	templates, err := s.templateAppService.Templates(c.Context())
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(NewTemplatesResponse(templates))
}

// updateTemplate handles template update requests
// @Summary Update a template
// @Description Update template metadata, content, or active status by UUID
// @Tags Admin - Template Management
// @Accept json
// @Produce json
// @Param id path string true "Template UUID" format(uuid)
// @Param request body UpdateTemplateRequest true "Template update data"
// @Success 200 {object} Template "Template updated successfully"
// @Failure 400 {object} ErrorResponse "Bad request - invalid UUID or request body"
// @Failure 404 {object} ErrorResponse "Template not found"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Security BearerAuth
// @Router /api/v1/admin/template/{id} [put]
func (s *templateHandler) updateTemplate(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	var req UpdateTemplateRequest
	if err := c.Bind().JSON(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	updatedTemplate, err := s.templateAppService.UpdateTemplate(c.Context(), req.ToDomain(id))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(NewTemplate(updatedTemplate))
}

// archiveTemplate handles template archive requests
// @Summary Archive a template
// @Description Archive a template by setting its archived timestamp
// @Tags Admin - Template Management
// @Produce json
// @Param id path string true "Template UUID" format(uuid)
// @Success 200 {object} Template "Template archived successfully"
// @Failure 400 {object} ErrorResponse "Bad request - invalid UUID"
// @Failure 404 {object} ErrorResponse "Template not found"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Security BearerAuth
// @Router /api/v1/admin/template/{id}/archive [post]
func (s *templateHandler) archiveTemplate(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	archivedTemplate, err := s.templateAppService.ArchiveTemplate(c.Context(), id)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(NewTemplate(archivedTemplate))
}
