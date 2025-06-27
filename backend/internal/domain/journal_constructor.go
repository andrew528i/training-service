package domain

import (
	"fmt"

	sharedDomain "aft/shared/pkg/domain"
)

func NewTemplateUploadJournalEntry(userSession *sharedDomain.UserSession, template *Template) *sharedDomain.JournalEntry {
	username := userSession.UserCredentials.Username

	return &sharedDomain.JournalEntry{
		UserSession: userSession,
		Action:      JournalActionTemplateUpload,
		Entity:      JournalEntityTemplate,
		Description: fmt.Sprintf("Пользователь %s загрузил шаблон %s", username, template.Metadata.Title),
		Metadata: map[string]any{
			"template_id": template.Id.String(),
		},
	}
}

func NewTemplateUpdateJournalEntry(userSession *sharedDomain.UserSession, template *Template) *sharedDomain.JournalEntry {
	username := userSession.UserCredentials.Username

	return &sharedDomain.JournalEntry{
		UserSession: userSession,
		Action:      JournalActionTemplateUpdate,
		Entity:      JournalEntityTemplate,
		Description: fmt.Sprintf("Пользователь %s обновил шаблон %s", username, template.Metadata.Title),
		Metadata: map[string]any{
			"template_id": template.Id.String(),
		},
	}
}

//func NewTemplateArchiveJournalEntry(userSession *sharedDomain.UserSession, template *Template) *sharedDomain.JournalEntry {
//	username := userSession.UserCredentials.Username
//
//	return &sharedDomain.JournalEntry{
//		UserSession: userSession,
//		Action:      JournalActionTemplateArchive,
//		Entity:      JournalEntityTemplate,
//		Description: fmt.Sprintf("Пользователь %s заархивировал шаблон %s", username, template.Metadata.Title),
//		Metadata: map[string]any{
//			"template_id": template.Id.String(),
//		},
//	}
//}

func NewTemplateDeactivateJournalEntry(userSession *sharedDomain.UserSession, template *Template) *sharedDomain.JournalEntry {
	username := userSession.UserCredentials.Username

	return &sharedDomain.JournalEntry{
		UserSession: userSession,
		Action:      JournalActionTemplateDeactivate,
		Entity:      JournalEntityTemplate,
		Description: fmt.Sprintf("Пользователь %s деактивировал шаблон %s", username, template.Metadata.Title),
		Metadata: map[string]any{
			"template_id": template.Id.String(),
		},
	}
}

func NewTemplateActivateJournalEntry(userSession *sharedDomain.UserSession, template *Template) *sharedDomain.JournalEntry {
	username := userSession.UserCredentials.Username

	return &sharedDomain.JournalEntry{
		UserSession: userSession,
		Action:      JournalActionTemplateActivate,
		Entity:      JournalEntityTemplate,
		Description: fmt.Sprintf("Пользователь %s активировал шаблон %s", username, template.Metadata.Title),
		Metadata: map[string]any{
			"template_id": template.Id.String(),
		},
	}
}

func NewTemplateListJournalEntry(userSession *sharedDomain.UserSession) *sharedDomain.JournalEntry {
	username := userSession.UserCredentials.Username

	return &sharedDomain.JournalEntry{
		UserSession: userSession,
		Action:      JournalActionTemplateList,
		Entity:      JournalEntityTemplate,
		Description: fmt.Sprintf("Пользователь %s просматривал список шаблонов", username),
	}
}

//func NewTrainingStartJournalEntry(userSession *sharedDomain.UserSession, training *Training) *sharedDomain.JournalEntry {
//	username := userSession.UserCredentials.Username
//
//	return &sharedDomain.JournalEntry{
//		UserSession: userSession,
//		Action:      JournalActionTrainingStart,
//		Entity:      JournalEntityTraining,
//		Description: fmt.Sprintf("Пользователь %s начал обучение #%s", username, training.Id.String()),
//		Metadata: map[string]any{
//			"training_id": training.Id.String(),
//		},
//	}
//}
//
//func NewTrainingUpdateJournalEntry(userSession *sharedDomain.UserSession, training *Training) *sharedDomain.JournalEntry {
//	username := userSession.UserCredentials.Username
//
//	return &sharedDomain.JournalEntry{
//		UserSession: userSession,
//		Action:      JournalActionTrainingUpdate,
//		Entity:      JournalEntityTraining,
//		Description: fmt.Sprintf("Клиент %s обновил статус тренировки #%s", username, training.TemplateId),
//		Metadata: map[string]any{
//			"training_id": training.Id.String(),
//		},
//	}
//}
//
//func NewTrainingListJournalEntry(userSession *sharedDomain.UserSession) *sharedDomain.JournalEntry {
//	username := userSession.UserCredentials.Username
//
//	return &sharedDomain.JournalEntry{
//		UserSession: userSession,
//		Action:      JournalActionTrainingList,
//		Entity:      JournalEntityTraining,
//		Description: fmt.Sprintf("Пользователь %s просматривал список тренировок", username),
//	}
//}
