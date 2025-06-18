package storage

import (
	"context"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jellydator/ttlcache/v3"

	"aft/shared/pkg/domain"
)

func NewUserCredentialsStorage(pool *pgxpool.Pool) domain.UserCredentialsStorage {
	return &userCredentialsStorage{
		pool: pool,
		psql: sq.StatementBuilder.PlaceholderFormat(sq.Dollar),
		cache: ttlcache.New[domain.CacheKey, domain.UserCredentials](
			ttlcache.WithTTL[domain.CacheKey, domain.UserCredentials](time.Hour),
		),
	}
}

type userCredentialsStorage struct {
	pool  *pgxpool.Pool
	psql  sq.StatementBuilderType
	cache *ttlcache.Cache[domain.CacheKey, domain.UserCredentials]
}

func (s *userCredentialsStorage) CreateUserCredentials(ctx context.Context, credentials domain.UserCredentials) (uuid.UUID, error) {
	s.cache.DeleteAll()

	if err := credentials.Validate(); err != nil {
		return uuid.Nil, err
	}

	dto, err := toUserCredentialsDto(&credentials)
	if err != nil {
		return uuid.Nil, err
	}

	query := s.psql.Insert("user_credentials").
		Columns("id", "user_id", "one_time_token", "ldap_dn", "username", "email", "password_hash", "password_salt").
		Values(dto.Id, dto.UserId, dto.OneTimeToken, dto.LdapDn, dto.Username, dto.Email, dto.PasswordHash, dto.PasswordSalt)

	sql, args, err := query.ToSql()
	if err != nil {
		return uuid.Nil, err
	}

	_, err = s.pool.Exec(ctx, sql, args...)
	if err != nil {
		return uuid.Nil, err
	}

	return credentials.Id, nil
}

func (s *userCredentialsStorage) GetUserCredentials(ctx context.Context, req *domain.GetUserCredentialsRequest) (domain.UserCredentials, error) {
	s.cache.DeleteExpired()

	if cacheCredentials := s.cache.Get(req.CacheKey()); cacheCredentials != nil {
		return cacheCredentials.Value(), nil
	}

	query := s.psql.Select("id", "user_id", "one_time_token", "ldap_dn", "username", "email", "password_hash", "password_salt").
		From("user_credentials")

	if req.Id != uuid.Nil {
		query = query.Where(sq.Eq{"id": req.Id})
	}

	if req.UserId != uuid.Nil {
		query = query.Where(sq.Eq{"user_id": req.UserId})
	}

	if req.Username != "" {
		query = query.Where(sq.Eq{"username": req.Username})
	}

	if req.Email != "" {
		query = query.Where(sq.Eq{"email": req.Email})
	}

	query = query.Limit(1)

	sql, args, err := query.ToSql()
	if err != nil {
		return domain.UserCredentials{}, err
	}

	row := s.pool.QueryRow(ctx, sql, args...)

	var dto userCredentialsDto
	err = row.Scan(&dto.Id, &dto.UserId, &dto.OneTimeToken, &dto.LdapDn, &dto.Username, &dto.Email, &dto.PasswordHash, &dto.PasswordSalt)
	if err != nil {
		return domain.UserCredentials{}, err
	}

	credentials, err := dto.toDomain()
	if err != nil {
		return domain.UserCredentials{}, err
	}

	s.cache.Set(req.CacheKey(), *credentials, ttlcache.DefaultTTL)

	return *credentials, nil
}

func (s *userCredentialsStorage) RotateOneTimeToken(ctx context.Context, req *domain.GetUserCredentialsRequest) error {
	s.cache.DeleteAll()

	newToken := uuid.New()

	query := s.psql.Update("user_credentials").
		Set("one_time_token", newToken)

	if req.Id != uuid.Nil {
		query = query.Where(sq.Eq{"id": req.Id})
	}

	if req.UserId != uuid.Nil {
		query = query.Where(sq.Eq{"user_id": req.UserId})
	}

	if req.Username != "" {
		query = query.Where(sq.Eq{"username": req.Username})
	}

	if req.Email != "" {
		query = query.Where(sq.Eq{"email": req.Email})
	}

	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}

	_, err = s.pool.Exec(ctx, sql, args...)
	return err
}
