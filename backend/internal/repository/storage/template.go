package storage

import (
	"context"
	"encoding/json"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jellydator/ttlcache/v3"

	"aft/backend/internal/domain"
)

func NewTemplateStorage(pool *pgxpool.Pool) domain.TemplateStorage {
	return &templateStorage{
		pool: pool,
		psql: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
		cache: ttlcache.New[struct{}, []*domain.Template](
			ttlcache.WithTTL[struct{}, []*domain.Template](time.Hour),
		),
	}
}

type templateStorage struct {
	pool  *pgxpool.Pool
	psql  squirrel.StatementBuilderType
	cache *ttlcache.Cache[struct{}, []*domain.Template]
}

func (s *templateStorage) CreateTemplate(ctx context.Context, template *domain.Template) error {
	s.cache.DeleteAll()
	if err := template.Validate(); err != nil {
		return err
	}

	dto, err := toDto(template)
	if err != nil {
		return err
	}

	metadataJson, err := json.Marshal(dto.Metadata)
	if err != nil {
		return err
	}

	contentJson, err := json.Marshal(dto.Content)
	if err != nil {
		return err
	}

	query := s.psql.Insert("template").
		Columns("id", "metadata", "content", "archived_at").
		Values(dto.Id, metadataJson, contentJson, dto.ArchivedAt)

	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}

	_, err = s.pool.Exec(ctx, sql, args...)
	return err
}

func (s *templateStorage) QueryTemplates(ctx context.Context) ([]*domain.Template, error) {
	s.cache.DeleteExpired()

	if cacheTemplates := s.cache.Get(struct{}{}); cacheTemplates != nil {
		return cacheTemplates.Value(), nil
	}

	query := s.psql.Select("id", "metadata", "content", "archived_at").
		From("template").
		Where(squirrel.Eq{"archived_at": nil}).
		OrderBy("id")

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var templates []*domain.Template
	for rows.Next() {
		var dto templateDto
		var metadataJson, contentJson []byte

		err := rows.Scan(&dto.Id, &metadataJson, &contentJson, &dto.ArchivedAt)
		if err != nil {
			return nil, err
		}

		if len(metadataJson) > 0 {
			dto.Metadata = &templateMetadataDto{}
			if err := json.Unmarshal(metadataJson, dto.Metadata); err != nil {
				return nil, err
			}
		}

		if len(contentJson) > 0 {
			dto.Content = &templateContentDto{}
			if err := json.Unmarshal(contentJson, dto.Content); err != nil {
				return nil, err
			}
		}

		template, err := dto.toDomain()
		if err != nil {
			return nil, err
		}

		templates = append(templates, template)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	s.cache.Set(struct{}{}, templates, ttlcache.DefaultTTL)

	return templates, nil
}
