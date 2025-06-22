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
	ldapTestEmail       = "testuser@example.com"
	ldapTestUserDn      = "uid=testuser,dc=example,dc=com"
	ldapInvalidPassword = "invalidpass"
)

type LdapSuite struct {
	shared.Suite[any]
	adapter domain.LdapAdapter
}

func (s *LdapSuite) SetupSuite() {
	s.Suite.SetupSuite()
	s.Suite.LdapEnabled = true
}

func (s *LdapSuite) SetupTest() {
	containerPort, err := s.Suite.LdapContainer.MappedPort(s.Ctx, "389")
	s.Require().NoError(err)

	ldapSettings := &domain.LdapSettings{
		Hostname: "localhost",
		Port:     containerPort.Int(),
		Ssl:      "none",
		Domain:   s.Suite.LdapDomain,
		Username: s.Suite.LdapUsername,
		Password: s.Suite.LdapPassword,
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
	req := &domain.LdapSearchRequest{Login: ldapTestEmail}

	users, err := s.adapter.SearchUsers(ctx, req)

	s.Require().NoError(err)
	s.Require().Len(users, 1)
	s.Equal(ldapTestEmail, users[0].Email)
}

func (s *LdapSuite) TestAuthenticateUser() {
	ctx := context.Background()
	req := &domain.LdapAuthenticateRequest{
		LdapDn:   ldapTestUserDn,
		Password: ldapTestPassword,
	}

	err := s.adapter.AuthenticateUser(ctx, req)

	s.NoError(err)
}

func (s *LdapSuite) TestAuthenticateUserInvalidPassword() {
	ctx := context.Background()
	req := &domain.LdapAuthenticateRequest{
		LdapDn:   ldapTestUserDn,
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
