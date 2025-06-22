package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type ClientCredentials struct {
	Id         uuid.UUID
	UserId     uuid.UUID
	ExternalId string
	CreatedAt  time.Time
}

type ClientSession struct {
	ClientCredentials *ClientCredentials
	Token             string
	RefreshToken      string
}

type GetClientCredentialsRequest struct {
	Ids         []uuid.UUID
	UserIds     []uuid.UUID
	ExternalIds []string
}

type ClientCredentialsStorage interface {
	ClientCredentials(ctx context.Context, req *GetClientCredentialsRequest) ([]*ClientCredentials, error)
	CreateClientCredentials(ctx context.Context, credentials *ClientCredentials) error
}

type ClientSignInRequest struct {
	ExternalId string
}

type ClientAuthenticatorService interface {
	VerifyCredentials(ctx context.Context) error
	ClientCredentials(ctx context.Context) (*ClientCredentials, error)
}

type ClientAuthenticatorServiceFactory func(externalId string) ClientAuthenticatorService

type ClientService interface {
	VerifyClientToken(ctx context.Context, token string) (*ClientSession, error)
}

type ClientAppService interface {
	ClientSignIn(ctx context.Context, req *ClientSignInRequest) (*ClientSession, error)
	VerifyClientToken(ctx context.Context, token string) (*ClientSession, error)
}
