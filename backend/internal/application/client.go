package application

import (
	"context"
	"fmt"
	"time"

	"aft/backend/internal/domain"
	sharedDomain "aft/shared/pkg/domain"

	"github.com/google/uuid"
)

func NewClientAppService(
	tokenLifetime time.Duration,
	refreshTokenLifetime time.Duration,
	userService sharedDomain.UserService,
	clientService domain.ClientService,
	userStorage sharedDomain.UserStorage,
	clientCredentialsStorage domain.ClientCredentialsStorage,
	clientAuthenticatorServiceFactory domain.ClientAuthenticatorServiceFactory,
) domain.ClientAppService {
	return &clientAppService{
		tokenLifetime:                     tokenLifetime,
		refreshTokenLifetime:              refreshTokenLifetime,
		userService:                       userService,
		clientService:                     clientService,
		userStorage:                       userStorage,
		clientCredentialsStorage:          clientCredentialsStorage,
		clientAuthenticatorServiceFactory: clientAuthenticatorServiceFactory,
	}
}

type clientAppService struct {
	tokenLifetime                     time.Duration
	refreshTokenLifetime              time.Duration
	userService                       sharedDomain.UserService
	clientService                     domain.ClientService
	userStorage                       sharedDomain.UserStorage
	clientCredentialsStorage          domain.ClientCredentialsStorage
	clientAuthenticatorServiceFactory domain.ClientAuthenticatorServiceFactory
}

func (s *clientAppService) ClientSignIn(ctx context.Context, req *domain.ClientSignInRequest) (*domain.ClientSession, error) {
	clientAuthenticator := s.clientAuthenticatorServiceFactory(req.ExternalId)

	err := clientAuthenticator.VerifyCredentials(ctx)
	if err != nil {
		return nil, err
	}

	credentials, err := clientAuthenticator.ClientCredentials(ctx)
	if err != nil {
		return nil, err
	}

	usersReq := &sharedDomain.GetUsersRequest{Ids: []uuid.UUID{credentials.UserId}}
	users, err := s.userStorage.Users(ctx, usersReq)
	if err != nil {
		return nil, err
	}
	if len(users) != 1 {
		return nil, fmt.Errorf("%w: expected one user for client: %v", domain.ErrClientUnauthorized, users)
	}
	user := users[0]

	// Generate JWT tokens using the real user
	token, err := s.userService.IssueUserToken(ctx, user, s.tokenLifetime)
	if err != nil {
		return nil, err
	}

	refreshToken, err := s.userService.IssueUserToken(ctx, user, s.refreshTokenLifetime)
	if err != nil {
		return nil, err
	}

	return &domain.ClientSession{
		ClientCredentials: credentials,
		Token:             token,
		RefreshToken:      refreshToken,
	}, nil
}

func (s *clientAppService) VerifyClientToken(ctx context.Context, token string) (*domain.ClientSession, error) {
	return s.clientService.VerifyClientToken(ctx, token)
}
