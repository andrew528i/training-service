package adapter

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"aft/shared"
	"aft/shared/pkg/domain"
)

const (
	ldapTestUsername    = "testuser"
	ldapTestPassword    = "testpass"
	ldapInvalidPassword = "invalidpass"
)

type LdapSuite struct {
	shared.Suite[any]
	adapter     domain.LdapAdapter
	testUserDn  string
	emailUserDn string
}

func (s *LdapSuite) SetupSuite() {
	s.LdapEnabled = true
	s.Suite.SetupSuite()

	s.testUserDn = s.CreateLdapUser(ldapTestUsername, ldapTestPassword, "")
	s.emailUserDn = s.CreateLdapUser("emailuser", ldapTestPassword, "")
}

func (s *LdapSuite) SetupTest() {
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
	s.adapter = NewLdapAdapter(ldapSettings)
}

func (s *LdapSuite) TestSearchUsers() {
	ctx := context.Background()
	req := &domain.LdapSearchRequest{Login: ldapTestUsername}

	users, err := s.adapter.SearchUsers(ctx, req)

	s.Require().NoError(err)
	s.Require().Len(users, 1)
	s.Equal(ldapTestUsername, users[0].Username)
	s.Contains(users[0].LdapDn, ldapTestUsername)
}

func (s *LdapSuite) TestSearchUsersByEmail() {
	ctx := context.Background()
	// Search by email - the CreateLdapUser method creates email as username@domain
	testEmail := "emailuser@" + s.LdapDomain
	req := &domain.LdapSearchRequest{Login: testEmail}

	users, err := s.adapter.SearchUsers(ctx, req)

	s.Require().NoError(err)
	s.Require().Len(users, 1)
	s.Equal(testEmail, users[0].Email)
}

func (s *LdapSuite) TestAuthenticateUser() {
	ctx := context.Background()
	req := &domain.LdapAuthenticateRequest{
		LdapDn:   s.testUserDn,
		Password: ldapTestPassword,
	}

	err := s.adapter.AuthenticateUser(ctx, req)

	s.NoError(err)
}

func (s *LdapSuite) TestAuthenticateUserInvalidPassword() {
	ctx := context.Background()
	req := &domain.LdapAuthenticateRequest{
		LdapDn:   s.testUserDn,
		Password: ldapInvalidPassword,
	}

	err := s.adapter.AuthenticateUser(ctx, req)

	s.Error(err)
	s.ErrorIs(err, domain.ErrLdapAuthentication)
}

func (s *LdapSuite) TestTestConnection() {
	ctx := context.Background()

	err := s.adapter.TestConnection(ctx)

	s.NoError(err)
}

func TestLdapSuite(t *testing.T) {
	suite.Run(t, new(LdapSuite))
}
