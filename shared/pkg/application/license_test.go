package application

import (
	"crypto/ed25519"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"aft/shared"
	"aft/shared/pkg/domain"
	"aft/shared/pkg/repository/storage"
)

type LicenseAppServiceSuite struct {
	shared.Suite[any]

	licenseStorage  domain.LicenseStorage
	settingsStorage domain.SettingsStorage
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
	s.journalStorage = storage.NewJournalStorage(s.ClickhouseConn)
	publicKey, privateKey, err := ed25519.GenerateKey(nil)
	s.Require().NoError(err)
	s.licenseAppService = NewLicenseAppService(
		publicKey,
		privateKey,
		s.licenseStorage,
		s.settingsStorage,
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

func TestLicenseAppServiceSuite(t *testing.T) {
	suite.Run(t, new(LicenseAppServiceSuite))
}
