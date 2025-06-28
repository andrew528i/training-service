package adapter

import (
	"context"
	"crypto/tls"
	"fmt"
	"strings"

	"github.com/go-ldap/ldap/v3"
	"github.com/rs/zerolog"

	"aft/shared/pkg/domain"
)

func NewLdapAdapterFactory(settingsStorage domain.SettingsStorage) func() domain.LdapAdapter {
	return func() domain.LdapAdapter {
		return &ldapAdapterWithSettings{
			settingsStorage: settingsStorage,
		}
	}
}

type ldapAdapterWithSettings struct {
	settingsStorage domain.SettingsStorage
}

func (s *ldapAdapterWithSettings) SearchUsers(ctx context.Context, req *domain.LdapSearchRequest) ([]*domain.LdapUser, error) {
	var ldapSettings domain.LdapSettings
	if err := s.settingsStorage.Settings(ctx, domain.SettingsCategoryLdap, &ldapSettings); err != nil {
		return nil, fmt.Errorf("failed to get ldap settings: %w", err)
	}

	adapter := NewLdapAdapter(&ldapSettings)
	return adapter.SearchUsers(ctx, req)
}

func (s *ldapAdapterWithSettings) AuthenticateUser(ctx context.Context, req *domain.LdapAuthenticateRequest) error {
	var ldapSettings domain.LdapSettings
	if err := s.settingsStorage.Settings(ctx, domain.SettingsCategoryLdap, &ldapSettings); err != nil {
		return fmt.Errorf("failed to get ldap settings: %w", err)
	}

	adapter := NewLdapAdapter(&ldapSettings)
	return adapter.AuthenticateUser(ctx, req)
}

func (s *ldapAdapterWithSettings) TestConnection(ctx context.Context) error {
	var ldapSettings domain.LdapSettings
	if err := s.settingsStorage.Settings(ctx, domain.SettingsCategoryLdap, &ldapSettings); err != nil {
		return fmt.Errorf("failed to get ldap settings: %w", err)
	}

	adapter := NewLdapAdapter(&ldapSettings)
	return adapter.TestConnection(ctx)
}

type ldapAdapter struct {
	settings *domain.LdapSettings
}

func NewLdapAdapter(settings *domain.LdapSettings) domain.LdapAdapter {
	return &ldapAdapter{
		settings: settings,
	}
}

func (s *ldapAdapter) SearchUsers(ctx context.Context, req *domain.LdapSearchRequest) ([]*domain.LdapUser, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrLdapValidation, err)
	}

	if err := s.settings.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrLdapValidation, err)
	}

	client, err := s.getClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrLdapConnection, err)
	}
	defer client.Close()

	filter := s.buildSearchFilter(req.Login)
	searchRequest := ldap.NewSearchRequest(
		s.settings.BaseDn(),
		ldap.ScopeWholeSubtree,
		ldap.NeverDerefAliases,
		1000, // size limit
		0,    // time limit
		false,
		filter,
		[]string{"uid", "cn", "dn", "mail"},
		nil,
	)

	searchResult, err := client.Search(searchRequest)
	if err != nil {
		zerolog.Ctx(ctx).Error().Err(err).Str("filter", filter).Msg("ldap search failed")
		return nil, fmt.Errorf("%w: %w", domain.ErrLdapSearch, err)
	}

	users := make([]*domain.LdapUser, 0, len(searchResult.Entries))
	for _, entry := range searchResult.Entries {
		user := &domain.LdapUser{
			Id:       entry.GetAttributeValue("uid"),
			Username: entry.GetAttributeValue("cn"),
			Email:    entry.GetAttributeValue("mail"),
			LdapDn:   entry.DN,
		}
		users = append(users, user)
	}

	zerolog.Ctx(ctx).Info().
		Int("count", len(users)).
		Str("login", req.Login).
		Msg("ldap search completed")

	return users, nil
}

func (s *ldapAdapter) AuthenticateUser(ctx context.Context, req *domain.LdapAuthenticateRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("%w: %w", domain.ErrLdapValidation, err)
	}

	if err := s.settings.Validate(); err != nil {
		return fmt.Errorf("%w: %w", domain.ErrLdapValidation, err)
	}

	client, err := ldap.DialURL(s.settings.Url())
	if err != nil {
		zerolog.Ctx(ctx).Error().Err(err).Str("url", s.settings.Url()).Msg("ldap dial failed")
		return fmt.Errorf("%w: %w", domain.ErrLdapConnection, err)
	}
	defer client.Close()

	// Apply TLS if configured
	if err := s.applyTLS(ctx, client); err != nil {
		return fmt.Errorf("%w: %w", domain.ErrLdapConnection, err)
	}

	// Attempt to bind with user credentials
	if err := client.Bind(req.LdapDn, req.Password); err != nil {
		zerolog.Ctx(ctx).Error().Err(err).Str("ldap_dn", req.LdapDn).Msg("ldap authentication failed")
		return fmt.Errorf("%w: %w", domain.ErrLdapAuthentication, err)
	}

	zerolog.Ctx(ctx).Info().Str("ldap_dn", req.LdapDn).Msg("ldap authentication successful")
	return nil
}

func (s *ldapAdapter) TestConnection(ctx context.Context) error {
	if err := s.settings.Validate(); err != nil {
		return fmt.Errorf("%w: %w", domain.ErrLdapValidation, err)
	}

	client, err := s.getClient(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", domain.ErrLdapConnection, err)
	}
	defer client.Close()

	zerolog.Ctx(ctx).Info().Str("url", s.settings.Url()).Msg("ldap connection test successful")
	return nil
}

// getClient creates and configures an LDAP client with admin credentials
func (s *ldapAdapter) getClient(ctx context.Context) (*ldap.Conn, error) {
	client, err := ldap.DialURL(s.settings.Url())
	if err != nil {
		zerolog.Ctx(ctx).Error().Err(err).Str("url", s.settings.Url()).Msg("ldap dial failed")
		return nil, err
	}

	// Apply TLS if configured
	if err := s.applyTLS(ctx, client); err != nil {
		client.Close()
		return nil, err
	}

	// Bind with admin credentials
	if err := client.Bind(s.settings.BindDn(), s.settings.Password); err != nil {
		zerolog.Ctx(ctx).Error().Err(err).Str("bind_dn", s.settings.BindDn()).Msg("ldap admin bind failed")
		client.Close()
		return nil, err
	}

	return client, nil
}

// applyTLS applies TLS configuration if enabled
func (s *ldapAdapter) applyTLS(ctx context.Context, client *ldap.Conn) error {
	if s.settings.Ssl == "tls" {
		tlsConfig := &tls.Config{
			ServerName: s.settings.Hostname,
		}
		if err := client.StartTLS(tlsConfig); err != nil {
			zerolog.Ctx(ctx).Error().Err(err).Msg("ldap start tls failed")
			return err
		}
	}
	return nil
}

// buildSearchFilter builds an LDAP search filter based on login pattern
func (s *ldapAdapter) buildSearchFilter(login string) string {
	login = strings.TrimSpace(login)

	// If login contains @ symbol, search by email
	if strings.Contains(login, "@") {
		return fmt.Sprintf("(mail=*%s*)", ldap.EscapeFilter(login))
	}

	// Otherwise search by common name
	return fmt.Sprintf("(cn=*%s*)", ldap.EscapeFilter(login))
}
