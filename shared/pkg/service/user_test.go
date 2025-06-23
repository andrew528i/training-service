package service

import (
	"crypto/rand"
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/suite"

	"aft/shared"
	"aft/shared/pkg/domain"
	"aft/shared/pkg/repository/adapter"
	"aft/shared/pkg/repository/storage"
)

type UserServiceSuite struct {
	shared.Suite[any]

	jwtSecret []byte

	userStorage            domain.UserStorage
	userCredentialsStorage domain.UserCredentialsStorage
	settingsStorage        domain.SettingsStorage
	ldapAdapterFactory     domain.LdapAdapterFactory

	userService                     domain.UserService
	userAuthenticatorServiceFactory domain.UserAuthenticatorServiceFactory
}

func (s *UserServiceSuite) SetupSuite() {
	s.PostgresEnabled = true
	s.Suite.SetupSuite()

	s.jwtSecret = make([]byte, 32)
	_, err := rand.Read(s.jwtSecret)
	s.Require().NoError(err)

	s.userStorage = storage.NewUserStorage(s.PostgresConn)
	s.userCredentialsStorage = storage.NewUserCredentialsStorage(s.PostgresConn)
	s.settingsStorage = storage.NewSettingsStorage(s.PostgresConn, "http://test.example.com/static", "/tmp/test-static")
	s.ldapAdapterFactory = adapter.NewLdapAdapterFactory(s.settingsStorage)

	s.userService = NewUserService(s.jwtSecret, s.userStorage, s.userCredentialsStorage)
	s.userAuthenticatorServiceFactory = NewUserAuthenticatorServiceFactory(
		s.userCredentialsStorage,
		s.settingsStorage,
		s.ldapAdapterFactory,
	)
}

func (s *UserServiceSuite) createUser() (*domain.User, *domain.UserCredentials, string, error) {
	user := new(domain.Factory).User()
	userCredentials := new(domain.Factory).UserCredentials(user.Id)

	passwordBytes := make([]byte, 8)
	_, err := rand.Read(passwordBytes)
	s.Require().NoError(err)
	password := base64.StdEncoding.EncodeToString(passwordBytes)
	s.Require().NoError(userCredentials.SetPassword(s.Ctx, password))

	userStorage := storage.NewUserStorage(s.PostgresConn)
	userCredentialsStorage := storage.NewUserCredentialsStorage(s.PostgresConn)

	// TODO: transaction
	s.Require().NoError(userStorage.CreateUser(s.Ctx, user))
	s.Require().NoError(userCredentialsStorage.CreateUserCredentials(s.Ctx, userCredentials))

	return user, userCredentials, password, nil
}

func (s *UserServiceSuite) TestAuthenticateUser() {
	user, userCredentials, password, err := s.createUser()
	s.Require().NoError(err)

	userAuthenticator := s.userAuthenticatorServiceFactory(userCredentials.Username, password)
	authUser, err := s.userService.AuthenticateUser(s.Ctx, userAuthenticator)
	s.Require().NoError(err)
	s.Require().NotNil(authUser)
	s.Require().NotNil(user)
}

func TestUserServiceSuite(t *testing.T) {
	suite.Run(t, new(UserServiceSuite))
}
