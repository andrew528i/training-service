package storage

import (
	"context"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jellydator/ttlcache/v3"

	"aft/backend/internal/domain"
)

func NewTrainingStorage(pool *pgxpool.Pool) domain.TrainingStorage {
	return &trainingStorage{
		pool: pool,
		psql: sq.StatementBuilder.PlaceholderFormat(sq.Dollar),
		cache: ttlcache.New[domain.CacheKey, []*domain.Training](
			ttlcache.WithTTL[domain.CacheKey, []*domain.Training](time.Hour),
		),
		userCacheKeys: ttlcache.New[uuid.UUID, []domain.CacheKey](
			ttlcache.WithTTL[uuid.UUID, []domain.CacheKey](time.Hour),
		),
	}
}

type trainingStorage struct {
	pool          *pgxpool.Pool
	psql          sq.StatementBuilderType
	cache         *ttlcache.Cache[domain.CacheKey, []*domain.Training]
	userCacheKeys *ttlcache.Cache[uuid.UUID, []domain.CacheKey]
}

func (s *trainingStorage) CreateTraining(ctx context.Context, training *domain.Training) error {
	if err := training.Validate(); err != nil {
		return err
	}

	dto, err := toTrainingDto(training)
	if err != nil {
		return err
	}

	query := s.psql.Insert("training").
		Columns("id", "template_id", "user_id", "status", "completed_at", "created_at").
		Values(dto.Id, dto.TemplateId, dto.UserId, dto.Status, dto.CompletedAt, dto.CreatedAt)

	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}

	_, err = s.pool.Exec(ctx, sql, args...)
	if err != nil {
		return err
	}

	s.invalidateUserCache(training.UserId)

	return nil
}

func (s *trainingStorage) UpdateTraining(ctx context.Context, req *domain.UpdateTrainingRequest) error {
	query := s.psql.Select("user_id").
		From("training").
		Where(sq.Eq{"id": req.Id}).
		Limit(1)

	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}

	var userId uuid.UUID
	err = s.pool.QueryRow(ctx, sql, args...).Scan(&userId)
	if err != nil {
		return fmt.Errorf("training not found: %w", err)
	}

	updateQuery := s.psql.Update("training").
		Set("status", req.Status)

	if req.Status == domain.TrainingStatusCompleted {
		updateQuery = updateQuery.Set("completed_at", time.Now())
	}

	updateQuery = updateQuery.Where(sq.Eq{"id": req.Id})

	updateSql, updateArgs, err := updateQuery.ToSql()
	if err != nil {
		return err
	}

	result, err := s.pool.Exec(ctx, updateSql, updateArgs...)
	if err != nil {
		return err
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("no training updated for id %s", req.Id)
	}

	s.invalidateUserCache(userId)

	return nil
}

func (s *trainingStorage) Trainings(ctx context.Context, req *domain.GetTrainingsRequest) ([]*domain.Training, error) {
	s.cache.DeleteExpired()
	s.userCacheKeys.DeleteExpired()

	cacheKey := req.CacheKey()
	if cacheTrainings := s.cache.Get(cacheKey); cacheTrainings != nil {
		return cacheTrainings.Value(), nil
	}

	query := s.psql.Select("id", "template_id", "user_id", "status", "completed_at", "created_at").
		From("training")

	if len(req.TemplateIds) > 0 {
		query = query.Where(sq.Eq{"template_id": req.TemplateIds})
	}

	if len(req.UserIds) > 0 {
		query = query.Where(sq.Eq{"user_id": req.UserIds})
	}

	query = query.OrderBy("created_at DESC", "id")

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trainings []*domain.Training
	affectedUsers := make(map[uuid.UUID]bool)

	for rows.Next() {
		var dto trainingDto

		err := rows.Scan(&dto.Id, &dto.TemplateId, &dto.UserId, &dto.Status, &dto.CompletedAt, &dto.CreatedAt)
		if err != nil {
			return nil, err
		}

		training, err := dto.toDomain()
		if err != nil {
			return nil, err
		}

		trainings = append(trainings, training)
		affectedUsers[dto.UserId] = true
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	// Cache the result
	s.cache.Set(cacheKey, trainings, ttlcache.DefaultTTL)

	// Track this cache key for each affected user
	for userId := range affectedUsers {
		s.trackCacheKeyForUser(userId, cacheKey)
	}

	return trainings, nil
}

func (s *trainingStorage) invalidateUserCache(userId uuid.UUID) {
	if userKeys := s.userCacheKeys.Get(userId); userKeys != nil {
		for _, key := range userKeys.Value() {
			s.cache.Delete(key)
		}
		s.userCacheKeys.Delete(userId)
	}
}

func (s *trainingStorage) trackCacheKeyForUser(userId uuid.UUID, cacheKey domain.CacheKey) {
	var userKeys []domain.CacheKey
	if existingKeys := s.userCacheKeys.Get(userId); existingKeys != nil {
		userKeys = existingKeys.Value()
	}

	for _, key := range userKeys {
		if key == cacheKey {
			return
		}
	}

	userKeys = append(userKeys, cacheKey)
	s.userCacheKeys.Set(userId, userKeys, ttlcache.DefaultTTL)
}

func (s *trainingStorage) CountTrainings(ctx context.Context, req *domain.GetTrainingsRequest) (int, error) {
	query := s.psql.Select("COUNT(*)").
		From("training")

	if len(req.TemplateIds) > 0 {
		query = query.Where(sq.Eq{"template_id": req.TemplateIds})
	}

	if len(req.UserIds) > 0 {
		query = query.Where(sq.Eq{"user_id": req.UserIds})
	}

	if len(req.Statuses) > 0 {
		query = query.Where(sq.Eq{"status": req.Statuses})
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
