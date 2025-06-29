package rest

import (
	"github.com/Flussen/swagger-fiber-v3"
	"github.com/gofiber/fiber/v3"

	_ "aft/license/internal/transport/rest/docs"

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
) *fiber.App {
	app := fiber.New()
	app.Use(sharedRest.LoggerMiddleware(shared.Logger))
	app.Use(sharedRest.ErrorMiddleware)
	app.Get("/docs/*", swagger.HandlerDefault)

	v1 := app.Group("/api/v1")

	// admin routes
	admin := v1.Group("/admin")
	userMiddleware := sharedRest.AuthorizeMiddleware(userService)

	user := newUserHandler(userAppService)
	admin.Group("/user").
		Post("sign-in", user.signInUser).
		Post("refresh", user.refreshUserToken).
		Post("password/reset", user.resetUserPassword).
		Get("password/confirm", user.confirmUserPassword).
		Use(userMiddleware).
		Get("verify", user.verifyUserToken).
		Get("", user.getUsers).
		Get(":user_id", user.getUser).
		Put(":user_id", user.updateUser).
		Post("", user.createUser)

	settings := newSettingsHandler(settingsAppService)
	admin.Group("settings").
		Use(userMiddleware).
		Get("smtp", settings.getSmtpSettings).
		Put("smtp", settings.updateSmtpSettings).
		Get("ldap", settings.getLdapSettings).
		Put("ldap", settings.updateLdapSettings).
		Get("system", settings.getSystemSettings).
		Put("system", settings.updateSystemSettings)

	license := newLicenseHandler(licenseAppService, moduleAppService)
	admin.Group("license").
		Use(userMiddleware).
		Post("", license.issueLicense).
		Get("download/:license_id", license.downloadLicense).
		Get("", license.getLicenses).
		Get("module", license.getModules)

	journal := newJournalHandler(journalAppService)
	admin.Group("journal").
		Use(userMiddleware).
		Get("", journal.getJournalEntries)

	return app
}
