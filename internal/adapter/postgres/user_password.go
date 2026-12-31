package postgres

import (
	"context"
	"errors"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

func (r *UserRepository) ChangePassword(ctx context.Context, userID uint, expectedHash, newHash string) ([]uint, error) {
	var sessionIDs []uint
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var currentHash string
		err := tx.QueryRow(
			ctx,
			`SELECT password_hash FROM users
			WHERE id = $1 AND disabled_at IS NULL
			FOR NO KEY UPDATE`,
			userID,
		).Scan(&currentHash)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrUnauthorized
		}
		if err != nil {
			return err
		}
		if currentHash != expectedHash {
			return domain.ErrInvalidCurrentPassword
		}

		_, err = tx.Exec(
			ctx,
			`UPDATE users
			SET password_hash = $2
			WHERE id = $1`,
			userID,
			newHash,
		)
		if err != nil {
			return err
		}
		rows, err := tx.Query(
			ctx,
			`DELETE FROM refresh_sessions
			WHERE user_id = $1
			RETURNING id`,
			userID,
		)
		if err != nil {
			return err
		}
		sessionIDs, err = pgx.CollectRows(rows, pgx.RowTo[uint])
		return err
	})
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	return sessionIDs, nil
}
