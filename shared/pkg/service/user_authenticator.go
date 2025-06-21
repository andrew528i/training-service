package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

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
	credentials, err := s.userCredentialsStorage.GetUserCredentials(ctx, credentialsReq)
	if err != nil {
		return fmt.Errorf("%w: %w", domain.ErrUserCredentialsVerify, err)
	}

	if err = credentials.VerifyPassword(ctx, s.password); err != nil {
		return fmt.Errorf("%w: %w", domain.ErrUserCredentialsVerify, err)
	}

	return nil
}

func (s *userAuthenticatorService) UserId(ctx context.Context) (uuid.UUID, error) {
	credentialsReq := &domain.GetUserCredentialsRequest{Username: s.username}
	credentials, err := s.userCredentialsStorage.GetUserCredentials(ctx, credentialsReq)
	if err != nil {
		return uuid.Nil, err
	}

	return credentials.UserId, nil
}
