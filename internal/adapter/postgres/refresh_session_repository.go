package postgres

import (
	"context"
	"errors"
	"fmt"
	"skipper-backend/internal/domain"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RefreshSessionRepository struct {
	pool *pgxpool.Pool
}

func NewRefreshSessionRepository(pool *pgxpool.Pool) *RefreshSessionRepository {
	return &RefreshSessionRepository{pool: pool}
}

func (r *RefreshSessionRepository) Create(ctx context.Context, session *domain.RefreshSession, expectedPasswordHash string) error {
	row := refreshSessionToRow(*session)

	err := r.pool.
		QueryRow(
			ctx,
			`INSERT INTO refresh_sessions
		(user_id, token_hash, expires_at, created_at, device, last_used_at)
		SELECT id, $2, $3, CURRENT_TIMESTAMP, $4, CURRENT_TIMESTAMP
		FROM users
		WHERE id = $1 AND disabled_at IS NULL AND password_hash = $5
		FOR SHARE
		RETURNING id, created_at, last_used_at`,
			session.UserID,
			session.TokenHash,
			session.ExpiresAt,
			session.Device,
			expectedPasswordHash,
		).
		Scan(
			&row.ID,
			&row.CreatedAt,
			&row.LastUsedAt,
		)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrUnauthorized
	}
	if err != nil {
		return fmt.Errorf("create refresh session: %w", classifyPostgresError(err))
	}

	session.ID = row.ID
	session.CreatedAt = row.CreatedAt
	session.LastUsedAt = row.LastUsedAt
	return nil
}

func (r *RefreshSessionRepository) GetByHash(ctx context.Context, hash []byte) (*domain.RefreshSession, error) {
	var row refreshSessionRow

	err := r.pool.
		QueryRow(
			ctx,
			`SELECT id, user_id, token_hash, expires_at, created_at, device, last_used_at
		FROM refresh_sessions
		WHERE token_hash = $1`,
			hash,
		).
		Scan(
			&row.ID,
			&row.UserID,
			&row.TokenHash,
			&row.ExpiresAt,
			&row.CreatedAt,
			&row.Device,
			&row.LastUsedAt,
		)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get refresh session by hash: %w", classifyPostgresError(err))
	}

	session := refreshSessionToDomain(row)
	return &session, nil

}

func (r *RefreshSessionRepository) ListActiveByUserID(ctx context.Context, userID uint, now time.Time) ([]domain.RefreshSession, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT 
		id, user_id, token_hash, expires_at, created_at, device, last_used_at
		FROM refresh_sessions
		WHERE user_id = $1 AND expires_at > $2
		ORDER BY last_used_at DESC, id DESC`,
		userID,
		now,
	)
	if err != nil {
		return nil, fmt.Errorf("query active refresh sessions: %w", classifyPostgresError(err))
	}

	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[refreshSessionRow])
	if err != nil {
		return nil, fmt.Errorf("read active refresh sessions: %w", classifyPostgresError(err))
	}

	sessions := make([]domain.RefreshSession, len(items))
	for i, row := range items {
		sessions[i] = refreshSessionToDomain(row)
	}

	return sessions, nil
}

func (r *RefreshSessionRepository) RevokeActiveByID(ctx context.Context, userID uint, sessionID int64, now time.Time) ([]byte, error) {
	var tokenHash []byte
	err := r.pool.QueryRow(
		ctx,
		`DELETE FROM refresh_sessions
		WHERE id = $1 
		AND user_id = $2 
		AND expires_at > $3
		RETURNING token_hash`,
		sessionID,
		userID,
		now,
	).Scan(&tokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("revoke refresh session by id: %w", classifyPostgresError(err))
	}

	return tokenHash, nil
}

func (r *RefreshSessionRepository) Revoke(ctx context.Context, hash []byte) (uint, error) {
	var sessionID uint
	err := r.pool.QueryRow(
		ctx,
		`DELETE FROM refresh_sessions WHERE token_hash = $1 RETURNING id`,
		hash,
	).Scan(&sessionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("delete refresh session: %w", classifyPostgresError(err))
	}
	return sessionID, nil
}

func (r *RefreshSessionRepository) RevokeAll(ctx context.Context, userId uint) ([]uint, error) {
	rows, err := r.pool.Query(
		ctx,
		`DELETE FROM refresh_sessions WHERE user_id = $1 RETURNING id`,
		userId,
	)
	if err != nil {
		return nil, fmt.Errorf("revoke all user tokens: %w", classifyPostgresError(err))
	}
	sessionIDs, err := pgx.CollectRows(rows, pgx.RowTo[uint])
	if err != nil {
		return nil, fmt.Errorf("read revoked refresh sessions: %w", classifyPostgresError(err))
	}
	return sessionIDs, nil
}

func (r *RefreshSessionRepository) Rotate(
	ctx context.Context,
	oldHash []byte,
	newHash []byte,
	newExpiresAt time.Time,
	now time.Time,
) (*domain.RefreshSession, error) {
	var row refreshSessionRow

	err := r.pool.QueryRow(
		ctx,
		`UPDATE refresh_sessions
		SET token_hash = $2, expires_at = $3, last_used_at = $4
		WHERE token_hash = $1
		AND expires_at > $4
		RETURNING id, user_id, token_hash, expires_at, created_at, device, last_used_at`,
		oldHash,
		newHash,
		newExpiresAt,
		now,
	).Scan(
		&row.ID,
		&row.UserID,
		&row.TokenHash,
		&row.ExpiresAt,
		&row.CreatedAt,
		&row.Device,
		&row.LastUsedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrInvalidRefreshToken
	}
	if err != nil {
		return nil, fmt.Errorf("rotate refresh session: %w", classifyPostgresError(err))
	}

	session := refreshSessionToDomain(row)
	return &session, nil
}
