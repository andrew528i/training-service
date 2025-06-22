package storage

import (
	"context"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jellydator/ttlcache/v3"

	"aft/backend/internal/domain"
)

func NewClientCredentialsStorage(pool *pgxpool.Pool) domain.ClientCredentialsStorage {
	cache := ttlcache.New[string, []*domain.ClientCredentials](
		ttlcache.WithTTL[string, []*domain.ClientCredentials](30*time.Minute),
		ttlcache.WithCapacity[string, []*domain.ClientCredentials](1000),
	)

	go cache.Start()

	return &clientCredentialsStorage{
		pool:  pool,
		psql:  squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
		cache: cache,
	}
}

type clientCredentialsStorage struct {
	pool  *pgxpool.Pool
	psql  squirrel.StatementBuilderType
	cache *ttlcache.Cache[string, []*domain.ClientCredentials]
}

func (s *clientCredentialsStorage) ClientCredentials(ctx context.Context, req *domain.GetClientCredentialsRequest) ([]*domain.ClientCredentials, error) {
	if len(req.ExternalIds) == 0 && len(req.Ids) == 0 && len(req.UserIds) == 0 {
		return []*domain.ClientCredentials{}, nil
	}

	// Try cache first for single external ID
	if len(req.ExternalIds) == 1 && len(req.Ids) == 0 && len(req.UserIds) == 0 {
		s.cache.DeleteExpired()
		if cacheCredentials := s.cache.Get(req.ExternalIds[0]); cacheCredentials != nil {
			return cacheCredentials.Value(), nil
		}
	}

	query := s.psql.Select("id", "user_id", "external_id", "created_at").
		From("client_credentials")

	// Add where conditions
	var conditions []squirrel.Sqlizer
	if len(req.Ids) > 0 {
		conditions = append(conditions, squirrel.Eq{"id": req.Ids})
	}
	if len(req.UserIds) > 0 {
		conditions = append(conditions, squirrel.Eq{"user_id": req.UserIds})
	}
	if len(req.ExternalIds) > 0 {
		conditions = append(conditions, squirrel.Eq{"external_id": req.ExternalIds})
	}

	// Use OR if multiple conditions exist, otherwise use the single condition
	if len(conditions) > 1 {
		query = query.Where(squirrel.Or(conditions))
	} else if len(conditions) == 1 {
		query = query.Where(conditions[0])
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

	var credentials []*domain.ClientCredentials
	for rows.Next() {
		var cred domain.ClientCredentials
		err := rows.Scan(&cred.Id, &cred.UserId, &cred.ExternalId, &cred.CreatedAt)
		if err != nil {
			return nil, err
		}
		credentials = append(credentials, &cred)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	// Cache single external ID results
	if len(req.ExternalIds) == 1 && len(req.Ids) == 0 && len(req.UserIds) == 0 && len(credentials) > 0 {
		s.cache.Set(req.ExternalIds[0], credentials, ttlcache.DefaultTTL)
	}

	return credentials, nil
}

func (s *clientCredentialsStorage) CreateClientCredentials(ctx context.Context, credentials *domain.ClientCredentials) error {
	s.cache.DeleteAll()

	if credentials.Id == uuid.Nil {
		credentials.Id = uuid.New()
	}

	if credentials.CreatedAt.IsZero() {
		credentials.CreatedAt = time.Now()
	}

	query := s.psql.Insert("client_credentials").
		Columns("id", "user_id", "external_id", "created_at").
		Values(credentials.Id, credentials.UserId, credentials.ExternalId, credentials.CreatedAt)

	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}

	_, err = s.pool.Exec(ctx, sql, args...)
	return err
}
