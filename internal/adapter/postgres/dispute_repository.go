package postgres

import (
	"context"
	"errors"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const disputeColumns = `d.id,d.consultation_id,d.review_id,d.mentor_id,d.mentee_id,d.opened_by,d.admin_id,
    d.reason,d.comment,d.status,d.created_at,d.closed_at,d.decision,d.decision_comment,
    (SELECT chat_id FROM dispute_chats WHERE dispute_id=d.id AND party='mentor'),
    (SELECT chat_id FROM dispute_chats WHERE dispute_id=d.id AND party='mentee')`

type DisputeRepository struct {
	pool *pgxpool.Pool
}

type disputeReader interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func NewDisputeRepository(pool *pgxpool.Pool) *DisputeRepository {
	return &DisputeRepository{
		pool: pool,
	}
}

func (r *DisputeRepository) List(ctx context.Context, userID uint, admin bool, status string) ([]domain.Dispute, error) {
	err := checkDisputeActor(ctx, r.pool, userID)
	if err != nil {
		return nil, err
	}
	rows, err := r.pool.Query(
		ctx,
		`SELECT `+disputeColumns+` FROM disputes d
		WHERE ($2::boolean AND d.status=$3) OR (NOT $2::boolean AND $1 IN(d.mentor_id,d.mentee_id))
		ORDER BY CASE WHEN $2 THEN d.created_at END ASC, CASE WHEN $2 THEN d.id END ASC,
		CASE WHEN NOT $2 THEN d.created_at END DESC, CASE WHEN NOT $2 THEN d.id END DESC`,
		userID,
		admin,
		status,
	)
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	data, err := pgx.CollectRows(rows, pgx.RowToStructByPos[disputeRow])
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	items := make([]domain.Dispute, len(data))
	for i, row := range data {
		items[i] = disputeToDomain(row)
	}
	return items, nil
}

func (r *DisputeRepository) Get(ctx context.Context, userID, id uint) (*domain.Dispute, error) {
	err := checkDisputeActor(ctx, r.pool, userID)
	if err != nil {
		return nil, err
	}
	return readDispute(ctx, r.pool, id)
}

func readDispute(ctx context.Context, reader disputeReader, id uint) (*domain.Dispute, error) {
	row, err := scanDispute(reader.QueryRow(
		ctx,
		`SELECT `+disputeColumns+` FROM disputes d WHERE d.id=$1`,
		id,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	item := disputeToDomain(row)
	return &item, nil
}

func scanDispute(row pgx.Row) (disputeRow, error) {
	var item disputeRow
	err := row.Scan(
		&item.ID,
		&item.ConsultationID,
		&item.ReviewID,
		&item.MentorID,
		&item.MenteeID,
		&item.OpenedBy,
		&item.AdminID,
		&item.Reason,
		&item.Comment,
		&item.Status,
		&item.CreatedAt,
		&item.ClosedAt,
		&item.Decision,
		&item.DecisionComment,
		&item.MentorChatID,
		&item.MenteeChatID,
	)
	return item, err
}

func lockDisputeActor(ctx context.Context, tx pgx.Tx, userID uint) error {
	var id uint
	err := tx.QueryRow(
		ctx,
		`SELECT id FROM users WHERE id=$1 AND disabled_at IS NULL FOR SHARE`,
		userID,
	).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrUnauthorized
	}
	return err
}

func lockTargetDispute(ctx context.Context, tx pgx.Tx, consultationID, reviewID *uint) (*domain.Dispute, error) {
	var id uint
	err := tx.QueryRow(
		ctx,
		`SELECT id FROM disputes WHERE consultation_id=$1 OR review_id=$2 FOR UPDATE`,
		consultationID,
		reviewID,
	).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return readDispute(ctx, tx, id)
}

func checkDisputeActor(ctx context.Context, reader disputeReader, userID uint) error {
	var id uint
	err := reader.QueryRow(
		ctx,
		`SELECT id FROM users WHERE id=$1 AND disabled_at IS NULL`,
		userID,
	).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrUnauthorized
	}
	return classifyPostgresError(err)
}
