package storage

import (
	"context"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	sharedDomain "aft/shared/pkg/domain"
)

var journalColumns = []string{
	"id",
	"user_id",
	"action",
	"entity",
	"description",
	"metadata",
	"created_at",
}

func NewJournalStorage(conn driver.Conn) sharedDomain.JournalStorage {
	return &journalStorage{
		conn:  conn,
		chsql: sq.StatementBuilder.PlaceholderFormat(sq.Question),
	}
}

type journalStorage struct {
	conn  driver.Conn
	chsql sq.StatementBuilderType
}

func (s *journalStorage) CreateJournalEntry(ctx context.Context, entry *sharedDomain.JournalEntry) error {
	if err := entry.Validate(); err != nil {
		zerolog.Ctx(ctx).Error().Err(err).Msg("journal entry create")
		return err
	}

	dto, err := toJournalEntryDto(entry)
	if err != nil {
		zerolog.Ctx(ctx).Error().Err(err).Msg("journal entry create")
		return err
	}

	insertQuery := s.chsql.Insert("journal_entries").
		Columns(journalColumns...).
		Values(
			dto.Id,
			dto.UserId,
			dto.Action,
			dto.Entity,
			dto.Description,
			dto.Metadata,
			dto.CreatedAt,
		)

	sql, args, err := insertQuery.ToSql()
	if err != nil {
		zerolog.Ctx(ctx).Error().Err(err).Msg("journal entry create")
		return err
	}

	batch, err := s.conn.PrepareBatch(ctx, sql)
	if err != nil {
		zerolog.Ctx(ctx).Error().Err(err).Msg("journal entry create")
		return err
	}

	if err = batch.Append(args...); err != nil {
		zerolog.Ctx(ctx).Error().Err(err).Msg("journal entry create")
		return err
	}

	if err = batch.Send(); err != nil {
		zerolog.Ctx(ctx).Error().Err(err).Msg("journal entry create")
		return err
	}

	return nil
}

func (s *journalStorage) JournalEntries(ctx context.Context, req *sharedDomain.GetJournalEntriesRequest) ([]*sharedDomain.JournalEntry, error) {
	query := s.chsql.Select(journalColumns...).From("journal_entries")

	if req.UserId != uuid.Nil {
		query = query.Where(sq.Eq{"user_id": req.UserId.String()})
	}

	if req.Action != "" {
		query = query.Where(sq.Eq{"action": req.Action})
	}

	if req.CreatedAtGte != nil {
		query = query.Where(sq.GtOrEq{"created_at": *req.CreatedAtGte})
	}

	if req.CreatedAtLte != nil {
		query = query.Where(sq.LtOrEq{"created_at": *req.CreatedAtLte})
	}

	query = query.OrderBy("created_at DESC")

	limit := req.Limit
	if limit <= 0 {
		limit = 100
	}
	query = query.Limit(uint64(limit))

	if req.Offset > 0 {
		query = query.Offset(uint64(req.Offset))
	}

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := s.conn.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []*sharedDomain.JournalEntry
	for rows.Next() {
		var dto journalEntryDto
		err := rows.Scan(
			&dto.Id,
			&dto.UserId,
			&dto.Action,
			&dto.Entity,
			&dto.Description,
			&dto.Metadata,
			&dto.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		entry, err := dto.toDomain()
		if err != nil {
			return nil, err
		}

		entries = append(entries, entry)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return entries, nil
}
