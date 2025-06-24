package storage

import (
	"context"
	"encoding/json"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jellydator/ttlcache/v3"

	"aft/backend/internal/domain"
)

func NewTemplateStorage(pool *pgxpool.Pool) domain.TemplateStorage {
	return &templateStorage{
		pool: pool,
		psql: sq.StatementBuilder.PlaceholderFormat(sq.Dollar),
		cache: ttlcache.New[domain.CacheKey, []*domain.Template](
			ttlcache.WithTTL[domain.CacheKey, []*domain.Template](time.Hour),
		),
	}
}

type templateStorage struct {
	pool  *pgxpool.Pool
	psql  sq.StatementBuilderType
	cache *ttlcache.Cache[domain.CacheKey, []*domain.Template]
}

func (s *templateStorage) CreateTemplate(ctx context.Context, template *domain.Template) error {
	s.cache.DeleteAll()
	if err := template.Validate(); err != nil {
		return err
	}

	dto, err := toTemplateDto(template)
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

func (s *templateStorage) Templates(ctx context.Context, req *domain.GetTemplatesRequest) ([]*domain.Template, error) {
	s.cache.DeleteExpired()

	cacheKey := req.CacheKey()
	if cacheTemplates := s.cache.Get(cacheKey); cacheTemplates != nil {
		return cacheTemplates.Value(), nil
	}

	query := s.psql.Select("id", "metadata", "content", "archived_at").
		From("template").
		OrderBy("id")

	// Apply filters
	if len(req.Ids) > 0 {
		query = query.Where(sq.Eq{"id": req.Ids})
	}

	if !req.IncludeArchived {
		query = query.Where(sq.Eq{"archived_at": nil})
	}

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

	s.cache.Set(cacheKey, templates, ttlcache.DefaultTTL)

	return templates, nil
}

func (s *templateStorage) UpdateTemplate(ctx context.Context, req *domain.UpdateTemplateRequest) (*domain.Template, error) {
	s.cache.DeleteAll()

	// First, get the current template
	query := s.psql.Select("id", "metadata", "content", "archived_at").
		From("template").
		Where(sq.Eq{"id": req.Id})

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	row := s.pool.QueryRow(ctx, sql, args...)

	var dto templateDto
	var metadataJson, contentJson []byte

	err = row.Scan(&dto.Id, &metadataJson, &contentJson, &dto.ArchivedAt)
	if err != nil {
		return nil, err
	}

	// Parse existing metadata and content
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

	// Convert to domain object
	template, err := dto.toDomain()
	if err != nil {
		return nil, err
	}

	// Apply updates
	if req.Metadata != nil {
		template.Metadata = req.Metadata
	}

	if req.Content != nil {
		template.Content = req.Content
	}

	if req.ArchivedAt != nil || req.UpdateArchivedAt {
		template.ArchivedAt = req.ArchivedAt
	}

	// Convert back to DTO for storage
	updatedDto, err := toTemplateDto(template)
	if err != nil {
		return nil, err
	}

	// Prepare JSON for storage
	updatedMetadataJson, err := json.Marshal(updatedDto.Metadata)
	if err != nil {
		return nil, err
	}

	updatedContentJson, err := json.Marshal(updatedDto.Content)
	if err != nil {
		return nil, err
	}

	// Update in database
	updateQuery := s.psql.Update("template").
		Set("metadata", updatedMetadataJson).
		Set("content", updatedContentJson).
		Set("archived_at", updatedDto.ArchivedAt).
		Where(sq.Eq{"id": req.Id})

	updateSql, updateArgs, err := updateQuery.ToSql()
	if err != nil {
		return nil, err
	}

	_, err = s.pool.Exec(ctx, updateSql, updateArgs...)
	if err != nil {
		return nil, err
	}

	return template, nil
}
