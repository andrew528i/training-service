package rest

import (
	"github.com/google/uuid"

	"aft/backend/internal/domain"
)

// ClientSignInRequest represents the request body for client authentication
type ClientSignInRequest struct {
	ExternalId string `json:"external_id" example:"client-123" validate:"required" description:"Client external identifier"`
} // @name ClientSignInRequest

// Client represents client information
type Client struct {
	Id         uuid.UUID `json:"id" example:"123e4567-e89b-12d3-a456-426614174000" description:"Client identifier (user ID)" swaggertype:"string"`
	ExternalId string    `json:"external_id" example:"client-123" description:"Client external identifier"`
} // @name Client

// ClientSession represents the complete client session with tokens
type ClientSession struct {
	Client       *Client `json:"client" description:"Client information"`
	Token        string  `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." description:"JWT access token"`
	RefreshToken string  `json:"refresh_token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." description:"JWT refresh token"`
} // @name ClientSession

func (req *ClientSignInRequest) ToDomain() *domain.ClientSignInRequest {
	return &domain.ClientSignInRequest{
		ExternalId: req.ExternalId,
	}
}

func NewClient(credentials *domain.ClientCredentials) *Client {
	return &Client{
		Id:         credentials.UserId,
		ExternalId: credentials.ExternalId,
	}
}

func NewClientSession(clientSession *domain.ClientSession) *ClientSession {
	return &ClientSession{
		Client:       NewClient(clientSession.ClientCredentials),
		Token:        clientSession.Token,
		RefreshToken: clientSession.RefreshToken,
	}
}
