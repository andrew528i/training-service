package rest

import (
	"github.com/google/uuid"

	"aft/shared/pkg/domain"
)

// SmtpSettings represents SMTP server configuration
// @Description SMTP settings for email delivery
type SmtpSettings struct {
	// SMTP server hostname
	// @Description SMTP server hostname or IP address
	// @Example smtp.example.com
	Hostname string `json:"hostname" validate:"required" example:"smtp.example.com"`

	// SMTP server port
	// @Description SMTP server port number
	// @Example 587
	Port int `json:"port" validate:"required" example:"587"`

	// SSL/TLS enabled
	// @Description Whether to use SSL/TLS encryption
	// @Example true
	Ssl bool `json:"ssl" example:"true"`

	// SMTP username
	// @Description Username for SMTP authentication
	// @Example user@example.com
	Username string `json:"username" validate:"required" example:"user@example.com"`

	// SMTP password
	// @Description Password for SMTP authentication
	// @Example password123
	Password string `json:"password" validate:"required" example:"password123"`

	// From email address
	// @Description Default sender email address
	// @Example noreply@example.com
	From string `json:"from" validate:"required" example:"noreply@example.com"`
} // @name SmtpSettings

func NewSmtpSettings(domainSettings *domain.SmtpSettings) *SmtpSettings {
	return &SmtpSettings{
		Hostname: domainSettings.Hostname,
		Port:     domainSettings.Port,
		Ssl:      domainSettings.Ssl,
		Username: domainSettings.Username,
		Password: domainSettings.Password,
		From:     domainSettings.From,
	}
}

func (s *SmtpSettings) ToDomain() *domain.SmtpSettings {
	return &domain.SmtpSettings{
		Hostname: s.Hostname,
		Port:     s.Port,
		Ssl:      s.Ssl,
		Username: s.Username,
		Password: s.Password,
		From:     s.From,
	}
}

// LdapSettings represents LDAP server configuration
// @Description LDAP settings for user authentication
type LdapSettings struct {
	// LDAP server hostname
	// @Description LDAP server hostname or IP address
	// @Example ldap.example.com
	Hostname string `json:"hostname" validate:"required" example:"ldap.example.com"`

	// LDAP server port
	// @Description LDAP server port number
	// @Example 389
	Port int `json:"port" validate:"required" example:"389"`

	// SSL configuration
	// @Description SSL/TLS configuration (none, ssl, tls)
	// @Example tls
	Ssl string `json:"ssl" validate:"required" example:"tls"`

	// LDAP domain
	// @Description LDAP domain for authentication
	// @Example example.com
	Domain string `json:"domain" validate:"required" example:"example.com"`

	// LDAP username
	// @Description Username for LDAP binding
	// @Example admin@example.com
	Username string `json:"username" validate:"required" example:"admin@example.com"`

	// LDAP password
	// @Description Password for LDAP binding
	// @Example qwerty123
	Password string `json:"password" validate:"required" example:"qwerty123"`
} // @name LdapSettings

func NewLdapSettings(domainSettings *domain.LdapSettings) *LdapSettings {
	return &LdapSettings{
		Hostname: domainSettings.Hostname,
		Port:     domainSettings.Port,
		Ssl:      domainSettings.Ssl,
		Domain:   domainSettings.Domain,
		Username: domainSettings.Username,
		Password: domainSettings.Password,
	}
}

func (s *LdapSettings) ToDomain() *domain.LdapSettings {
	return &domain.LdapSettings{
		Hostname: s.Hostname,
		Port:     s.Port,
		Ssl:      s.Ssl,
		Domain:   s.Domain,
		Username: s.Username,
		Password: s.Password,
	}
}

// SystemSettings represents general system configuration
// @Description System-wide configuration settings
type SystemSettings struct {
	// LDAP enabled
	// @Description Whether LDAP authentication is enabled
	// @Example true
	Ldap bool `json:"ldap" example:"true"`

	// Static base URL
	// @Description Base URL for static content delivery
	// @Example https://static.example.com
	StaticBaseUrl string `json:"static_base_url" validate:"required" example:"https://static.example.com"`

	// Static volume path
	// @Description File system path for static content storage
	// @Example /var/www/static
	StaticVolumePath string `json:"static_volume_path" validate:"required" example:"/var/www/static"`
} // @name SystemSettings

func NewSystemSettings(domainSettings *domain.SystemSettings) *SystemSettings {
	return &SystemSettings{
		Ldap:             domainSettings.Ldap,
		StaticBaseUrl:    domainSettings.StaticBaseUrl,
		StaticVolumePath: domainSettings.StaticVolumePath,
	}
}

func (s *SystemSettings) ToDomain() *domain.SystemSettings {
	return &domain.SystemSettings{
		Ldap:             s.Ldap,
		StaticBaseUrl:    s.StaticBaseUrl,
		StaticVolumePath: s.StaticVolumePath,
	}
}

// LicenseSettings represents general system configuration
// @Description License configuration settings
type LicenseSettings struct {
	// Active license id
	// @Description Active license id
	// @Example 123e4567-e89b-12d3-a456-426614174000
	LicenseId string `json:"license_id" example:"123e4567-e89b-12d3-a456-426614174000"`
} // @name LicenseSettings

func NewLicenseSettings(licenseSettings *domain.LicenseSettings) *LicenseSettings {
	return &LicenseSettings{
		LicenseId: licenseSettings.LicenseId.String(),
	}
}

func (s *LicenseSettings) ToDomain() *domain.LicenseSettings {
	return &domain.LicenseSettings{
		LicenseId: uuid.MustParse(s.LicenseId),
	}
}
