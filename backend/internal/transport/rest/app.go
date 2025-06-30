// Package rest provides REST API transport layer
// @title Anti-Phishing API
// @version 1.0
// @description This is an API for the Anti-Phishing system.
// @description
// @description ## Authentication
// @description Most endpoints require JWT authentication. Include the JWT token in the Authorization header:
// @description `Authorization: Bearer <your-jwt-token>`
// @contact.name API Support
//
// @host localhost:8888
// @BasePath /
//
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
//
// @tag.name User Authentication
// @tag.description Operations related to user authentication and token management
//
// @tag.name Admin - User Management
// @tag.description Administrative operations for managing users, including CRUD operations and LDAP integration
//
// @tag.name Admin - Template Management
// @tag.description Administrative operations for managing phishing training templates
//
// @tag.name Admin - License Management
// @tag.description Administrative operations for managing system licenses and modules
//
// @tag.name Admin - Journal Management
// @tag.description Administrative operations for viewing and exporting system audit logs
//
// @tag.name Admin - Analytics Management
// @tag.description Administrative operations for retrieving and analyzing user behavior metrics and system usage analytics
//
// @tag.name Client Authentication
// @tag.description Authentication operations for client applications and external systems
package rest

import (
	"github.com/Flussen/swagger-fiber-v3"
	"github.com/gofiber/fiber/v3"

	"aft/backend/internal/domain"
	_ "aft/backend/internal/transport/rest/docs"
	"aft/shared"
	sharedDomain "aft/shared/pkg/domain"
	sharedRest "aft/shared/pkg/transport/rest"
)

func New(
	userService sharedDomain.UserService,
	userAppService sharedDomain.UserAppService,
	settingsAppService sharedDomain.SettingsAppService,
	licenseAppService sharedDomain.LicenseAppService,
	moduleAppService sharedDomain.ModuleAppService,
	journalAppService sharedDomain.JournalAppService,
	templateAppService domain.TemplateAppService,
	clientAppService domain.ClientAppService,
	trainingAppService domain.TrainingAppService,
	analyticsAppService domain.AnalyticsAppService,
) *fiber.App {
	app := fiber.New()
	app.Use(sharedRest.LoggerMiddleware(shared.Logger))
	app.Use(sharedRest.ErrorMiddleware)
	app.Get("/docs/*", swagger.HandlerDefault)

	v1 := app.Group("/api/v1")

	// admin routes
	admin := v1.Group("/admin")
	userMiddleware := sharedRest.AuthorizeMiddleware(userService)
	licenseMiddleware := LicenseMiddleware(licenseAppService)

	user := newUserHandler(userAppService)
	admin.Group("/user").
		Post("sign-in", user.signInUser).
		Post("refresh", user.refreshUserToken).
		Post("password/reset", user.resetUserPassword).
		Get("password/confirm", user.confirmUserPassword).
		Use(userMiddleware).
		Get("verify", user.verifyUserToken).
		Use(licenseMiddleware).
		Post("ldap", user.searchLdapUsers).
		Get("", user.getUsers).
		Get(":user_id", user.getUser).
		Put(":user_id", user.updateUser).
		Post("", user.createUser)

	template := newTemplateHandler(templateAppService)
	admin.Group("template").
		Use(userMiddleware).
		Get("", template.getTemplates).
		Use(licenseMiddleware).
		Post("upload", template.uploadTemplates).
		Put(":template_id", template.updateTemplate)

	settings := newSettingsHandler(settingsAppService)
	admin.Group("settings").
		Use(userMiddleware).
		Get("smtp", settings.getSmtpSettings).
		Get("ldap", settings.getLdapSettings).
		Get("system", settings.getSystemSettings).
		Get("license", settings.getLicenseSettings).
		Use(licenseMiddleware).
		Put("smtp", settings.updateSmtpSettings).
		Put("ldap", settings.updateLdapSettings).
		Put("system", settings.updateSystemSettings).
		Put("license", settings.updateLicenseSettings)

	license := newLicenseHandler(licenseAppService, moduleAppService)
	admin.Group("license").
		Use(userMiddleware).
		Post("", license.uploadLicense).
		Get("", license.getLicenses).
		Post("activate", license.activateLicense)

	journal := newJournalHandler(journalAppService)
	admin.Group("journal").
		Use(userMiddleware).
		Get("", journal.getJournalEntries).
		Use(licenseMiddleware).
		Get("download", journal.downloadJournalEntries)

	analytics := newAnalyticsHandler(analyticsAppService)
	admin.Group("analytics").
		Use(userMiddleware).
		Use(licenseMiddleware).
		Get("metrics", analytics.getMetrics)

	// client routes
	clientMiddleware := NewClientMiddleware(clientAppService)

	client := newClientHandler(clientAppService, licenseAppService)
	v1.Group("client").Post("/sign-in", client.clientSignIn)

	training := newTrainingHandler(trainingAppService, templateAppService)
	v1.Group("training").
		Use(clientMiddleware).
		Get("", training.getTrainings).
		Use(licenseMiddleware).
		Post("", training.startTraining).
		Put(":training_id", training.updateTraining)

	v1.Group("analytics").
		Use(clientMiddleware).
		Post("metrics", analytics.createMetrics)

	return app
}
