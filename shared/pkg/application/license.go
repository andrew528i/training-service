package application

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	"mime/multipart"

	"github.com/google/uuid"
	"go.uber.org/dig"

	"aft/shared"
	"aft/shared/pkg/domain"
)

func NewLicenseAppService(
	publicKey ed25519.PublicKey,
	privateKey ed25519.PrivateKey,
	licenseStorage domain.LicenseStorage,
	settingsStorage domain.SettingsStorage,
	moduleStorage domain.ModuleStorage,
	userStorage domain.UserStorage,
	journalStorage domain.JournalStorage,
) domain.LicenseAppService {
	return &licenseAppService{
		publicKey:       publicKey,
		privateKey:      privateKey,
		licenseStorage:  licenseStorage,
		settingsStorage: settingsStorage,
		moduleStorage:   moduleStorage,
		userStorage:     userStorage,
		journalStorage:  journalStorage,
	}
}

type licenseAppService struct {
	publicKey       ed25519.PublicKey
	privateKey      ed25519.PrivateKey
	licenseStorage  domain.LicenseStorage
	settingsStorage domain.SettingsStorage
	moduleStorage   domain.ModuleStorage
	userStorage     domain.UserStorage
	journalStorage  domain.JournalStorage
}

func (s *licenseAppService) SignLicense(ctx context.Context, license *domain.License) error {
	return license.Sign(ctx, s.privateKey)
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

	userSession, err := domain.GetUserSession(ctx)
	if err == nil {
		_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewLicenseDownloadJournalEntry(userSession, licenses[0]))
	}

	return json.Marshal(license)
}

func (s *licenseAppService) UploadLicense(ctx context.Context, file multipart.File) (*domain.License, error) {
	var license domain.License
	if err := json.NewDecoder(file).Decode(&license); err != nil {
		return nil, err
	}

	if err := license.Verify(ctx, s.publicKey); err != nil {
		return nil, err
	}

	if err := s.licenseStorage.CreateLicense(ctx, &license); err != nil {
		return nil, err
	}

	userSession, err := domain.GetUserSession(ctx)
	if err == nil {
		_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewLicenseUploadJournalEntry(userSession, &license))
	}

	//if err = s.ActivateLicense(ctx, license.Id); err != nil {
	//	return nil, err
	//}

	return &license, nil
}

func (s *licenseAppService) ActivateLicense(ctx context.Context, licenseId uuid.UUID) error {
	licensesReq := &domain.GetLicensesRequest{Ids: []uuid.UUID{licenseId}}
	licenses, err := s.licenseStorage.Licenses(ctx, licensesReq)
	if err != nil {
		return err
	}

	if len(licenses) != 1 {
		return fmt.Errorf("%w: expected one license: %v", domain.ErrLicenseActivation, licenses)
	}

	licenseSettings := &domain.LicenseSettings{LicenseId: licenseId}
	if err = s.settingsStorage.SetSettings(ctx, domain.SettingsCategoryLicense, licenseSettings); err != nil {
		return err
	}

	userSession, err := domain.GetUserSession(ctx)
	if err == nil {
		_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewLicenseActivateJournalEntry(userSession, licenses[0]))
	}

	return nil
}

func (s *licenseAppService) ActiveLicense(ctx context.Context) (*domain.License, error) {
	var licenseSettings domain.LicenseSettings
	if err := s.settingsStorage.Settings(ctx, domain.SettingsCategoryLicense, &licenseSettings); err != nil {
		return nil, err
	}

	if licenseSettings.LicenseId == uuid.Nil {
		return nil, fmt.Errorf("%w: no active license", domain.ErrLicenseActivation)
	}

	licensesReq := &domain.GetLicensesRequest{
		Ids: []uuid.UUID{licenseSettings.LicenseId},
	}

	licenses, err := s.licenseStorage.Licenses(ctx, licensesReq)
	if err != nil {
		return nil, err
	}

	if len(licenses) != 1 {
		return nil, fmt.Errorf("%w: expected one license: %v", domain.ErrLicenseNotFound, licenses)
	}

	return licenses[0], nil
}

func (s *licenseAppService) Licenses(ctx context.Context, req *domain.GetLicensesRequest) ([]*domain.License, error) {
	licenses, err := s.licenseStorage.Licenses(ctx, req)
	if err != nil {
		return nil, err
	}

	userSession, err := domain.GetUserSession(ctx)
	if err == nil {
		_ = s.journalStorage.CreateJournalEntry(ctx, domain.NewLicenseListJournalEntry(userSession))
	}

	return licenses, nil
}

func (s *licenseAppService) LicenseContainer(ctx context.Context, license *domain.License) (*dig.Container, error) {
	container := dig.New()

	for _, moduleInstance := range license.Modules {
		modulesReq := &domain.GetModulesRequest{Ids: []uuid.UUID{moduleInstance.ModuleId}}
		modules, err := s.moduleStorage.Modules(ctx, modulesReq)
		if err != nil {
			return nil, err
		}

		if len(modules) != 1 {
			return nil, fmt.Errorf("%w: expected one module: %v", domain.ErrLicenseContainer, modules)
		}

		err = domain.UnmarshalModuleParams(modules[0].Code, moduleInstance.Params, container)
		if err != nil {
			return nil, err
		}
	}

	return container, nil
}

func (s *licenseAppService) IsValidLicense(ctx context.Context, license *domain.License) error {
	if license == nil {
		return fmt.Errorf("%w: license is nil", shared.ErrLicenseValidation)
	}

	if err := license.Validate(true); err != nil {
		return err
	}

	if !license.Active(ctx) {
		return domain.ErrLicenseExpired
	}

	clientReq := &domain.GetUsersRequest{Authenticator: domain.AuthenticatorClient}
	clientCount, err := s.userStorage.CountUsers(ctx, clientReq)
	if err != nil {
		return err
	}

	if clientCount > license.Capacity {
		return fmt.Errorf("%w: %d", domain.ErrLicenseCapacityOverflow, license.Capacity)
	}

	return nil
}
