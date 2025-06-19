package domain

import "errors"

var (
	ErrTemplateArchiveMetaNotFound = errors.New("template archive meta not found")

	ErrTrainingValidate = errors.New("training validate")
)
