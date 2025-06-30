package domain

import "errors"

var (
	ErrUserVerifyToken   = errors.New("user verify token")
	ErrUserAuthenticate  = errors.New("user authenticate")
	ErrUserValidation    = errors.New("user validation")
	ErrUserUnauthorized  = errors.New("user unauthorized")
	ErrUserNotFound      = errors.New("user not found")
	ErrUserInactive      = errors.New("user is inactive")
	ErrUserNoEmail       = errors.New("user has no email")
	ErrUserResetPassword = errors.New("user reset password")

	ErrUserCredentialsValidation  = errors.New("user credentials validation")
	ErrUserCredentialsSetPassword = errors.New("user credentials ldap is already active")
	ErrUserCredentialsVerify      = errors.New("user credentials verify")

	ErrSettingsValidation = errors.New("settings validation")

	ErrLdapValidation     = errors.New("ldap validation")
	ErrLdapConnection     = errors.New("ldap connection")
	ErrLdapAuthentication = errors.New("ldap authentication")
	ErrLdapSearch         = errors.New("ldap search")

	ErrJournalEntryValidation = errors.New("journal entry validation")

	ErrSmtpSendMessage = errors.New("smtp send message")

	ErrLicenseDownload         = errors.New("license download")
	ErrLicenseNotFound         = errors.New("license not found")
	ErrLicenseContainer        = errors.New("license container")
	ErrLicenseActivation       = errors.New("license active")
	ErrLicenseExpired          = errors.New("license expired")
	ErrLicenseCapacityOverflow = errors.New("license capacity overflow")

	ErrModuleParamsUnmarshal = errors.New("module params unmarshal")
)
