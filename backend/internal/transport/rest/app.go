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
	"aft/shared/pkg/transport/rest"
)

func New(
	userService sharedDomain.UserService,
	userAppService sharedDomain.UserAppService,
	settingsAppService sharedDomain.SettingsAppService,
	templateAppService domain.TemplateAppService,
	clientAppService domain.ClientAppService,
	trainingAppService domain.TrainingAppService,
) *fiber.App {
	app := fiber.New()
	app.Use(rest.LoggerMiddleware(shared.Logger))
	app.Use(rest.ErrorMiddleware)
	app.Get("/docs/*", swagger.HandlerDefault)

	v1 := app.Group("/api/v1")

	// admin routes
	admin := v1.Group("/admin")

	user := newUserHandler(userAppService)
	admin.Group("/user").
		Post("sign-in", user.signInUser).
		Post("refresh", user.refreshUserToken).
		Use(rest.AuthorizeMiddleware(userService)).
		Get("verify", user.verifyUserToken).
		Post("ldap", user.searchLdapUsers).
		Get("", user.getUsers).
		Get(":user_id", user.getUser).
		Put(":user_id", user.updateUser).
		Post("", user.createUser).
		Post("password/reset", user.resetUserPassword).
		Post("password/confirm", user.confirmUserPassword)

	template := newTemplateHandler(templateAppService)
	admin.Group("template").
		Use(rest.AuthorizeMiddleware(userService)).
		Post("upload", template.uploadTemplates).
		Get("", template.getTemplates).
		Put(":template_id", template.updateTemplate)

	settings := newSettingsHandler(settingsAppService)
	admin.Group("settings").
		Use(rest.AuthorizeMiddleware(userService)).
		Get("smtp", settings.getSmtpSettings).
		Put("smtp", settings.updateSmtpSettings).
		Get("ldap", settings.getLdapSettings).
		Put("ldap", settings.updateLdapSettings).
		Get("system", settings.getSystemSettings).
		Put("system", settings.updateSystemSettings)

	clientHandler := NewClientHandler(clientAppService)
	clientMiddleware := NewClientMiddleware(clientAppService)

	license := admin.Group("license")
	license.Post("", uploadLicense)
	license.Get("", getLicenses)

	journal := admin.Group("journal")
	journal.Get("", getJournalEntries)
	journal.Get("download", downloadJournalEntries)

	adminAnalytics := admin.Group("analytics")
	adminAnalytics.Get("metrics", getMetrics)

	// client routes
	client := v1.Group("client")
	client.Post("/sign-in", clientHandler.clientSignIn)

	trainingHandler := newTrainingHandler(trainingAppService, templateAppService)
	training := v1.Group("training")
	training.Use(clientMiddleware) // Protect training routes with client auth
	training.Get("", trainingHandler.getTrainings)
	training.Post("", trainingHandler.startTraining)
	training.Put(":training_id", trainingHandler.updateTraining)

	clientAnalytics := v1.Group("analytics")
	clientAnalytics.Use(clientMiddleware) // Protect analytics routes with client auth
	clientAnalytics.Post("metrics", saveMetrics)

	return app
}
