package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

func (r *WebSocketTicketRepository) Consume(ctx context.Context, hash []byte) (*domain.WebSocketSession, error) {
	var row websocketSessionRow
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(
			ctx,
			`SELECT s.user_id, t.session_id
			FROM websocket_tickets t
			JOIN refresh_sessions s ON s.id = t.session_id
			WHERE t.token_hash = $1`,
			hash,
		).Scan(
			&row.UserID,
			&row.SessionID,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrUnauthorized
		}
		if err != nil {
			return fmt.Errorf("find websocket ticket session: %w", err)
		}

		var activeUserID uint
		err = tx.QueryRow(
			ctx,
			`SELECT id FROM users WHERE id = $1 AND disabled_at IS NULL FOR SHARE`,
			row.UserID,
		).Scan(&activeUserID)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrUnauthorized
		}
		if err != nil {
			return fmt.Errorf("lock websocket user: %w", err)
		}

		err = tx.QueryRow(
			ctx,
			`SELECT expires_at FROM refresh_sessions
			WHERE id = $1 AND user_id = $2 AND expires_at > clock_timestamp()
			FOR SHARE`,
			row.SessionID,
			activeUserID,
		).Scan(&row.SessionExpiresAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrUnauthorized
		}
		if err != nil {
			return fmt.Errorf("lock websocket refresh session: %w", err)
		}

		err = tx.QueryRow(
			ctx,
			`DELETE FROM websocket_tickets
			WHERE token_hash = $1 AND session_id = $2
			AND expires_at > clock_timestamp() AND access_expires_at > clock_timestamp()
			AND $3::timestamptz > clock_timestamp()
			RETURNING access_expires_at`,
			hash,
			row.SessionID,
			row.SessionExpiresAt,
		).Scan(&row.AccessExpiresAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrUnauthorized
		}
		if err != nil {
			return fmt.Errorf("consume websocket ticket: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	session := websocketSessionToDomain(row)
	return &session, nil
}

func (r *WebSocketTicketRepository) GetActiveSession(ctx context.Context, userID, sessionID uint) (time.Time, error) {
	var expiresAt time.Time
	err := r.pool.QueryRow(
		ctx,
		`SELECT s.expires_at FROM refresh_sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.id = $1 AND s.user_id = $2
		AND s.expires_at > clock_timestamp() AND u.disabled_at IS NULL`,
		sessionID,
		userID,
	).Scan(&expiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, domain.ErrUnauthorized
	}
	if err != nil {
		return time.Time{}, classifyPostgresError(err)
	}
	return expiresAt, nil
}
