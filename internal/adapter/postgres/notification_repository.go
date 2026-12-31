package postgres

import (
	"context"
	"errors"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const notificationSelect = `SELECT n.id, n.type, n.report_id, r.target_type, r.target_id, r.decision_action,
	r.decision_fields, v.consultation_id, n.is_read, n.created_at
	FROM user_notifications n
	JOIN reports r ON r.id = n.report_id
	LEFT JOIN reviews v ON r.target_type = 'review' AND v.id = r.target_id`

type NotificationRepository struct {
	pool *pgxpool.Pool
}

func NewNotificationRepository(pool *pgxpool.Pool) *NotificationRepository {
	return &NotificationRepository{
		pool: pool,
	}
}

func (r *NotificationRepository) List(ctx context.Context, userID uint, isRead *bool) (*domain.NotificationList, error) {
	var result domain.NotificationList
	options := pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	}
	err := pgx.BeginTxFunc(ctx, r.pool, options, func(tx pgx.Tx) error {
		query := notificationSelect + `
			WHERE n.user_id = $1 AND ($2::boolean IS NULL OR n.is_read = $2)
			ORDER BY n.created_at DESC, n.id DESC`
		items, err := readNotifications(ctx, tx, query, userID, isRead)
		if err != nil {
			return err
		}
		result.Items = items
		result.UnreadCount, err = countUnreadNotifications(ctx, tx, userID)
		return err
	})
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	return &result, nil
}

func readNotifications(ctx context.Context, tx pgx.Tx, query string, userID uint, isRead *bool) ([]domain.Notification, error) {
	rows, err := tx.Query(ctx, query, userID, isRead)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]domain.Notification, 0)
	for rows.Next() {
		item, err := scanNotification(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	return items, rows.Err()
}

func scanNotification(result pgx.Row) (*domain.Notification, error) {
	var row notificationRow
	err := result.Scan(
		&row.ID,
		&row.Type,
		&row.ReportID,
		&row.TargetType,
		&row.TargetID,
		&row.Action,
		&row.Fields,
		&row.ConsultationID,
		&row.IsRead,
		&row.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotificationNotFound
	}
	if err != nil {
		return nil, err
	}
	item := notificationToDomain(row)
	return &item, nil
}

func countUnreadNotifications(ctx context.Context, tx pgx.Tx, userID uint) (int64, error) {
	var count int64
	err := tx.QueryRow(
		ctx,
		`SELECT count(*) FROM user_notifications WHERE user_id = $1 AND NOT is_read`,
		userID,
	).Scan(&count)
	return count, err
}

func lockNotificationInbox(ctx context.Context, tx pgx.Tx, userID uint) error {
	_, err := tx.Exec(
		ctx,
		`SELECT pg_advisory_xact_lock(hashtextextended('user_notifications:' || $1::bigint::text, 0))`,
		userID,
	)
	return err
}
