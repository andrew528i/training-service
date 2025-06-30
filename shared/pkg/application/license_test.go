package application

import (
	"crypto/ed25519"
	"encoding/json"
	"testing"

	"github.com/brianvoe/gofakeit"
	"github.com/stretchr/testify/suite"

	"aft/shared"
	"aft/shared/pkg/domain"
	"aft/shared/pkg/domain/module"
	"aft/shared/pkg/repository/storage"
)

type LicenseAppServiceSuite struct {
	shared.Suite[any]

	licenseStorage  domain.LicenseStorage
	settingsStorage domain.SettingsStorage
	moduleStorage   domain.ModuleStorage
	userStorage     domain.UserStorage
	journalStorage  domain.JournalStorage

	licenseAppService domain.LicenseAppService
}

func (s *LicenseAppServiceSuite) SetupSuite() {
	s.PostgresEnabled = true
	s.ClickhouseEnabled = true
	s.Suite.SetupSuite()
}

func (s *LicenseAppServiceSuite) SetupTest() {
	s.licenseStorage = storage.NewLicenseStorage(s.PostgresConn)
	s.settingsStorage = storage.NewSettingsStorage(s.PostgresConn)
	s.moduleStorage = storage.NewModuleStorage()
	s.userStorage = storage.NewUserStorage(s.PostgresConn)
	s.journalStorage = storage.NewJournalStorage(s.ClickhouseConn)
	publicKey, privateKey, err := ed25519.GenerateKey(nil)
	s.Require().NoError(err)
	s.licenseAppService = NewLicenseAppService(
		publicKey,
		privateKey,
		s.licenseStorage,
		s.settingsStorage,
		s.moduleStorage,
		s.userStorage,
		s.journalStorage,
	)
}

func (s *LicenseAppServiceSuite) TestDownloadLicense() {
	license := new(domain.Factory).License()
	licenseIssued, err := s.licenseAppService.IssueLicense(s.Ctx, license)
	s.Require().NoError(err)
	s.NotEmpty(licenseIssued.Id)

	licenseJson, err := s.licenseAppService.DownloadLicense(s.Ctx, licenseIssued.Id)
	s.Require().NoError(err)

	var result domain.License
	s.Require().NoError(json.Unmarshal(licenseJson, &result))
	s.Equal(licenseIssued.Id, result.Id)
}

func (s *LicenseAppServiceSuite) TestLicenseContainer() {
	license := new(domain.Factory).License()
	modules, err := s.moduleStorage.Modules(s.Ctx, &domain.GetModulesRequest{Codes: []domain.ModuleCode{
		domain.ModuleCodeAnonymousUsers,
	}})
	s.Require().NoError(err)
	s.Require().Len(modules, 1)

	anonymousUsersParams := &module.AnonymousUserParams{
		UsernamePrefix: gofakeit.Word(),
	}
	anonymousUsersParamsJson, err := json.Marshal(anonymousUsersParams)
	s.Require().NoError(err)

	license.Modules = append(license.Modules, &domain.ModuleInstance{
		ModuleId: modules[0].Id(),
		Params:   anonymousUsersParamsJson,
	})

	s.Require().NoError(s.licenseAppService.SignLicense(s.Ctx, license))

	container, err := s.licenseAppService.LicenseContainer(s.Ctx, license)
	s.Require().NoError(err)
	s.Require().NotNil(container)

	anonymousUsersParamsFound := false

	err = container.Invoke(func(params *module.AnonymousUserParams) {
		s.Require().Equal(anonymousUsersParams.UsernamePrefix, params.UsernamePrefix)
		anonymousUsersParamsFound = true
	})
	s.Require().NoError(err)
	s.Require().True(anonymousUsersParamsFound)
}

func TestLicenseAppServiceSuite(t *testing.T) {
	suite.Run(t, new(LicenseAppServiceSuite))
}
