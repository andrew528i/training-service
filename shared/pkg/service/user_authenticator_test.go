package service

import (
	"fmt"
	"strings"
	"testing"

	"github.com/brianvoe/gofakeit"
	"github.com/stretchr/testify/suite"

	"aft/shared"
	"aft/shared/pkg/domain"
	"aft/shared/pkg/repository/adapter"
	"aft/shared/pkg/repository/storage"
)

type UserAuthenticatorSuite struct {
	shared.Suite[any]
	userCredentialsStorage domain.UserCredentialsStorage
	settingsStorage        domain.SettingsStorage
	userStorage            domain.UserStorage
	ldapAdapterFactory     domain.LdapAdapterFactory
	factory                func(username string, password string) domain.UserAuthenticatorService

	testUser *domain.User
}

func (s *UserAuthenticatorSuite) SetupSuite() {
	s.PostgresEnabled = true
	s.LdapEnabled = true
	s.Suite.SetupSuite()

	s.userCredentialsStorage = storage.NewUserCredentialsStorage(s.PostgresConn)
	s.settingsStorage = storage.NewSettingsStorage(s.PostgresConn, "http://test.example.com/static", "/tmp/test-static")
	s.userStorage = storage.NewUserStorage(s.PostgresConn)

	s.ldapAdapterFactory = adapter.NewLdapAdapterFactory(s.settingsStorage)

	s.factory = NewUserAuthenticatorServiceFactory(
		s.userCredentialsStorage,
		s.settingsStorage,
		s.ldapAdapterFactory,
	)

	// Create test user
	s.testUser = new(domain.Factory).User()
	s.testUser.Active = true
	err := s.userStorage.CreateUser(s.Ctx, s.testUser)
	s.Require().NoError(err)

	// Set LDAP settings in storage
	containerPort, err := s.LdapContainer.MappedPort(s.Ctx, "389")
	s.Require().NoError(err)

	ldapSettings := &domain.LdapSettings{
		Hostname: "localhost",
		Port:     containerPort.Int(),
		Ssl:      "none",
		Domain:   s.LdapDomain,
		Username: s.LdapUsername,
		Password: s.LdapPassword,
	}
	err = s.settingsStorage.SetLdapSettings(s.Ctx, ldapSettings)
	s.Require().NoError(err)

	systemSettings := &domain.SystemSettings{Ldap: true}
	err = s.settingsStorage.SetSystemSettings(s.Ctx, systemSettings)
	s.Require().NoError(err)
}

func (s *UserAuthenticatorSuite) TestPasswordAuthentication() {
	username := "passworduser"
	password := "testpass"

	credentials, err := domain.NewUserCredentials(s.Ctx, s.testUser.Id, username, password)
	s.Require().NoError(err)

	credentials.LdapDn = ""

	err = s.userCredentialsStorage.CreateUserCredentials(s.Ctx, credentials)
	s.Require().NoError(err)

	savedCredentials, err := s.userCredentialsStorage.UserCredentials(s.Ctx, &domain.GetUserCredentialsRequest{Username: username})
	s.Require().NoError(err)
	s.Require().Len(savedCredentials, 1)
	s.Empty(savedCredentials[0].LdapDn)

	authenticator := s.factory(username, password)
	err = authenticator.VerifyCredentials(s.Ctx)
	s.NoError(err, "Password authentication should work when LDAP DN is empty")
}

func (s *UserAuthenticatorSuite) TestLdapAuthentication() {
	username := gofakeit.Username()
	password := gofakeit.Password(true, true, true, true, true, 16)

	userDn := s.CreateLdapUser(username, password, "")

	credentials, err := domain.NewUserCredentials(s.Ctx, s.testUser.Id, username, password)
	s.Require().NoError(err)
	credentials.LdapDn = userDn

	err = s.userCredentialsStorage.CreateUserCredentials(s.Ctx, credentials)
	s.Require().NoError(err)

	authenticator := s.factory(username, password)
	err = authenticator.VerifyCredentials(s.Ctx)
	s.NoError(err)
}

func (s *UserAuthenticatorSuite) TestLdapDisabled() {
	systemSettings := &domain.SystemSettings{Ldap: false}
	err := s.settingsStorage.SetSystemSettings(s.Ctx, systemSettings)
	s.Require().NoError(err)

	username := gofakeit.Username()
	password := gofakeit.Password(true, true, true, true, true, 16)

	credentials, err := domain.NewUserCredentials(s.Ctx, s.testUser.Id, username, password)
	s.Require().NoError(err)
	credentials.LdapDn = fmt.Sprintf("uid=%s,dc=%s", username, strings.ReplaceAll(s.LdapDomain, ".", ",dc="))

	err = s.userCredentialsStorage.CreateUserCredentials(s.Ctx, credentials)
	s.Require().NoError(err)

	authenticator := s.factory(username, password)
	err = authenticator.VerifyCredentials(s.Ctx)
	s.Error(err)
	s.ErrorIs(err, domain.ErrLdapAuthentication)
}

func (s *UserAuthenticatorSuite) TestServiceFactory() {
	authenticator := s.factory("username", "password")
	s.NotNil(authenticator)
	s.Equal(domain.AuthenticatorUser, authenticator.Authenticator())
}

func TestUserAuthenticatorSuite(t *testing.T) {
	suite.Run(t, new(UserAuthenticatorSuite))
}
