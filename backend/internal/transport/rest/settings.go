package rest

import (
	"github.com/gofiber/fiber/v3"

	"aft/shared/pkg/domain"
	"aft/shared/pkg/transport/rest"
)

func newSettingsHandler(settingsAppService domain.SettingsAppService) *settingsHandler {
	return &settingsHandler{
		settingsAppService: settingsAppService,
	}
}

type settingsHandler struct {
	settingsAppService domain.SettingsAppService
}

// getSmtpSettings retrieves SMTP configuration
// @Summary Get SMTP settings
// @Description Retrieves the current SMTP server configuration
// @Tags Admin - Settings Management
// @Security BearerAuth
// @Produce json
// @Success 200 {object} SmtpSettings "SMTP settings retrieved successfully"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Router /api/v1/admin/settings/smtp [get]
func (s *settingsHandler) getSmtpSettings(c fiber.Ctx) error {
	smtpSettings, err := s.settingsAppService.SmtpSettings(c.Context())
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(rest.NewSmtpSettings(smtpSettings))
}

// updateSmtpSettings updates SMTP configuration
// @Summary Update SMTP settings
// @Description Updates the SMTP server configuration
// @Tags Admin - Settings Management
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body SmtpSettings true "SMTP settings to update"
// @Success 200 {object} SmtpSettings "SMTP settings updated successfully"
// @Failure 400 {object} ErrorResponse "Bad request or validation error"
// @Router /api/v1/admin/settings/smtp [put]
func (s *settingsHandler) updateSmtpSettings(c fiber.Ctx) error {
	var req rest.SmtpSettings
	if err := c.Bind().JSON(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	domainSettings := req.ToDomain()
	err := s.settingsAppService.SetSmtpSettings(c.Context(), domainSettings)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(rest.NewSmtpSettings(domainSettings))
}

// getLdapSettings retrieves LDAP configuration
// @Summary Get LDAP settings
// @Description Retrieves the current LDAP server configuration
// @Tags Admin - Settings Management
// @Security BearerAuth
// @Produce json
// @Success 200 {object} LdapSettings "LDAP settings retrieved successfully"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Router /api/v1/admin/settings/ldap [get]
func (s *settingsHandler) getLdapSettings(c fiber.Ctx) error {
	ldapSettings, err := s.settingsAppService.LdapSettings(c.Context())
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(rest.NewLdapSettings(ldapSettings))
}

// updateLdapSettings updates LDAP configuration
// @Summary Update LDAP settings
// @Description Updates the LDAP server configuration
// @Tags Admin - Settings Management
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body LdapSettings true "LDAP settings to update"
// @Success 200 {object} LdapSettings "LDAP settings updated successfully"
// @Failure 400 {object} ErrorResponse "Bad request or validation error"
// @Router /api/v1/admin/settings/ldap [put]
func (s *settingsHandler) updateLdapSettings(c fiber.Ctx) error {
	var req rest.LdapSettings
	if err := c.Bind().JSON(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	domainSettings := req.ToDomain()
	err := s.settingsAppService.SetLdapSettings(c.Context(), domainSettings)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(rest.NewLdapSettings(domainSettings))
}

// getSystemSettings retrieves system configuration
// @Summary Get system settings
// @Description Retrieves the current system-wide configuration
// @Tags Admin - Settings Management
// @Security BearerAuth
// @Produce json
// @Success 200 {object} SystemSettings "System settings retrieved successfully"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Router /api/v1/admin/settings/system [get]
func (s *settingsHandler) getSystemSettings(c fiber.Ctx) error {
	systemSettings, err := s.settingsAppService.SystemSettings(c.Context())
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(rest.NewSystemSettings(systemSettings))
}

// updateSystemSettings updates system configuration
// @Summary Update system settings
// @Description Updates the system-wide configuration
// @Tags Admin - Settings Management
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body SystemSettings true "System settings to update"
// @Success 200 {object} SystemSettings "System settings updated successfully"
// @Failure 400 {object} ErrorResponse "Bad request or validation error"
// @Router /api/v1/admin/settings/system [put]
func (s *settingsHandler) updateSystemSettings(c fiber.Ctx) error {
	var req rest.SystemSettings
	if err := c.Bind().JSON(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	domainSettings := req.ToDomain()
	err := s.settingsAppService.SetSystemSettings(c.Context(), domainSettings)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(rest.NewSystemSettings(domainSettings))
}

// getLicenseSettings retrieves license configuration
// @Summary Get license settings
// @Description Retrieves the current license configuration
// @Tags Admin - Settings Management
// @Security BearerAuth
// @Produce json
// @Success 200 {object} LicenseSettings "License settings retrieved successfully"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Router /api/v1/admin/settings/license [get]
func (s *settingsHandler) getLicenseSettings(c fiber.Ctx) error {
	licenseSettings, err := s.settingsAppService.LicenseSettings(c.Context())
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(rest.NewLicenseSettings(licenseSettings))
}

// updateLicenseSettings updates license configuration
// @Summary Update license settings
// @Description Updates the license configuration
// @Tags Admin - Settings Management
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body LicenseSettings true "License settings to update"
// @Success 200 {object} LicenseSettings "License settings updated successfully"
// @Failure 400 {object} ErrorResponse "Bad request or validation error"
// @Router /api/v1/admin/settings/license [put]
func (s *settingsHandler) updateLicenseSettings(c fiber.Ctx) error {
	var req rest.LicenseSettings
	if err := c.Bind().JSON(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	domainSettings := req.ToDomain()
	err := s.settingsAppService.SetLicenseSettings(c.Context(), domainSettings)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(rest.NewLicenseSettings(domainSettings))
}
