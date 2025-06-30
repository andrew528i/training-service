package storage

import (
	"context"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jellydator/ttlcache/v3"

	"aft/shared/pkg/domain"
)

func NewUserStorage(pool *pgxpool.Pool) domain.UserStorage {
	return &userStorage{
		pool: pool,
		psql: sq.StatementBuilder.PlaceholderFormat(sq.Dollar),
		cache: ttlcache.New[domain.CacheKey, []*domain.User](
			ttlcache.WithTTL[domain.CacheKey, []*domain.User](time.Hour),
		),
	}
}

type userStorage struct {
	pool  *pgxpool.Pool
	psql  sq.StatementBuilderType
	cache *ttlcache.Cache[domain.CacheKey, []*domain.User]
}

func (s *userStorage) CreateUser(ctx context.Context, user *domain.User) error {
	s.cache.DeleteAll()

	if err := user.Validate(); err != nil {
		return err
	}

	dto, err := toUserDto(user)
	if err != nil {
		return err
	}

	query := s.psql.Insert(`"user"`).
		Columns("id", "authenticator", "active", "created_at").
		Values(dto.Id, dto.Authenticator, dto.Active, dto.CreatedAt)

	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}

	_, err = s.pool.Exec(ctx, sql, args...)
	return err
}

func (s *userStorage) UpdateUser(ctx context.Context, user *domain.User) error {
	s.cache.DeleteAll()

	if err := user.Validate(); err != nil {
		return err
	}

	dto, err := toUserDto(user)
	if err != nil {
		return err
	}

	query := s.psql.Update(`"user"`).
		Set("active", dto.Active).
		Where(sq.Eq{"id": dto.Id})

	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}

	_, err = s.pool.Exec(ctx, sql, args...)
	return err
}

func (s *userStorage) Users(ctx context.Context, req *domain.GetUsersRequest) ([]*domain.User, error) {
	s.cache.DeleteExpired()
	req.Validate()

	if cacheUsers := s.cache.Get(req.CacheKey()); cacheUsers != nil {
		return cacheUsers.Value(), nil
	}

	query := s.psql.Select("id", "authenticator", "active", "created_at").
		From(`"user"`)

	if len(req.Ids) > 0 {
		query = query.Where(sq.Eq{"id": req.Ids})
	}

	if req.Authenticator != "" {
		query = query.Where(sq.Eq{"authenticator": req.Authenticator})
	}

	query = query.OrderBy("id").
		Limit(uint64(req.Limit)).
		Offset(uint64(req.Offset))

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*domain.User
	for rows.Next() {
		var dto userDto

		err := rows.Scan(&dto.Id, &dto.Authenticator, &dto.Active, &dto.CreatedAt)
		if err != nil {
			return nil, err
		}

		user, err := dto.toDomain()
		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	s.cache.Set(req.CacheKey(), users, ttlcache.DefaultTTL)

	return users, nil
}

func (s *userStorage) CountUsers(ctx context.Context, req *domain.GetUsersRequest) (int, error) {
	req.Validate()

	query := s.psql.Select("COUNT(*)").
		From(`"user"`)

	if len(req.Ids) > 0 {
		query = query.Where(sq.Eq{"id": req.Ids})
	}

	if req.Authenticator != "" {
		query = query.Where(sq.Eq{"authenticator": req.Authenticator})
	}

	sql, args, err := query.ToSql()
	if err != nil {
		return 0, err
	}

	var count int
	err = s.pool.QueryRow(ctx, sql, args...).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}
