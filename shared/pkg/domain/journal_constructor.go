package domain

import "fmt"

func NewUserSignInJournalEntry(userSession *UserSession) *JournalEntry {
	username := userSession.UserCredentials.Username

	return &JournalEntry{
		UserSession: userSession,
		Action:      JournalActionUserSignIn,
		Entity:      JournalEntityUser,
		Description: fmt.Sprintf("Пользователь %s вошел в свой аккаунт", username),
	}
}

func NewUserChangePasswordJournalEntry(userSession *UserSession, targetUsername string) *JournalEntry {
	username := userSession.UserCredentials.Username

	return &JournalEntry{
		UserSession: userSession,
		Action:      JournalActionUserChangePassword,
		Entity:      JournalEntityUser,
		Description: fmt.Sprintf("Пользователь %s поменял пароль для пользователя %s", username, targetUsername),
		Metadata: map[string]any{
			"username": targetUsername,
		},
	}
}

func NewUserChangeEmailJournalEntry(userSession *UserSession, targetUsername string) *JournalEntry {
	username := userSession.UserCredentials.Username

	return &JournalEntry{
		UserSession: userSession,
		Action:      JournalActionUserChangeEmail,
		Entity:      JournalEntityUser,
		Description: fmt.Sprintf("Пользователь %s поменял email у пользователья %s", username, targetUsername),
		Metadata: map[string]any{
			"username": targetUsername,
		},
	}
}

func NewUserChangeLdapDnJournalEntry(userSession *UserSession, targetUsername string) *JournalEntry {
	username := userSession.UserCredentials.Username

	return &JournalEntry{
		UserSession: userSession,
		Action:      JournalActionUserChangeLdapDn,
		Entity:      JournalEntityUser,
		Description: fmt.Sprintf("Пользователь %s поменял LDAP dn у пользователя %s", username, targetUsername),
		Metadata: map[string]any{
			"username": targetUsername,
		},
	}
}

func NewUserChangeUsernameJournalEntry(userSession *UserSession, targetUsername string) *JournalEntry {
	username := userSession.UserCredentials.Username

	return &JournalEntry{
		UserSession: userSession,
		Action:      JournalActionUserChangeUsername,
		Entity:      JournalEntityUser,
		Description: fmt.Sprintf("Пользователь %s поменял username у пользователья %s", username, targetUsername),
		Metadata: map[string]any{
			"username": targetUsername,
		},
	}
}

func NewUserCreateJournalEntry(userSession *UserSession, createdUsername string) *JournalEntry {
	username := userSession.UserCredentials.Username

	return &JournalEntry{
		UserSession: userSession,
		Action:      JournalActionUserCreate,
		Entity:      JournalEntityUser,
		Description: fmt.Sprintf("Пользователь %s создал нового пользователя %s", username, createdUsername),
		Metadata: map[string]any{
			"username": createdUsername,
		},
	}
}

func NewUserSearchLdapJournalEntry(userSession *UserSession, query string) *JournalEntry {
	username := userSession.UserCredentials.Username

	return &JournalEntry{
		UserSession: userSession,
		Action:      JournalActionUserCreate,
		Entity:      JournalEntityUser,
		Description: fmt.Sprintf("Пользователь %s осуществил поиск по LDAP пользователям с запросом: %s", username, query),
		Metadata: map[string]any{
			"query": query,
		},
	}
}

func NewUserDeactivateJournalEntry(userSession *UserSession, deactivatedUsername string) *JournalEntry {
	username := userSession.UserCredentials.Username

	return &JournalEntry{
		UserSession: userSession,
		Action:      JournalActionUserDeactivate,
		Entity:      JournalEntityUser,
		Description: fmt.Sprintf("Пользователь %s деактивировал другого пользователя %s", username, deactivatedUsername),
		Metadata: map[string]any{
			"username": deactivatedUsername,
		},
	}
}

func NewUserActivateJournalEntry(userSession *UserSession, activatedUsername string) *JournalEntry {
	username := userSession.UserCredentials.Username

	return &JournalEntry{
		UserSession: userSession,
		Action:      JournalActionUserActivate,
		Entity:      JournalEntityUser,
		Description: fmt.Sprintf("Пользователь %s активировал пользователя %s", username, activatedUsername),
		Metadata: map[string]any{
			"username": activatedUsername,
		},
	}
}

func NewUserListJournalEntry(userSession *UserSession) *JournalEntry {
	username := userSession.UserCredentials.Username

	return &JournalEntry{
		UserSession: userSession,
		Action:      JournalActionUserList,
		Entity:      JournalEntityUser,
		Description: fmt.Sprintf("Пользователь %s просматривал список пользователей", username),
	}
}

func NewSettingsUpdateJournalEntry(userSession *UserSession, category string) *JournalEntry {
	username := userSession.UserCredentials.Username

	return &JournalEntry{
		UserSession: userSession,
		Action:      JournalActionSettingsUpdate,
		Entity:      JournalEntitySettings,
		Description: fmt.Sprintf("Пользователь %s обновил %s настройки", username, category),
	}
}

func NewSettingsGetJournalEntry(userSession *UserSession, category string) *JournalEntry {
	username := userSession.UserCredentials.Username

	return &JournalEntry{
		UserSession: userSession,
		Action:      JournalActionSettingsGet,
		Entity:      JournalEntitySettings,
		Description: fmt.Sprintf("Пользователь %s просматривал %s настройки", username, category),
	}
}

func NewLicenseUploadJournalEntry(userSession *UserSession, license *License) *JournalEntry {
	username := userSession.UserCredentials.Username

	return &JournalEntry{
		UserSession: userSession,
		Action:      JournalActionLicenseUpload,
		Entity:      JournalEntityLicense,
		Description: fmt.Sprintf("Пользователь %s загрузил лицензию #%s", username, license.Id.String()),
	}
}

func NewLicenseListJournalEntry(userSession *UserSession) *JournalEntry {
	username := userSession.UserCredentials.Username

	return &JournalEntry{
		UserSession: userSession,
		Action:      JournalActionLicenseList,
		Entity:      JournalEntityLicense,
		Description: fmt.Sprintf("Пользователь %s просматривал список лицензий", username),
	}
}

func NewLicenseIssueJournalEntry(userSession *UserSession, license *License) *JournalEntry {
	username := userSession.UserCredentials.Username

	return &JournalEntry{
		UserSession: userSession,
		Action:      JournalActionLicenseIssue,
		Entity:      JournalEntityLicense,
		Description: fmt.Sprintf("Пользователь %s выпустил лицензию #%s", username, license.Id.String()),
	}
}

func NewLicenseActivateJournalEntry(userSession *UserSession, license *License) *JournalEntry {
	username := userSession.UserCredentials.Username

	return &JournalEntry{
		UserSession: userSession,
		Action:      JournalActionLicenseActivate,
		Entity:      JournalEntityLicense,
		Description: fmt.Sprintf("Пользователь %s активировал лицензию #%s", username, license.Id.String()),
	}
}

func NewLicenseDeactivateJournalEntry(userSession *UserSession, license *License) *JournalEntry {
	username := userSession.UserCredentials.Username

	return &JournalEntry{
		UserSession: userSession,
		Action:      JournalActionLicenseDeactivate,
		Entity:      JournalEntityLicense,
		Description: fmt.Sprintf("Пользователь %s деактивировал лицензию #%s", username, license.Id.String()),
	}
}
