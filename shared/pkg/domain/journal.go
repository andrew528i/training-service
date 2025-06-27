package domain

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type JournalAction = string

const (
	JournalActionUserSignIn         JournalAction = "user_sign_in"
	JournalActionUserChangePassword               = "user_change_password"
	JournalActionUserChangeEmail                  = "user_change_email"
	JournalActionUserChangeLdapDn                 = "user_change_ldap_dn"
	JournalActionUserChangeUsername               = "user_change_username"
	JournalActionUserCreate                       = "user_create"
	JournalActionUserDeactivate                   = "user_deactivate"
	JournalActionUserActivate                     = "user_activate"
	JournalActionUserList                         = "user_list"
	JournalActionUserLdapSearch                   = "user_ldap_search"

	JournalActionSettingsUpdate = "settings_update"
	JournalActionSettingsGet    = "settings_get"

	JournalActionLicenseIssue      = "license_issue"
	JournalActionLicenseUpload     = "license_upload"
	JournalActionLicenseList       = "license_list"
	JournalActionLicenseActivate   = "license_activate"
	JournalActionLicenseDeactivate = "license_deactivate"
)

type JournalEntity = string

const (
	JournalEntityUser     JournalEntity = "user"
	JournalEntitySettings               = "settings"
	JournalEntityLicense                = "license"
)

type JournalEntry struct {
	Id          uuid.UUID
	UserSession *UserSession
	Action      string
	Entity      string
	Description string
	Metadata    map[string]any
	CreatedAt   time.Time
}

func (s *JournalEntry) Validate() error {
	if s.Id == uuid.Nil {
		s.Id = uuid.New()
	}

	if s.UserSession == nil {
		return fmt.Errorf("%w: user session missing", ErrJournalEntryValidation)
	}

	if s.Action == "" {
		return fmt.Errorf("%w: action missing", ErrJournalEntryValidation)
	}

	if s.Entity == "" {
		return fmt.Errorf("%w: entity missing", ErrJournalEntryValidation)
	}

	if s.CreatedAt.IsZero() {
		s.CreatedAt = time.Now()
	}

	return nil
}

type GetJournalEntriesRequest struct {
	Limit        int
	Offset       int
	UserId       uuid.UUID
	Action       string
	CreatedAtGte *time.Time
	CreatedAtLte *time.Time
}

type JournalStorage interface {
	CreateJournalEntry(ctx context.Context, entry *JournalEntry) error
	JournalEntries(ctx context.Context, req *GetJournalEntriesRequest) ([]*JournalEntry, error)
}

type JournalService interface {
	CreateJournalEntry(ctx context.Context, entry *JournalEntry) error // enriches entry with description
}

type JournalAppService interface {
	CreateJournalEntry(ctx context.Context, entry *JournalEntry) error
	JournalEntries(ctx context.Context, req *GetJournalEntriesRequest) ([]*JournalEntry, error)
}
