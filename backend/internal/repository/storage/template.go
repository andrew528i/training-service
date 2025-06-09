package storage

import (
	"context"

	"github.com/uptrace/bun"

	"aft/backend/internal/domain"
)

func NewTemplateStorage(db *bun.DB) domain.TemplateStorage {
	return &templateStorage{db: db}
}

type templateStorage struct {
	db *bun.DB
}

func (s *templateStorage) CreateTemplate(ctx context.Context, template *domain.Template) error {
	panic("implement me")
}
