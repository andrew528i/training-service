package domain

import "errors"

var (
	ErrUserVerifyToken  = errors.New("user verify token")
	ErrUserAuthenticate = errors.New("user authenticate")
	ErrUserValidation   = errors.New("user validation")
	ErrUserUnauthorized = errors.New("user unauthorized")

	ErrUserCredentialsValidation  = errors.New("user credentials validation")
	ErrUserCredentialsSetPassword = errors.New("user credentials ldap is already active")
	ErrUserCredentialsVerify      = errors.New("user credentials verify")

	ErrSettingsValidation = errors.New("settings validation")
)
