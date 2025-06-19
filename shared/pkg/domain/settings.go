package domain

import (
	"fmt"

	"golang.org/x/net/context"
)

type SmtpSettings struct {
	Hostname string
	Port     int
	Ssl      bool
	Username string
	Password string
	From     string
}

type LdapSettings struct {
	Hostname string
	Port     int
	Ssl      string
	Domain   string
	Username string
	Password string
}

type SystemSettings struct {
	Ldap             bool
	StaticBaseUrl    string
	StaticVolumePath string
}

func (s *SystemSettings) Validate() error {
	if s.StaticBaseUrl == "" {
		return fmt.Errorf("%w: static base url is empty", ErrSettingsValidation)
	}

	if s.StaticVolumePath == "" {
		return fmt.Errorf("%w: static volume path is empty", ErrSettingsValidation)
	}

	return nil
}

type SettingsStorage interface {
	SmtpSettings(ctx context.Context) (*SmtpSettings, error)
	SetSmtpSettings(ctx context.Context, smtpSettings *SmtpSettings) error

	LdapSettings(ctx context.Context) (*LdapSettings, error)
	SetLdapSettings(ctx context.Context, sl *LdapSettings) error

	SystemSettings(ctx context.Context) (*SystemSettings, error)
	SetSystemSettings(ctx context.Context, ss *SystemSettings) error
}
