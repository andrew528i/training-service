package application

import (
	"context"
	"crypto/ed25519"

	"aft/shared/pkg/domain"
)

func NewLicenseAppService(
	publicKey ed25519.PublicKey,
	privateKey ed25519.PrivateKey,
	licenseStorage domain.LicenseStorage,
) domain.LicenseAppService {
	return &licenseAppService{
		publicKey:      publicKey,
		privateKey:     privateKey,
		licenseStorage: licenseStorage,
	}
}

type licenseAppService struct {
	publicKey      ed25519.PublicKey
	privateKey     ed25519.PrivateKey
	licenseStorage domain.LicenseStorage
}

func (s *licenseAppService) SignLicense(ctx context.Context, license *domain.License) error {
	return license.Sign(ctx, s.privateKey)
}

func (s *licenseAppService) CreateLicense(ctx context.Context, license *domain.License) error {
	if err := license.Verify(ctx, s.publicKey); err != nil {
		return err
	}
	return s.licenseStorage.CreateLicense(ctx, license)
}

func (s *licenseAppService) Licenses(ctx context.Context, req *domain.GetLicensesRequest) ([]*domain.License, error) {
	return s.licenseStorage.Licenses(ctx, req)
}
