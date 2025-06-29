package application

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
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

func (s *licenseAppService) IssueLicense(ctx context.Context, license *domain.License) (*domain.License, error) {
	if err := license.Validate(false); err != nil {
		return nil, err
	}

	if err := license.Sign(ctx, s.privateKey); err != nil {
		return nil, err
	}

	if err := s.licenseStorage.CreateLicense(ctx, license); err != nil {
		return nil, err
	}

	userSession, err := domain.GetUserSession(ctx)
	if err == nil {
		_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewLicenseIssueJournalEntry(userSession, license))
	}

	return license, nil
}

func (s *licenseAppService) DownloadLicense(ctx context.Context, licenseId uuid.UUID) ([]byte, error) {
	licensesReq := &domain.GetLicensesRequest{Ids: []uuid.UUID{licenseId}}
	licenses, err := s.licenseStorage.Licenses(ctx, licensesReq)
	if err != nil {
		return nil, err
	}

	if len(licenses) != 1 {
		return nil, fmt.Errorf("%w: expected one license: %v", domain.ErrLicenseDownload, licenses)
	}

	license := licenses[0]

	return json.Marshal(license)
}

func (s *licenseAppService) UploadLicense(ctx context.Context, license *domain.License) error {
	//TODO implement me
	panic("implement me")
}

func (s *licenseAppService) ActivateLicense(ctx context.Context, licenseId uuid.UUID) error {
	//TODO implement me
	panic("implement me")
}

func (s *licenseAppService) ActiveLicense(ctx context.Context) (*domain.License, error) {
	//TODO implement me
	panic("implement me")
}

func (s *licenseAppService) Licenses(ctx context.Context, req *domain.GetLicensesRequest) ([]*domain.License, error) {
	//TODO implement me
	panic("implement me")
}

//func (s *licenseAppService) SignLicense(ctx context.Context, license *domain.License) error {
//	if err := license.Sign(ctx, s.privateKey); err != nil {
//		return err
//	}
//
//	userSession, err := domain.GetUserSession(ctx)
//	if err == nil {
//		_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewLicenseIssueJournalEntry(userSession, license))
//	}
//
//	return nil
//}
//
//func (s *licenseAppService) CreateLicense(ctx context.Context, license *domain.License) error {
//	if err := license.Verify(ctx, s.publicKey); err != nil {
//		return err
//	}
//	userSession, err := domain.GetUserSession(ctx)
//	if err == nil {
//		_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewLicenseUploadJournalEntry(userSession, license))
//	}
//	return s.licenseStorage.CreateLicense(ctx, license)
//}
//
//func (s *licenseAppService) Licenses(ctx context.Context, req *domain.GetLicensesRequest) ([]*domain.License, error) {
//	userSession, err := domain.GetUserSession(ctx)
//	if err == nil {
//		_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewLicenseListJournalEntry(userSession))
//	}
//	return s.licenseStorage.Licenses(ctx, req)
//}
