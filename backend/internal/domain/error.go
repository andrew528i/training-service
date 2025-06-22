package domain

import "errors"

var (
	ErrTemplateArchiveMetaNotFound = errors.New("template archive meta not found")
	ErrNoTemplateArchiveFiles      = errors.New("no template archive files")

	ErrTrainingValidate = errors.New("training validate")

	ErrClientUnauthorized = errors.New("client unauthorized")
)
