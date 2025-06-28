package rest

import (
	"github.com/gofiber/fiber/v3"

	sharedDomain "aft/shared/pkg/domain"
	sharedRest "aft/shared/pkg/transport/rest"
)

func newJournalHandler(journalAppService sharedDomain.JournalAppService) *journalHandler {
	return &journalHandler{journalAppService: journalAppService}
}

type journalHandler struct {
	journalAppService sharedDomain.JournalAppService
}

// getJournalEntries retrieves a paginated list of journal entries with filtering options
// @Summary Get journal entries
// @Description Retrieve a paginated list of audit log entries with optional filtering by action type, entity type, user, and date range. This endpoint provides comprehensive audit trail functionality for system administrators.
// @Tags Admin - Journal Management
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number for pagination" default(1) minimum(1)
// @Param size query int false "Number of entries per page" default(10) minimum(1) maximum(100)
// @Param action query string false "Filter by action type" example("user_sign_in")
// @Param entity query string false "Filter by entity type" example("user")
// @Param user_id query string false "Filter by user ID" format(uuid)
// @Param from_date query string false "Filter entries from this date (ISO 8601)" example("2024-01-01T00:00:00Z")
// @Param to_date query string false "Filter entries to this date (ISO 8601)" example("2024-12-31T23:59:59Z")
// @Success 200 {object} JournalEntriesResponse "Journal entries retrieved successfully with pagination and filtering applied"
// @Failure 400 {object} ErrorResponse "Bad request - invalid pagination parameters, date format, or filter values"
// @Router /api/v1/admin/journal [get]
func (h *journalHandler) getJournalEntries(c fiber.Ctx) error {
	req, err := sharedRest.NewGetJournalEntriesRequestFromQuery(c)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	entries, err := h.journalAppService.JournalEntries(c.Context(), req)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	pagination := sharedRest.NewPaginationFromRequest(c)
	return c.JSON(sharedRest.NewJournalEntriesResponse(entries, *pagination))
}

// downloadJournalEntries exports journal entries as a downloadable file
// @Summary Download journal entries
// @Description Export audit log entries as a CSV or JSON file with optional date range filtering. This endpoint is useful for compliance reporting and external audit requirements.
// @Tags Admin - Journal Management
// @Accept json
// @Produce application/octet-stream
// @Security BearerAuth
// @Param format query string false "Export format (csv or json)" default("csv") enum(csv,json)
// @Param from_date query string false "Export entries from this date (ISO 8601)" example("2024-01-01T00:00:00Z")
// @Param to_date query string false "Export entries to this date (ISO 8601)" example("2024-12-31T23:59:59Z")
// @Param action query string false "Filter by action type" example("user_sign_in")
// @Param entity query string false "Filter by entity type" example("user")
// @Success 200 {file} file "Journal entries file download (CSV format)"
// @Failure 400 {object} ErrorResponse "Bad request - invalid date format, unsupported export format, or filter values"
// @Router /api/v1/admin/journal/download [get]
func (h *journalHandler) downloadJournalEntries(c fiber.Ctx) error {
	// TODO: Implement CSV/JSON export functionality
	return fiber.NewError(fiber.StatusNotImplemented, "Download functionality not implemented yet")
}
