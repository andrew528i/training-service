package domain

import (
	"time"

	"github.com/brianvoe/gofakeit"
	"github.com/google/uuid"
)

type Factory struct{}

func (s *Factory) License() *License {
	now := time.Now()
	return &License{
		Id:          uuid.New(),
		Capacity:    1000 * gofakeit.Number(1, 10),
		GracePeriod: time.Hour * 24 * time.Duration(gofakeit.Number(1, 10)),
		Comment:     gofakeit.Sentence(10),
		Type:        gofakeit.Word(),
		Contract:    gofakeit.Word(),
		CreatedAt:   now,
		StartsAt:    now,
		ExpiresAt:   now.Add(time.Hour * 24 * time.Duration(gofakeit.Number(1, 10))),
		Modules:     nil, // TODO: add modules
	}
}

func (s *Factory) User() *User {
	return &User{
		Id:            uuid.New(),
		Authenticator: AuthenticatorUser,
		Active:        gofakeit.Bool(),
		CreatedAt:     time.Now(),
	}
}

func (s *Factory) UserCredentials(userId uuid.UUID) *UserCredentials {
	return &UserCredentials{
		Id:           uuid.New(),
		UserId:       userId,
		OneTimeToken: uuid.New(),
		LdapDn:       "",
		Username:     gofakeit.Username(),
		Email:        gofakeit.Email(),
	}
}

// UserSession returns session without tokens
func (s *Factory) UserSession() *UserSession {
	user := s.User()
	return &UserSession{
		User:            user,
		UserCredentials: s.UserCredentials(user.Id),
		Token:           "",
		RefreshToken:    "",
	}
}

func (s *Factory) SmtpSettings() *SmtpSettings {
	return &SmtpSettings{
		Hostname: gofakeit.DomainName(),
		Port:     gofakeit.Number(1, 65535),
		Ssl:      gofakeit.Bool(),
		Username: gofakeit.Username(),
		Password: gofakeit.Password(true, true, true, true, false, 12),
		From:     gofakeit.Email(),
	}
}

func (s *Factory) LdapSettings() *LdapSettings {
	return &LdapSettings{
		Hostname: gofakeit.DomainName(),
		Port:     gofakeit.Number(1, 65535),
		Ssl:      []string{"none", "tls", "ssl"}[gofakeit.Number(0, 2)],
		Domain:   gofakeit.DomainName(),
		Username: gofakeit.Username(),
		Password: gofakeit.Password(true, true, true, true, false, 12),
	}
}

func (s *Factory) SystemSettings() *SystemSettings {
	return &SystemSettings{
		Ldap:             gofakeit.Bool(),
		StaticBaseUrl:    gofakeit.URL(),
		StaticVolumePath: "/var/lib/" + gofakeit.Word(),
	}
}

func (s *Factory) LdapUser() *LdapUser {
	return &LdapUser{
		Id:       gofakeit.UUID(),
		Username: gofakeit.Username(),
		Email:    gofakeit.Email(),
		LdapDn:   "uid=" + gofakeit.Username() + ",dc=" + gofakeit.DomainName(),
	}
}

func (s *Factory) UserSignInJournalEntry(userSession *UserSession) *JournalEntry {
	return &JournalEntry{
		UserSession: userSession,
		Action:      JournalActionUserSignIn,
		Entity:      JournalEntityUser,
		Metadata: map[string]any{
			"ip":         "192.168.1.100",
			"user_agent": "Mozilla/5.0",
		},
	}
}

func (s *Factory) UserChangePasswordJournalEntry(userSession *UserSession) *JournalEntry {
	return &JournalEntry{
		UserSession: userSession,
		Action:      JournalActionUserChangePassword,
		Entity:      JournalEntityUser,
	}
}

func (s *Factory) UserCreateJournalEntry(userSession *UserSession) *JournalEntry {
	return &JournalEntry{
		UserSession: userSession,
		Action:      JournalActionUserCreate,
		Entity:      JournalEntityUser,
		Metadata: map[string]any{
			"username": gofakeit.Username(),
		},
	}
}

func (s *Factory) LdapSearchRequest() *LdapSearchRequest {
	return &LdapSearchRequest{
		Login: gofakeit.Username(),
	}
}

func (s *Factory) LdapAuthenticateRequest() *LdapAuthenticateRequest {
	return &LdapAuthenticateRequest{
		LdapDn:   "uid=" + gofakeit.Username() + ",dc=" + gofakeit.DomainName(),
		Password: gofakeit.Password(true, true, true, true, false, 12),
	}
}
