package service

import (
	"context"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"aft/backend/internal/domain"
)

func NewClientService(
	secret []byte,
	clientCredentialsStorage domain.ClientCredentialsStorage,
) domain.ClientService {
	return &clientService{
		secret:                   secret,
		clientCredentialsStorage: clientCredentialsStorage,
	}
}

type clientService struct {
	secret                   []byte
	clientCredentialsStorage domain.ClientCredentialsStorage
}

func (s *clientService) VerifyClientToken(ctx context.Context, token string) (*domain.ClientSession, error) {
	// Verify token signature
	parsedToken, err := jwt.ParseWithClaims(token, &jwt.RegisteredClaims{}, func(token *jwt.Token) (any, error) {
		return s.secret, nil
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrClientUnauthorized, err)
	}

	if !parsedToken.Valid {
		return nil, domain.ErrClientUnauthorized
	}

	claims, ok := parsedToken.Claims.(*jwt.RegisteredClaims)
	if !ok {
		return nil, domain.ErrClientUnauthorized
	}

	// Get client credentials using the user ID from the token
	userId, err := uuid.Parse(claims.Subject)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrClientUnauthorized, err)
	}

	req := &domain.GetClientCredentialsRequest{
		UserIds: []uuid.UUID{userId},
	}

	credentials, err := s.clientCredentialsStorage.ClientCredentials(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrClientUnauthorized, err)
	}

	if len(credentials) != 1 {
		return nil, domain.ErrClientUnauthorized
	}

	return &domain.ClientSession{
		ClientCredentials: credentials[0],
		Token:             token,
	}, nil
}
