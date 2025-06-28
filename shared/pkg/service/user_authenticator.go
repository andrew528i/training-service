package service

import (
	"context"
	"fmt"
	"strings"

	"aft/shared/pkg/domain"
)

func NewUserAuthenticatorServiceFactory(
	userCredentialsStorage domain.UserCredentialsStorage,
	settingsStorage domain.SettingsStorage,
	ldapAdapterFactory domain.LdapAdapterFactory,
) func(username string, password string) domain.UserAuthenticatorService {
	return func(username string, password string) domain.UserAuthenticatorService {
		return &userAuthenticatorService{
			username:               username,
			password:               password,
			userCredentialsStorage: userCredentialsStorage,
			settingsStorage:        settingsStorage,
			ldapAdapterFactory:     ldapAdapterFactory,
		}
	}
}

type userAuthenticatorService struct {
	username               string
	password               string
	userCredentialsStorage domain.UserCredentialsStorage
	settingsStorage        domain.SettingsStorage
	ldapAdapterFactory     domain.LdapAdapterFactory
}

func (s *userAuthenticatorService) Authenticator() string {
	return domain.AuthenticatorUser
}

func (s *userAuthenticatorService) VerifyCredentials(ctx context.Context) error {
	credentialsReq := &domain.GetUserCredentialsRequest{Username: s.username}
	credentialsList, err := s.userCredentialsStorage.UserCredentials(ctx, credentialsReq)
	if err != nil {
		return fmt.Errorf("%w: %w", domain.ErrUserCredentialsVerify, err)
	}

	if len(credentialsList) == 0 {
		return fmt.Errorf("%w: user credentials not found", domain.ErrUserCredentialsVerify)
	}

	credentials := credentialsList[0]

	if strings.TrimSpace(credentials.LdapDn) != "" {
		return s.verifyLdapCredentials(ctx, credentials.LdapDn)
	}

	if err = credentials.VerifyPassword(ctx, s.password); err != nil {
		return fmt.Errorf("%w: %w", domain.ErrUserCredentialsVerify, err)
	}

	return nil
}

func (s *userAuthenticatorService) UserCredentials(ctx context.Context) (*domain.UserCredentials, error) {
	credentialsReq := &domain.GetUserCredentialsRequest{Username: s.username}
	credentialsList, err := s.userCredentialsStorage.UserCredentials(ctx, credentialsReq)
	if err != nil {
		return nil, err
	}

	if len(credentialsList) == 0 {
		return nil, fmt.Errorf("user credentials not found")
	}

	return credentialsList[0], nil
}

func (s *userAuthenticatorService) verifyLdapCredentials(ctx context.Context, ldapDn string) error {
	// Check if LDAP is enabled in system settings
	var systemSettings domain.SystemSettings
	if err := s.settingsStorage.Settings(ctx, domain.SettingsCategorySystem, &systemSettings); err != nil {
		return fmt.Errorf("%w: failed to get system settings: %w", domain.ErrLdapConnection, err)
	}

	if !systemSettings.Ldap {
		return fmt.Errorf("%w: ldap authentication is disabled", domain.ErrLdapAuthentication)
	}

	// Authenticate user via LDAP using factory
	ldapAdapter := s.ldapAdapterFactory()
	authReq := &domain.LdapAuthenticateRequest{
		LdapDn:   ldapDn,
		Password: s.password,
	}

	if err := ldapAdapter.AuthenticateUser(ctx, authReq); err != nil {
		return fmt.Errorf("%w: ldap authentication failed: %w", domain.ErrLdapAuthentication, err)
	}

	return nil
}
