package rest

import "github.com/gofiber/fiber/v3"

// uploadTemplates uploads multiple template bundles
// @Summary Upload template bundles
// @Description Upload multiple template bundles as zip files. Each zip file should contain all template assets including images, metadata, and configuration files.
// @Tags Admin - Template Management
// @Accept multipart/form-data
// @Produce json
// @Param files formData []file true "Array of zip files containing template bundles"
// @Success 200 {array} Template "Templates uploaded and created successfully"
// @Failure 400 {object} ErrorResponse "Bad request - invalid file format, missing files, or corrupted zip archives"
// @Security BearerAuth
// @Router /api/v1/admin/template/upload [post]
func uploadTemplates(ctx fiber.Ctx) error {
	return nil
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
func getTemplates(ctx fiber.Ctx) error {
	return nil
}

// updateTemplate updates an existing template
// @Summary Update template
// @Description Update template information including metadata, content URLs, and active status. All fields are optional and only provided fields will be updated.
// @Tags Admin - Template Management
// @Accept json
// @Produce json
// @Param id path string true "Template ID" format(uuid)
// @Param request body UpdateTemplateRequest true "Template update information"
// @Success 200 {object} Template "Template updated successfully"
// @Failure 400 {object} ErrorResponse "Bad request - invalid template ID, malformed request body, or validation errors"
// @Security BearerAuth
// @Router /api/v1/admin/template/{id} [put]
func updateTemplate(ctx fiber.Ctx) error {
	return nil
}

// archiveTemplate archives or unarchives a template
// @Summary Archive/unarchive template
// @Description Archive or unarchive a template. Archived templates are hidden from regular listings but can still be accessed by direct ID. This is a soft delete operation.
// @Tags Admin - Template Management
// @Accept json
// @Produce json
// @Param id path string true "Template ID" format(uuid)
// @Param archived query bool true "Archive status - true to archive, false to unarchive"
// @Success 200 {object} Template "Template archive status updated successfully"
// @Failure 400 {object} ErrorResponse "Bad request - invalid template ID or archive status parameter"
// @Security BearerAuth
// @Router /api/v1/admin/template/{id} [delete]
func archiveTemplate(ctx fiber.Ctx) error {
	return nil
}
