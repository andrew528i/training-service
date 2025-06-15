package rest

import (
	sharedrest "aft/shared/pkg/transport/rest"
)

type License = sharedrest.License // @name License

// LicensesResponse represents the response containing a list of licenses
type LicensesResponse struct {
	Active   *License  `json:"active" description:"Active license"`
	Licenses []License `json:"licenses" description:"List of licenses in the system"`
} // @name LicensesResponse
