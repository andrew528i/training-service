package storage

import (
	"context"
	"encoding/json"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jellydator/ttlcache/v3"

	"aft/shared/pkg/domain"
)

func NewSettingsStorage(pool *pgxpool.Pool) domain.SettingsStorage {
	return &settingsStorage{
		pool:  pool,
		psql:  sq.StatementBuilder.PlaceholderFormat(sq.Dollar),
		cache: ttlcache.New[string, []byte](ttlcache.WithTTL[string, []byte](time.Hour)),
	}
}

type settingsStorage struct {
	pool  *pgxpool.Pool
	psql  sq.StatementBuilderType
	cache *ttlcache.Cache[string, []byte]
}

func (s *settingsStorage) SetSettings(ctx context.Context, category domain.SettingsCategory, settings any) error {
	s.cache.Delete(category)

	settingsJson, err := json.Marshal(settings)
	if err != nil {
		return err
	}

	query := s.psql.Insert("settings").
		Columns("category", "settings_data", "created_at", "updated_at").
		Values(category, settingsJson, time.Now(), time.Now()).
		Suffix("ON CONFLICT (category) DO UPDATE SET settings_data = EXCLUDED.settings_data, updated_at = EXCLUDED.updated_at")

	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}

	_, err = s.pool.Exec(ctx, sql, args...)
	return err
}

func (s *settingsStorage) Settings(ctx context.Context, category domain.SettingsCategory, settings any) error {
	s.cache.DeleteExpired()

	if cacheSettings := s.cache.Get(category); cacheSettings != nil {
		if err := json.Unmarshal(cacheSettings.Value(), settings); err != nil {
			return err
		}
	}

	query := s.psql.Select(
		"id",
		"category",
		"settings_data",
		"created_at",
		"updated_at",
	).From("settings").
		Where(sq.Eq{"category": category}).
		Limit(1)

	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}

	row := s.pool.QueryRow(ctx, sql, args...)

	var dto settingsDto
	var settingsDataJson []byte

	err = row.Scan(
		&dto.Id,
		&dto.Category,
		&settingsDataJson,
		&dto.CreatedAt,
		&dto.UpdatedAt,
	)
	if err != nil {
		return nil
	}

	if err = json.Unmarshal(settingsDataJson, settings); err != nil {
		return err
	}

	s.cache.Set(category, settingsDataJson, ttlcache.DefaultTTL)

	return nil

}
