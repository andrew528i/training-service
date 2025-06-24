package storage

import (
	"context"
	"encoding/json"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jellydator/ttlcache/v3"

	"aft/shared/pkg/domain"

	"github.com/google/uuid"
)

func NewLicenseStorage(pool *pgxpool.Pool) domain.LicenseStorage {
	return &licenseStorage{
		pool: pool,
		psql: sq.StatementBuilder.PlaceholderFormat(sq.Dollar),
		cache: ttlcache.New[struct{}, []*domain.License](
			ttlcache.WithTTL[struct{}, []*domain.License](time.Hour),
		),
	}
}

type licenseStorage struct {
	pool  *pgxpool.Pool
	psql  sq.StatementBuilderType
	cache *ttlcache.Cache[struct{}, []*domain.License]
}

func (s *licenseStorage) CreateLicense(ctx context.Context, license *domain.License) error {
	s.cache.DeleteAll()
	if err := license.Validate(false); err != nil {
		return err
	}

	dto, err := toDto(license)
	if err != nil {
		return err
	}

	query := s.psql.Insert("license").
		Columns("id", "capacity", "grace_period", "comment", "type", "contract", "created_at", "starts_at", "expires_at", "modules", "signature").
		Values(dto.Id, dto.Capacity, dto.GracePeriod, dto.Comment, dto.Type, dto.Contract, dto.CreatedAt, dto.StartsAt, dto.ExpiresAt, dto.Modules, dto.Signature)

	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}

	_, err = s.pool.Exec(ctx, sql, args...)
	return err
}

func (s *licenseStorage) Licenses(ctx context.Context, req *domain.GetLicensesRequest) ([]*domain.License, error) {
	s.cache.DeleteExpired()

	if cacheLicenses := s.cache.Get(struct{}{}); cacheLicenses != nil {
		// Apply filtering to cached results if Ids are specified
		if req != nil && len(req.Ids) > 0 {
			filtered := make([]*domain.License, 0)
			idMap := make(map[uuid.UUID]bool)
			for _, id := range req.Ids {
				idMap[id] = true
			}
			for _, license := range cacheLicenses.Value() {
				if idMap[license.Id] {
					filtered = append(filtered, license)
				}
			}
			return filtered, nil
		}
		return cacheLicenses.Value(), nil
	}

	query := s.psql.Select("id", "capacity", "grace_period", "comment", "type", "contract", "created_at", "starts_at", "expires_at", "modules", "signature").
		From("license")

	// Add filtering by Ids if provided
	if req != nil && len(req.Ids) > 0 {
		query = query.Where(sq.Eq{"id": req.Ids})
	}

	query = query.OrderBy("id")

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var licenses []*domain.License
	for rows.Next() {
		var dto licenseDto
		var modulesJson []byte

		err := rows.Scan(&dto.Id, &dto.Capacity, &dto.GracePeriod, &dto.Comment, &dto.Type, &dto.Contract, &dto.CreatedAt, &dto.StartsAt, &dto.ExpiresAt, &modulesJson, &dto.Signature)
		if err != nil {
			return nil, err
		}

		if len(modulesJson) > 0 {
			dto.Modules = json.RawMessage(modulesJson)
		}

		license, err := dto.toDomain()
		if err != nil {
			return nil, err
		}

		licenses = append(licenses, license)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	// Only cache if no filtering was applied
	if req == nil || len(req.Ids) == 0 {
		s.cache.Set(struct{}{}, licenses, ttlcache.DefaultTTL)
	}

	return licenses, nil
}
