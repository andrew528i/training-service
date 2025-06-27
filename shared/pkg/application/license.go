package application

import (
	"context"
	"crypto/ed25519"

	"go.uber.org/dig"

	"aft/shared/pkg/domain"
)

func NewLicenseAppService(
	publicKey ed25519.PublicKey,
	privateKey ed25519.PrivateKey,
	licenseStorage domain.LicenseStorage,
	journalStorage domain.JournalStorage,
) domain.LicenseAppService {
	return &licenseAppService{
		publicKey:      publicKey,
		privateKey:     privateKey,
		licenseStorage: licenseStorage,
		journalStorage: journalStorage,
		container:      dig.New(),
	}
}

type licenseAppService struct {
	publicKey      ed25519.PublicKey
	privateKey     ed25519.PrivateKey
	licenseStorage domain.LicenseStorage
	journalStorage domain.JournalStorage
	container      *dig.Container
}

func (s *licenseAppService) SignLicense(ctx context.Context, license *domain.License) error {
	if err := license.Sign(ctx, s.privateKey); err != nil {
		return err
	}

	userSession, err := domain.GetUserSession(ctx)
	if err == nil {
		_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewLicenseIssueJournalEntry(userSession, license))
	}

	return nil
}

func (s *licenseAppService) CreateLicense(ctx context.Context, license *domain.License) error {
	if err := license.Verify(ctx, s.publicKey); err != nil {
		return err
	}
	userSession, err := domain.GetUserSession(ctx)
	if err == nil {
		_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewLicenseUploadJournalEntry(userSession, license))
	}
	return s.licenseStorage.CreateLicense(ctx, license)
}

func (s *licenseAppService) Licenses(ctx context.Context, req *domain.GetLicensesRequest) ([]*domain.License, error) {
	userSession, err := domain.GetUserSession(ctx)
	if err == nil {
		_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewLicenseListJournalEntry(userSession))
	}
	return s.licenseStorage.Licenses(ctx, req)
}
