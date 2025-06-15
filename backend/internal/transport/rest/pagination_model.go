package rest

// Pagination represents pagination information
// @description Pagination details for paginated responses
type Pagination struct {
	Page int `json:"page" example:"1" description:"Current page number"`
	Size int `json:"size" example:"10" description:"Number of items per page"`
} // @name Pagination
