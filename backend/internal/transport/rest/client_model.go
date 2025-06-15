package rest

// ClientSignInRequest represents the request body for client application sign-in
type ClientSignInRequest struct {
	ExternalId string `json:"external_id" example:"client_app_12345" description:"External identifier for the client application or device" validate:"required"`
} // @name ClientSignInRequest

// ClientSignInResponse represents the response for successful client sign-in
type ClientSignInResponse struct {
	ExternalId string `json:"external_id" example:"client_app_12345" description:"External identifier that was authenticated"`
	Token      string `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." description:"JWT access token for client authentication"`
} // @name ClientSignInResponse
