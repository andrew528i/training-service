package rest

// ErrorResponse represents an error response from the API
// @description Standard error response format
type ErrorResponse struct {
	Error string `json:"error" example:"Invalid input data" description:"Error message describing what went wrong"`
} // @name ErrorResponse
