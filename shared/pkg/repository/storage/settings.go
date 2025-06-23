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

func NewSettingsStorage(pool *pgxpool.Pool, staticBaseUrl, staticVolumePath string) domain.SettingsStorage {
	return &settingsStorage{
		pool:             pool,
		psql:             sq.StatementBuilder.PlaceholderFormat(sq.Dollar),
		cache:            ttlcache.New[string, any](ttlcache.WithTTL[string, any](time.Hour)),
		staticBaseUrl:    staticBaseUrl,
		staticVolumePath: staticVolumePath,
	}
}

type settingsStorage struct {
	pool             *pgxpool.Pool
	psql             sq.StatementBuilderType
	cache            *ttlcache.Cache[string, any]
	staticBaseUrl    string
	staticVolumePath string
}

func (s *settingsStorage) SmtpSettings(ctx context.Context) (*domain.SmtpSettings, error) {
	s.cache.DeleteExpired()

	cacheKey := "smtp"
	if cacheSettings := s.cache.Get(cacheKey); cacheSettings != nil {
		if smtpSettings, ok := cacheSettings.Value().(*domain.SmtpSettings); ok {
			return smtpSettings, nil
		}
	}

	query := s.psql.Select("id", "category", "settings_data", "created_at", "updated_at").
		From("settings").
		Where(sq.Eq{"category": "smtp"}).
		Limit(1)

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	row := s.pool.QueryRow(ctx, sql, args...)

	var dto settingsDto
	var settingsDataJson []byte

	err = row.Scan(&dto.Id, &dto.Category, &settingsDataJson, &dto.CreatedAt, &dto.UpdatedAt)
	if err != nil {
		return &domain.SmtpSettings{}, nil // Return empty settings if not found
	}

	dto.SettingsData = settingsDataJson

	smtpSettings, err := dto.toSmtpDomain()
	if err != nil {
		return nil, err
	}

	s.cache.Set(cacheKey, smtpSettings, ttlcache.DefaultTTL)

	return smtpSettings, nil
}

func (s *settingsStorage) SetSmtpSettings(ctx context.Context, smtpSettings *domain.SmtpSettings) error {
	s.cache.Delete("smtp")

	dto, err := toSmtpDto(smtpSettings)
	if err != nil {
		return err
	}

	settingsJson, err := json.Marshal(smtpSettings)
	if err != nil {
		return err
	}

	query := s.psql.Insert("settings").
		Columns("category", "settings_data", "created_at", "updated_at").
		Values(dto.Category, settingsJson, time.Now(), time.Now()).
		Suffix("ON CONFLICT (category) DO UPDATE SET settings_data = EXCLUDED.settings_data, updated_at = EXCLUDED.updated_at")

	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}

	_, err = s.pool.Exec(ctx, sql, args...)
	return err
}

func (s *settingsStorage) LdapSettings(ctx context.Context) (*domain.LdapSettings, error) {
	s.cache.DeleteExpired()

	cacheKey := "ldap"
	if cacheSettings := s.cache.Get(cacheKey); cacheSettings != nil {
		if ldapSettings, ok := cacheSettings.Value().(*domain.LdapSettings); ok {
			return ldapSettings, nil
		}
	}

	query := s.psql.Select("id", "category", "settings_data", "created_at", "updated_at").
		From("settings").
		Where(sq.Eq{"category": "ldap"}).
		Limit(1)

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	row := s.pool.QueryRow(ctx, sql, args...)

	var dto settingsDto
	var settingsDataJson []byte

	err = row.Scan(&dto.Id, &dto.Category, &settingsDataJson, &dto.CreatedAt, &dto.UpdatedAt)
	if err != nil {
		return &domain.LdapSettings{}, nil // Return empty settings if not found
	}

	dto.SettingsData = settingsDataJson

	ldapSettings, err := dto.toLdapDomain()
	if err != nil {
		return nil, err
	}

	s.cache.Set(cacheKey, ldapSettings, ttlcache.DefaultTTL)

	return ldapSettings, nil
}

func (s *settingsStorage) SetLdapSettings(ctx context.Context, ldapSettings *domain.LdapSettings) error {
	s.cache.Delete("ldap")

	dto, err := toLdapDto(ldapSettings)
	if err != nil {
		return err
	}

	settingsJson, err := json.Marshal(ldapSettings)
	if err != nil {
		return err
	}

	query := s.psql.Insert("settings").
		Columns("category", "settings_data", "created_at", "updated_at").
		Values(dto.Category, settingsJson, time.Now(), time.Now()).
		Suffix("ON CONFLICT (category) DO UPDATE SET settings_data = EXCLUDED.settings_data, updated_at = EXCLUDED.updated_at")

	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}

	_, err = s.pool.Exec(ctx, sql, args...)
	return err
}

func (s *settingsStorage) SystemSettings(ctx context.Context) (*domain.SystemSettings, error) {
	s.cache.DeleteExpired()

	cacheKey := "system"
	if cacheSettings := s.cache.Get(cacheKey); cacheSettings != nil {
		if systemSettings, ok := cacheSettings.Value().(*domain.SystemSettings); ok {
			return systemSettings, nil
		}
	}

	query := s.psql.Select("id", "category", "settings_data", "created_at", "updated_at").
		From("settings").
		Where(sq.Eq{"category": "system"}).
		Limit(1)

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	row := s.pool.QueryRow(ctx, sql, args...)

	var dto settingsDto
	var settingsDataJson []byte

	err = row.Scan(&dto.Id, &dto.Category, &settingsDataJson, &dto.CreatedAt, &dto.UpdatedAt)
	if err != nil {
		// Return default settings from config if not found in database
		defaultSettings := &domain.SystemSettings{
			Ldap:             false,
			StaticBaseUrl:    s.staticBaseUrl,
			StaticVolumePath: s.staticVolumePath,
		}
		s.cache.Set(cacheKey, defaultSettings, ttlcache.DefaultTTL)
		return defaultSettings, nil
	}

	dto.SettingsData = settingsDataJson

	systemSettings, err := dto.toSystemDomain()
	if err != nil {
		return nil, err
	}

	s.cache.Set(cacheKey, systemSettings, ttlcache.DefaultTTL)

	return systemSettings, nil
}

func (s *settingsStorage) SetSystemSettings(ctx context.Context, systemSettings *domain.SystemSettings) error {
	s.cache.Delete("system")

	dto, err := toSystemDto(systemSettings)
	if err != nil {
		return err
	}

	settingsJson, err := json.Marshal(systemSettings)
	if err != nil {
		return err
	}

	query := s.psql.Insert("settings").
		Columns("category", "settings_data", "created_at", "updated_at").
		Values(dto.Category, settingsJson, time.Now(), time.Now()).
		Suffix("ON CONFLICT (category) DO UPDATE SET settings_data = EXCLUDED.settings_data, updated_at = EXCLUDED.updated_at")

	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}

	_, err = s.pool.Exec(ctx, sql, args...)
	return err
}
