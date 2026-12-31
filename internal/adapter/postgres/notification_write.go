package postgres

import (
	"context"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

func (r *NotificationRepository) SetRead(ctx context.Context, userID, id uint, isRead bool) (*domain.NotificationReadResult, bool, error) {
	var result domain.NotificationReadResult
	var changed bool
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		err := lockNotificationInbox(ctx, tx, userID)
		if err != nil {
			return err
		}
		query := notificationSelect + ` WHERE n.user_id = $1 AND n.id = $2`
		item, err := scanNotification(tx.QueryRow(ctx, query, userID, id))
		if err != nil {
			return err
		}
		changed = item.IsRead != isRead
		if changed {
			_, err = tx.Exec(
				ctx,
				`UPDATE user_notifications SET is_read = $3 WHERE user_id = $1 AND id = $2`,
				userID,
				id,
				isRead,
			)
			if err != nil {
				return err
			}
			item.IsRead = isRead
		}
		result.Notification = *item
		result.UnreadCount, err = countUnreadNotifications(ctx, tx, userID)
		return err
	})
	if err != nil {
		return nil, false, classifyPostgresError(err)
	}
	return &result, changed, nil
}

func (r *NotificationRepository) Delete(ctx context.Context, userID, id uint) (*domain.NotificationDeleteResult, error) {
	result := domain.NotificationDeleteResult{
		NotificationID: id,
	}
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		err := lockNotificationInbox(ctx, tx, userID)
		if err != nil {
			return err
		}
		tag, err := tx.Exec(
			ctx,
			`DELETE FROM user_notifications WHERE user_id = $1 AND id = $2`,
			userID,
			id,
		)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return domain.ErrNotificationNotFound
		}
		result.UnreadCount, err = countUnreadNotifications(ctx, tx, userID)
		return err
	})
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	return &result, nil
}

func insertReportNotifications(ctx context.Context, tx pgx.Tx, item domain.Report) ([]domain.NotificationDelivery, error) {
	query := `SELECT pg_advisory_xact_lock(lock_key)
		FROM (
		    SELECT DISTINCT hashtextextended('user_notifications:' || user_id::text, 0) AS lock_key
		    FROM unnest(ARRAY[$1::bigint, $2::bigint]) AS ids(user_id)
		) keys
		ORDER BY lock_key`
	_, err := tx.Exec(ctx, query, item.ReporterID, item.TargetOwnerID)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(
		ctx,
		`INSERT INTO user_notifications (user_id, report_id, type, created_at)
		SELECT $1::bigint, $3::bigint, 'report_result', $4::timestamptz
		UNION ALL
		SELECT $2, $3, 'content_report_result', $4
		WHERE $2::bigint <> $1`,
		item.ReporterID,
		item.TargetOwnerID,
		item.ID,
		item.Decision.DecidedAt,
	)
	if err != nil {
		return nil, err
	}
	recipients := []uint{item.ReporterID}
	if item.TargetOwnerID != item.ReporterID {
		recipients = append(recipients, item.TargetOwnerID)
	}

	deliveries := make([]domain.NotificationDelivery, 0, len(recipients))
	query = notificationSelect + ` WHERE n.user_id = $1 AND n.report_id = $2`
	for _, userID := range recipients {
		item, err := scanNotification(tx.QueryRow(ctx, query, userID, item.ID))
		if err != nil {
			return nil, err
		}
		count, err := countUnreadNotifications(ctx, tx, userID)
		if err != nil {
			return nil, err
		}
		deliveries = append(deliveries, domain.NotificationDelivery{
			UserID: userID,
			Result: domain.NotificationReadResult{
				Notification: *item,
				UnreadCount:  count,
			},
		})
	}
	return deliveries, nil
}
