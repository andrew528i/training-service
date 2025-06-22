package domain

import (
	"context"
	"fmt"
	"strings"
)

// LdapAdapterFactory is a factory function that creates LDAP adapters
type LdapAdapterFactory func() LdapAdapter

// LdapUser represents a user from LDAP directory
type LdapUser struct {
	Id       string
	Username string
	Email    string
	LdapDn   string
}

// LdapSearchRequest represents a search request for LDAP users
type LdapSearchRequest struct {
	Login string
}

func (s *LdapSearchRequest) Validate() error {
	if strings.TrimSpace(s.Login) == "" {
		return fmt.Errorf("%w: login is required", ErrLdapValidation)
	}
	return nil
}

// LdapAuthenticateRequest represents an authentication request
type LdapAuthenticateRequest struct {
	LdapDn   string
	Password string
}

func (s *LdapAuthenticateRequest) Validate() error {
	if strings.TrimSpace(s.LdapDn) == "" {
		return fmt.Errorf("%w: ldap dn is required", ErrLdapValidation)
	}
	if strings.TrimSpace(s.Password) == "" {
		return fmt.Errorf("%w: password is required", ErrLdapValidation)
	}
	return nil
}

// LdapAdapter defines the interface for LDAP operations
type LdapAdapter interface {
	// SearchUsers searches for users in LDAP directory by login pattern
	SearchUsers(ctx context.Context, req *LdapSearchRequest) ([]*LdapUser, error)

	// AuthenticateUser authenticates a user against LDAP directory
	AuthenticateUser(ctx context.Context, req *LdapAuthenticateRequest) error

	// TestConnection tests the LDAP connection
	TestConnection(ctx context.Context) error
}
