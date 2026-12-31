package postgres

import (
	"context"
	"errors"
	"fmt"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type HelpRequestRepository struct {
	pool *pgxpool.Pool
}

type helpRequestReader interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func NewHelpRequestRepository(pool *pgxpool.Pool) *HelpRequestRepository {
	return &HelpRequestRepository{
		pool: pool,
	}
}

func (r *HelpRequestRepository) List(ctx context.Context, userID uint, canReadOpen bool) ([]domain.HelpRequest, error) {
	err := checkHelpRequestActor(ctx, r.pool, userID)
	if err != nil {
		return nil, err
	}
	rows, err := r.pool.Query(
		ctx,
		`SELECT h.id, u.id, u.name, u.last_name, u.avatar_key,
		h.title, h.description, h.budget, h.industry_id, industry.name, h.deadline, h.status, h.created_at
		FROM help_requests h
		JOIN users u ON u.id = h.author_id AND u.disabled_at IS NULL
		LEFT JOIN industries industry ON industry.id = h.industry_id
		WHERE h.deleted_at IS NULL
		AND (h.author_id = $1 OR ($2::boolean AND h.status = 'open'))
		ORDER BY h.created_at DESC, h.id DESC`,
		userID,
		canReadOpen,
	)
	if err != nil {
		return nil, fmt.Errorf("query help requests: %w", classifyPostgresError(err))
	}
	data, err := pgx.CollectRows(rows, pgx.RowToStructByPos[helpRequestRow])
	if err != nil {
		return nil, fmt.Errorf("read help requests: %w", classifyPostgresError(err))
	}
	items := make([]domain.HelpRequest, len(data))
	for i, row := range data {
		items[i] = helpRequestToDomain(row)
	}
	return items, nil
}

func (r *HelpRequestRepository) GetByID(ctx context.Context, userID, id uint) (*domain.HelpRequest, error) {
	err := checkHelpRequestActor(ctx, r.pool, userID)
	if err != nil {
		return nil, err
	}
	return readHelpRequest(ctx, r.pool, id)
}

func readHelpRequest(ctx context.Context, reader helpRequestReader, id uint) (*domain.HelpRequest, error) {
	var row helpRequestRow
	err := reader.QueryRow(
		ctx,
		`SELECT h.id, u.id, u.name, u.last_name, u.avatar_key,
		h.title, h.description, h.budget, h.industry_id, industry.name, h.deadline, h.status, h.created_at
		FROM help_requests h
		JOIN users u ON u.id = h.author_id AND u.disabled_at IS NULL
		LEFT JOIN industries industry ON industry.id = h.industry_id
		WHERE h.id = $1 AND h.deleted_at IS NULL`,
		id,
	).Scan(
		&row.ID,
		&row.AuthorID,
		&row.AuthorName,
		&row.AuthorLastName,
		&row.AuthorAvatarKey,
		&row.Title,
		&row.Description,
		&row.Budget,
		&row.IndustryID,
		&row.IndustryName,
		&row.Deadline,
		&row.Status,
		&row.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read help request: %w", classifyPostgresError(err))
	}
	item := helpRequestToDomain(row)
	return &item, nil
}

func checkHelpRequestActor(ctx context.Context, reader helpRequestReader, userID uint) error {
	var id uint
	err := reader.QueryRow(
		ctx,
		`SELECT id FROM users WHERE id = $1 AND disabled_at IS NULL`,
		userID,
	).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrUnauthorized
	}
	if err != nil {
		return fmt.Errorf("check help request actor: %w", classifyPostgresError(err))
	}
	return nil
}
