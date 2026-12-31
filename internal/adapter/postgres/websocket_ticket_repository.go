package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type WebSocketTicketRepository struct {
	pool *pgxpool.Pool
}

func NewWebSocketTicketRepository(pool *pgxpool.Pool) *WebSocketTicketRepository {
	return &WebSocketTicketRepository{pool: pool}
}

func (r *WebSocketTicketRepository) Create(
	ctx context.Context,
	userID uint,
	refreshHash []byte,
	ticket domain.WebSocketTicket,
) (*domain.WebSocketTicket, error) {
	row := websocketTicketToRow(ticket)
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var activeUserID uint
		err := tx.QueryRow(
			ctx,
			`SELECT id FROM users
			WHERE id = $1 AND disabled_at IS NULL
			FOR SHARE`,
			userID,
		).Scan(&activeUserID)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrUnauthorized
		}
		if err != nil {
			return fmt.Errorf("lock websocket ticket user: %w", err)
		}

		var sessionExpiresAt time.Time
		err = tx.QueryRow(
			ctx,
			`SELECT id, expires_at FROM refresh_sessions
			WHERE token_hash = $1 AND user_id = $2 AND expires_at > clock_timestamp()
			FOR SHARE`,
			refreshHash,
			activeUserID,
		).Scan(
			&row.SessionID,
			&sessionExpiresAt,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrUnauthorized
		}
		if err != nil {
			return fmt.Errorf("lock websocket ticket session: %w", err)
		}

		err = tx.QueryRow(
			ctx,
			`INSERT INTO websocket_tickets (token_hash, session_id, access_expires_at, expires_at)
			SELECT $1, $2, $3, LEAST($4::timestamptz, $5::timestamptz)
			WHERE LEAST($4::timestamptz, $5::timestamptz) > clock_timestamp()
			RETURNING expires_at`,
			row.TokenHash,
			row.SessionID,
			row.AccessExpiresAt,
			row.ExpiresAt,
			sessionExpiresAt,
		).Scan(&row.ExpiresAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrUnauthorized
		}
		if err != nil {
			return fmt.Errorf("insert websocket ticket: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, classifyPostgresError(err)
	}

	stored := websocketTicketToDomain(row)
	return &stored, nil
}

func (r *WebSocketTicketRepository) DeleteExpired(ctx context.Context) error {
	_, err := r.pool.Exec(
		ctx,
		`DELETE FROM websocket_tickets WHERE expires_at <= CURRENT_TIMESTAMP`,
	)
	if err != nil {
		return classifyPostgresError(err)
	}
	return nil
}
