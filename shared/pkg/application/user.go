package application

import (
	"context"
	"time"

	"aft/shared/pkg/domain"
)

func NewUserAppService(
	tokenLifetime time.Duration,
	refreshTokenLifetime time.Duration,
	userService domain.UserService,
	userAuthenticatorServiceFactory domain.UserAuthenticatorServiceFactory,
) domain.UserAppService {
	return &userAppService{
		tokenLifetime:                   tokenLifetime,
		refreshTokenLifetime:            refreshTokenLifetime,
		userService:                     userService,
		userAuthenticatorServiceFactory: userAuthenticatorServiceFactory,
	}
}

type userAppService struct {
	tokenLifetime                   time.Duration
	refreshTokenLifetime            time.Duration
	userService                     domain.UserService
	userAuthenticatorServiceFactory domain.UserAuthenticatorServiceFactory
}

func (s *userAppService) SignInUser(ctx context.Context, login string, password string) (*domain.UserSession, error) {
	userAuthenticator := s.userAuthenticatorServiceFactory(login, password)
	user, err := s.userService.AuthenticateUser(ctx, userAuthenticator)
	if err != nil {
		return nil, err
	}

	userCredentials, err := userAuthenticator.UserCredentials(ctx)
	token, err := s.userService.IssueUserToken(ctx, user, s.tokenLifetime)
	if err != nil {
		return nil, err
	}

	refreshToken, err := s.userService.IssueUserToken(ctx, user, s.refreshTokenLifetime)
	if err != nil {
		return nil, err
	}

	return &domain.UserSession{
		User:            user,
		UserCredentials: userCredentials,
		Token:           token,
		RefreshToken:    refreshToken,
	}, nil
}
