package rest

import (
	"encoding/hex"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	sharedDomain "aft/shared/pkg/domain"
	sharedrest "aft/shared/pkg/transport/rest"
)

type License = sharedrest.License // @name License

// LicensesResponse represents the response containing a list of licenses
type LicensesResponse struct {
	Active   *License  `json:"active" description:"Active license"`
	Licenses []License `json:"licenses" description:"List of licenses in the system"`
} // @name LicensesResponse

// NewLicense converts a domain license to REST license
func NewLicense(domainLicense *sharedDomain.License) *License {
	modules := make([]*sharedrest.LicenseModule, 0, len(domainLicense.Modules))
	for _, module := range domainLicense.Modules {
		modules = append(modules, &sharedrest.LicenseModule{
			ModuleId: module.ModuleId,
			Params:   module.Params,
		})
	}

	return &License{
		Id:          domainLicense.Id,
		Capacity:    domainLicense.Capacity,
		GracePeriod: domainLicense.GracePeriod,
		Comment:     domainLicense.Comment,
		Type:        domainLicense.Type,
		Contract:    domainLicense.Contract,
		CreatedAt:   domainLicense.CreatedAt,
		StartsAt:    domainLicense.StartsAt,
		ExpiresAt:   domainLicense.ExpiresAt,
		Modules:     modules,
		Signature:   hex.EncodeToString(domainLicense.Signature),
	}
}

// NewLicensesResponse converts domain licenses to REST response
func NewLicensesResponse(domainLicenses []*sharedDomain.License) *LicensesResponse {
	licenses := make([]License, 0, len(domainLicenses))
	for _, domainLicense := range domainLicenses {
		licenses = append(licenses, *NewLicense(domainLicense))
	}

	// Find active license (latest expiration date that hasn't expired yet)
	var activeLicense *License
	// TODO: Implement active license logic based on business rules

	return &LicensesResponse{
		Active:   activeLicense,
		Licenses: licenses,
	}
}

// NewGetLicensesRequestFromQuery creates a GetLicensesRequest from query parameters
func NewGetLicensesRequestFromQuery(c fiber.Ctx) (*sharedDomain.GetLicensesRequest, error) {
	req := &sharedDomain.GetLicensesRequest{}

	idsParam := c.Query("ids")
	if idsParam != "" {
		idStrings := strings.Split(idsParam, ",")
		ids := make([]uuid.UUID, 0, len(idStrings))
		for _, idStr := range idStrings {
			idStr = strings.TrimSpace(idStr)
			if idStr == "" {
				continue
			}
			id, err := uuid.Parse(idStr)
			if err != nil {
				return nil, err
			}
			ids = append(ids, id)
		}
		req.Ids = ids
	}

	return req, nil
}
