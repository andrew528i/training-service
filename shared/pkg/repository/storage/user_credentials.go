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
		cache: ttlcache.New[domain.CacheKey, []*domain.UserCredentials](
			ttlcache.WithTTL[domain.CacheKey, []*domain.UserCredentials](time.Hour),
		),
	}
}

type userCredentialsStorage struct {
	pool  *pgxpool.Pool
	psql  sq.StatementBuilderType
	cache *ttlcache.Cache[domain.CacheKey, []*domain.UserCredentials]
}

func (s *userCredentialsStorage) CreateUserCredentials(ctx context.Context, credentials *domain.UserCredentials) error {
	s.cache.DeleteAll()

	if err := credentials.Validate(); err != nil {
		return err
	}

	dto, err := toUserCredentialsDto(credentials)
	if err != nil {
		return err
	}

	query := s.psql.Insert("user_credentials").
		Columns(
			"id",
			"user_id",
			"one_time_token",
			"ldap_dn",
			"username",
			"email",
			"password_hash",
			"password_salt",
		).
		Values(
			dto.Id,
			dto.UserId,
			dto.OneTimeToken,
			dto.LdapDn,
			dto.Username,
			dto.Email,
			dto.PasswordHash,
			dto.PasswordSalt,
		)

	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}

	_, err = s.pool.Exec(ctx, sql, args...)
	if err != nil {
		return err
	}

	return nil
}

func (s *userCredentialsStorage) UpdateUserCredentials(ctx context.Context, credentials *domain.UserCredentials) error {
	s.cache.DeleteAll()

	if err := credentials.Validate(); err != nil {
		return err
	}

	dto, err := toUserCredentialsDto(credentials)
	if err != nil {
		return err
	}

	query := s.psql.Update("user_credentials").
		Set("ldap_dn", dto.LdapDn).
		Set("username", dto.Username).
		Set("email", dto.Email).
		Set("password_hash", dto.PasswordHash).
		Set("password_salt", dto.PasswordSalt).
		Where(sq.Eq{"id": dto.Id})

	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}

	_, err = s.pool.Exec(ctx, sql, args...)
	return err
}

func (s *userCredentialsStorage) UserCredentials(ctx context.Context, req *domain.GetUserCredentialsRequest) ([]*domain.UserCredentials, error) {
	s.cache.DeleteExpired()

	if cacheCredentials := s.cache.Get(req.CacheKey()); cacheCredentials != nil {
		return cacheCredentials.Value(), nil
	}

	query := s.psql.Select(
		"id",
		"user_id",
		"one_time_token",
		"ldap_dn",
		"username",
		"email",
		"password_hash",
		"password_salt",
	).From("user_credentials")

	if req.Id != uuid.Nil {
		query = query.Where(sq.Eq{"id": req.Id})
	}

	if len(req.UserIds) > 0 {
		query = query.Where(sq.Eq{"user_id": req.UserIds})
	}

	if req.Username != "" {
		query = query.Where(sq.Eq{"username": req.Username})
	}

	if req.Email != "" {
		query = query.Where(sq.Eq{"email": req.Email})
	}

	if req.OneTimeToken != "" {
		query = query.Where(sq.Eq{"one_time_token": req.OneTimeToken})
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

	var credentialsList []*domain.UserCredentials
	for rows.Next() {
		var dto userCredentialsDto
		err = rows.Scan(
			&dto.Id,
			&dto.UserId,
			&dto.OneTimeToken,
			&dto.LdapDn,
			&dto.Username,
			&dto.Email,
			&dto.PasswordHash,
			&dto.PasswordSalt,
		)
		if err != nil {
			return nil, err
		}

		credentials, err := dto.toDomain()
		if err != nil {
			return nil, err
		}

		credentialsList = append(credentialsList, credentials)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	s.cache.Set(req.CacheKey(), credentialsList, ttlcache.DefaultTTL)

	return credentialsList, nil
}

func (s *userCredentialsStorage) RotateOneTimeToken(ctx context.Context, req *domain.GetUserCredentialsRequest) error {
	s.cache.DeleteAll()

	newToken := uuid.New()

	query := s.psql.Update("user_credentials").
		Set("one_time_token", newToken)

	if req.Id != uuid.Nil {
		query = query.Where(sq.Eq{"id": req.Id})
	}

	if len(req.UserIds) > 0 {
		query = query.Where(sq.Eq{"user_id": req.UserIds})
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
