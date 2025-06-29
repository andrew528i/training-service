package domain

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/net/context"
)

type SettingsCategory = string

const (
	SettingCategorySmtp     SettingsCategory = "smtp"
	SettingsCategoryLdap                     = "ldap"
	SettingsCategorySystem                   = "system"
	SettingsCategoryLicense                  = "license"
)

type SmtpSettings struct {
	Hostname string
	Port     int
	Ssl      bool
	Username string
	Password string
	From     string
}

func (s *SmtpSettings) Address() string {
	return fmt.Sprintf("%s:%d", s.Hostname, s.Port)
}

type LdapSettings struct {
	Hostname string
	Port     int
	Ssl      string
	Domain   string
	Username string
	Password string
}

func (s *LdapSettings) Url() string {
	protocol := "ldap"
	if s.Ssl == "ssl" {
		protocol = "ldaps"
	}
	return fmt.Sprintf("%s://%s:%d", protocol, s.Hostname, s.Port)
}

func (s *LdapSettings) BaseDn() string {
	return fmt.Sprintf("dc=%s", strings.ReplaceAll(s.Domain, ".", ",dc="))
}

func (s *LdapSettings) BindDn() string {
	return fmt.Sprintf("cn=%s,dc=%s", s.Username, strings.ReplaceAll(s.Domain, ".", ",dc="))
}

func (s *LdapSettings) Validate() error {
	if strings.TrimSpace(s.Hostname) == "" {
		return fmt.Errorf("%w: hostname is required", ErrLdapValidation)
	}

	if s.Port <= 0 {
		return fmt.Errorf("%w: port must be positive", ErrLdapValidation)
	}

	if strings.TrimSpace(s.Domain) == "" {
		return fmt.Errorf("%w: domain is required", ErrLdapValidation)
	}

	if strings.TrimSpace(s.Username) == "" {
		return fmt.Errorf("%w: username is required", ErrLdapValidation)
	}

	if strings.TrimSpace(s.Password) == "" {
		return fmt.Errorf("%w: password is required", ErrLdapValidation)
	}

	return nil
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

	//if s.StaticVolumePath == "" {
	//	return fmt.Errorf("%w: static volume path is empty", ErrSettingsValidation)
	//}

	return nil
}

type LicenseSettings struct {
	LicenseId uuid.UUID // LicenseId represents active license
}

func (s *LicenseSettings) Validate() error {
	if s.LicenseId == uuid.Nil {
		return fmt.Errorf("%w: license_id is required", ErrSettingsValidation)
	}

	return nil
}

type SettingsStorage interface {
	SetSettings(ctx context.Context, category SettingsCategory, settings any) error
	Settings(ctx context.Context, category SettingsCategory, settings any) error
}

type SettingsAppService interface {
	SmtpSettings(ctx context.Context) (*SmtpSettings, error)
	SetSmtpSettings(ctx context.Context, smtpSettings *SmtpSettings) error

	LdapSettings(ctx context.Context) (*LdapSettings, error)
	SetLdapSettings(ctx context.Context, ldapSettings *LdapSettings) error

	SystemSettings(ctx context.Context) (*SystemSettings, error)
	SetSystemSettings(ctx context.Context, systemSettings *SystemSettings) error

	LicenseSettings(ctx context.Context) (*LicenseSettings, error)
	SetLicenseSettings(ctx context.Context, licenseSettings *LicenseSettings) error
}
