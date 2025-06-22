package service

import (
	"context"

	"aft/backend/internal/domain"
	sharedDomain "aft/shared/pkg/domain"
)

func NewClientAuthenticatorServiceFactory(
	clientCredentialsStorage domain.ClientCredentialsStorage,
	userStorage sharedDomain.UserStorage,
) domain.ClientAuthenticatorServiceFactory {
	return func(externalId string) domain.ClientAuthenticatorService {
		return &clientAuthenticatorService{
			externalId:               externalId,
			clientCredentialsStorage: clientCredentialsStorage,
			userStorage:              userStorage,
		}
	}
}

type clientAuthenticatorService struct {
	externalId               string
	clientCredentialsStorage domain.ClientCredentialsStorage
	userStorage              sharedDomain.UserStorage
}

func (s *clientAuthenticatorService) VerifyCredentials(ctx context.Context) error {
	// For clients, any external ID is always valid - no verification needed
	return nil
}

func (s *clientAuthenticatorService) ClientCredentials(ctx context.Context) (*domain.ClientCredentials, error) {
	req := &domain.GetClientCredentialsRequest{
		ExternalIds: []string{s.externalId},
	}

	credentials, err := s.clientCredentialsStorage.ClientCredentials(ctx, req)
	if err != nil {
		return nil, err
	}

	if len(credentials) == 0 {
		// Create new user for client if it doesn't exist
		user := &sharedDomain.User{
			Authenticator: sharedDomain.AuthenticatorClient,
			Active:        true,
		}

		if err := s.userStorage.CreateUser(ctx, user); err != nil {
			return nil, err
		}

		// Create new credentials linked to the user
		newCredentials := &domain.ClientCredentials{
			UserId:     user.Id,
			ExternalId: s.externalId,
		}

		err = s.clientCredentialsStorage.CreateClientCredentials(ctx, newCredentials)
		if err != nil {
			return nil, err
		}

		return newCredentials, nil
	}

	return credentials[0], nil
}
