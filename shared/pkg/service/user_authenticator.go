package service

import (
	"context"
	"fmt"

	"aft/shared/pkg/domain"
)

func NewUserAuthenticatorServiceFactory(userCredentialsStorage domain.UserCredentialsStorage) func(username string, password string) domain.UserAuthenticatorService {
	return func(username string, password string) domain.UserAuthenticatorService {
		return &userAuthenticatorService{
			username:               username,
			password:               password,
			userCredentialsStorage: userCredentialsStorage,
		}
	}
}

type userAuthenticatorService struct {
	username               string
	password               string
	userCredentialsStorage domain.UserCredentialsStorage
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
