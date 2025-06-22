package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"aft/shared/pkg/domain"
)

const (
	initialUsername = "admin"
)

func NewUserService(
	secret []byte,
	userStorage domain.UserStorage,
	userCredentialsStorage domain.UserCredentialsStorage,
) domain.UserService {
	return &userService{
		secret:                 secret,
		userStorage:            userStorage,
		userCredentialsStorage: userCredentialsStorage,
	}
}

type userService struct {
	secret []byte // secret is used for issuing JWT tokens

	userStorage            domain.UserStorage
	userCredentialsStorage domain.UserCredentialsStorage
}

func (s *userService) CreateInitialUser(ctx context.Context) error {
	usersReq := &domain.GetUsersRequest{
		Authenticator: domain.AuthenticatorUser,
		Limit:         1,
	}
	usersResp, err := s.userStorage.Users(ctx, usersReq)
	if err != nil {
		return err
	}

	// users already exist
	if len(usersResp) != 0 {
		return nil
	}

	user := &domain.User{
		Authenticator: domain.AuthenticatorUser,
		Active:        true,
	}
	if err = user.Validate(); err != nil {
		return err
	}

	// generate initial password
	passwordBytes := make([]byte, 8)
	_, err = rand.Read(passwordBytes)
	if err != nil {
		return err
	}
	password := base64.StdEncoding.EncodeToString(passwordBytes)

	// save user credentials
	userCredentials, err := domain.NewUserCredentials(ctx, user.Id, initialUsername, password)
	if err != nil {
		return err
	}
	if err = userCredentials.Validate(); err != nil {
		return err
	}

	if err = s.userStorage.CreateUser(ctx, user); err != nil {
		return err
	}
	if err = s.userCredentialsStorage.CreateUserCredentials(ctx, userCredentials); err != nil {
		return err
	}

	zerolog.Ctx(ctx).Info().
		Str("username", initialUsername).
		Str("password", password).
		Msg("initial user created")

	return nil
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

func (s *userService) VerifyUserToken(ctx context.Context, token string) (*domain.UserSession, error) {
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
	users, err := s.userStorage.Users(ctx, usersReq)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrUserVerifyToken, err)
	}

	if len(users) != 1 {
		return nil, fmt.Errorf("%w: expected one user: %v", domain.ErrUserVerifyToken, users)
	}

	userCredentialsList, err := s.userCredentialsStorage.UserCredentials(ctx, &domain.GetUserCredentialsRequest{
		UserIds: []uuid.UUID{users[0].Id},
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrUserVerifyToken, err)
	}

	if len(userCredentialsList) == 0 {
		return nil, fmt.Errorf("%w: user credentials not found", domain.ErrUserVerifyToken)
	}

	return &domain.UserSession{
		User:            users[0],
		UserCredentials: userCredentialsList[0],
		Token:           token,
	}, nil
}

func (s *userService) AuthenticateUser(ctx context.Context, authenticator domain.UserAuthenticatorService) (*domain.User, error) {
	err := authenticator.VerifyCredentials(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrUserAuthenticate, err)
	}

	userCredentials, err := authenticator.UserCredentials(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrUserAuthenticate, err)
	}

	usersReq := &domain.GetUsersRequest{Ids: []uuid.UUID{userCredentials.UserId}}
	users, err := s.userStorage.Users(ctx, usersReq)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrUserAuthenticate, err)
	}

	if len(users) != 1 {
		return nil, fmt.Errorf("%w: expected one user: %v", domain.ErrUserAuthenticate, users)
	}

	return users[0], nil
}
