package rest

import (
	"context"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"aft/shared/pkg/domain"
	sharedRest "aft/shared/pkg/transport/rest"
)

type License = sharedRest.License // @name License

type LicenseModule = sharedRest.LicenseModule // @name LicenseModule

type ActivateLicenseRequest struct {
	LicenseId uuid.UUID `json:"license_id" swaggertype:"string"`
} // @name ActivateLicenseRequest

func NewLicensesResponse(
	ctx context.Context,
	licenseAppService domain.LicenseAppService,
	moduleAppService domain.ModuleAppService,
	domainLicenses []*domain.License,
) (*LicensesResponse, error) {
	licenses := make([]*License, 0, len(domainLicenses))
	for _, domainLicense := range domainLicenses {
		license, err := sharedRest.NewLicense(ctx, moduleAppService, domainLicense)
		if err != nil {
			return nil, err
		}
		licenses = append(licenses, license)
	}

	var activeLicenseApi *License
	activeLicense, err := licenseAppService.ActiveLicense(ctx)
	if err != nil {
		zerolog.Ctx(ctx).Warn().Err(err).Msg("no active license")
	} else {
		activeLicenseApi, err = sharedRest.NewLicense(ctx, moduleAppService, activeLicense)
		if err != nil {
			zerolog.Ctx(ctx).Warn().Err(err).Msg("no active license")
		}
	}

	return &LicensesResponse{
		Active:   activeLicenseApi,
		Licenses: licenses,
	}, nil
}

// LicensesResponse represents the response containing a list of licenses
type LicensesResponse struct {
	Active   *License   `json:"active" description:"Active license"`
	Licenses []*License `json:"licenses" description:"List of licenses in the system"`
} // @name LicensesResponse
