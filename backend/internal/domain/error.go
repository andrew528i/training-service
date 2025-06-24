package domain

import "errors"

var (
	ErrTemplateArchiveMetaNotFound = errors.New("template archive meta not found")
	ErrNoTemplateArchiveFiles      = errors.New("no template archive files")
	ErrTemplateNotFound            = errors.New("template not found")

	ErrTrainingValidate = errors.New("training validate")

	ErrClientUnauthorized = errors.New("client unauthorized")

	ErrAnalyticsMissingUser = errors.New("analytics missing user")
)
