package storage

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"aft/shared"
	"aft/shared/pkg/domain"
)

type LicenseStorageSuite struct {
	shared.Suite[any]
	storage domain.LicenseStorage
}

func (s *LicenseStorageSuite) SetupSuite() {
	s.PostgresEnabled = true
	s.Suite.SetupSuite()
	s.storage = NewLicenseStorage(s.PostgresConn)
}

func (s *LicenseStorageSuite) TestCreateLicense_QueryLicenses() {
	license := new(domain.Factory).License()

	s.Run("create license", func() {
		err := s.storage.CreateLicense(s.Ctx, license)
		s.Require().NoError(err)
	})

	s.Run("query licenses", func() {
		licenses, err := s.storage.QueryLicenses(s.Ctx)
		s.Require().NoError(err)
		s.Require().Len(licenses, 1)
		s.Equal(license.Id, licenses[0].Id)

		s.Run("query cached licenses", func() {
			licenses, err = s.storage.QueryLicenses(s.Ctx)
			s.Require().NoError(err)
			s.Require().Len(licenses, 1)
			s.Equal(license.Id, licenses[0].Id)
		})
	})
}

func TestLicenseStorageSuite(t *testing.T) {
	suite.Run(t, new(LicenseStorageSuite))
}
