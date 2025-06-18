package service

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"aft/shared/pkg/domain"
)

func NewUserService(secret []byte, userStorage domain.UserStorage) domain.UserService {
	return &userService{
		secret:      secret,
		userStorage: userStorage,
	}
}

type userService struct {
	secret []byte // secret is used for issuing JWT tokens

	userStorage domain.UserStorage
}

func (s *userService) IssueUserToken(ctx context.Context, user *domain.User, lifetime time.Duration) (string, error) {
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   user.Id.String(),
		ExpiresAt: jwt.NewNumericDate(now.Add(lifetime)),
		IssuedAt:  jwt.NewNumericDate(now),
	})

	return token.SignedString(s.secret)
}

func (s *userService) VerifyUserToken(ctx context.Context, token string) (*domain.User, error) {
	// verify token signature
	parsedToken, err := jwt.ParseWithClaims(token, &jwt.RegisteredClaims{}, func(token *jwt.Token) (any, error) {
		return s.secret, nil
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrUserVerifyToken, err)
	}

	if !parsedToken.Valid {
		return nil, domain.ErrUserVerifyToken
	}

	claims, ok := parsedToken.Claims.(*jwt.RegisteredClaims)
	if !ok {
		return nil, domain.ErrUserVerifyToken
	}

	// get user
	userId, err := uuid.Parse(claims.Subject)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrUserVerifyToken, err)
	}
	usersReq := &domain.GetUsersRequest{Ids: []uuid.UUID{userId}}
	users, err := s.userStorage.GetUsers(ctx, usersReq)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrUserVerifyToken, err)
	}

	if len(users) != 0 {
		return nil, fmt.Errorf("%w: expected one user: %v", domain.ErrUserVerifyToken, users)
	}

	return users[0], nil
}

func (s *userService) AuthenticateUser(ctx context.Context, authenticator domain.UserAuthenticatorService) (*domain.User, error) {
	err := authenticator.VerifyCredentials(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrUserAuthenticate, err)
	}

	userId, err := authenticator.UserId(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrUserAuthenticate, err)
	}

	usersReq := &domain.GetUsersRequest{Ids: []uuid.UUID{userId}}
	users, err := s.userStorage.GetUsers(ctx, usersReq)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrUserAuthenticate, err)
	}

	if len(users) != 1 {
		return nil, fmt.Errorf("%w: expected one user: %v", domain.ErrUserAuthenticate, users)
	}

	return users[0], nil
}
