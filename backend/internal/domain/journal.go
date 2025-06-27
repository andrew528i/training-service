package domain

import sharedDomain "aft/shared/pkg/domain"

const (
	JournalActionTemplateUpload     sharedDomain.JournalAction = "template_upload"
	JournalActionTemplateUpdate                                = "template_update"
	JournalActionTemplateArchive                               = "template_archive"
	JournalActionTemplateDeactivate                            = "template_deactivate"
	JournalActionTemplateActivate                              = "template_activate"
	JournalActionTemplateList                                  = "template_list"

	JournalActionTrainingStart  = "training_start"
	JournalActionTrainingUpdate = "training_update"
	JournalActionTrainingList   = "training_list"
)

const (
	JournalEntityTemplate sharedDomain.JournalEntity = "template"
	JournalEntityTraining                            = "training"
)
