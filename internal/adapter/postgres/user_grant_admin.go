package postgres

import (
	"context"
	"errors"
	"fmt"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

func (r *UserRepository) GrantAdminRole(ctx context.Context, actorID, targetID uint) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		actorRole, err := lockActiveUserRole(ctx, tx, actorID)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrForbidden
		}
		if err != nil {
			return fmt.Errorf("lock role grant actor: %w", err)
		}
		if actorRole != domain.SuperuserRole {
			return domain.ErrForbidden
		}

		targetRole, err := lockActiveUserRole(ctx, tx, targetID)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrUserNotFound
		}
		if err != nil {
			return fmt.Errorf("lock role grant target: %w", err)
		}
		if targetRole == domain.AdminRole {
			return nil
		}
		if targetRole != domain.DefaultUserRole {
			return domain.ErrInvalidState
		}

		var hasUnfinishedApplication bool
		err = tx.QueryRow(
			ctx,
			`SELECT EXISTS (
				SELECT 1 FROM mentor_applications
				WHERE user_id = $1 AND archived_at IS NULL AND status IN ('new', 'pending')
			)`,
			targetID,
		).Scan(&hasUnfinishedApplication)
		if err != nil {
			return fmt.Errorf("check unfinished mentor applications: %w", err)
		}
		if hasUnfinishedApplication {
			return domain.ErrInvalidState
		}

		_, err = tx.Exec(
			ctx,
			`UPDATE users SET role = $2 WHERE id = $1`,
			targetID,
			domain.AdminRole,
		)
		return err
	})
	if err != nil {
		return fmt.Errorf("grant admin role: %w", classifyPostgresError(err))
	}

	return nil
}

func lockActiveUserRole(ctx context.Context, tx pgx.Tx, userID uint) (string, error) {
	var role string
	err := tx.QueryRow(
		ctx,
		`SELECT role
		FROM users
		WHERE id = $1 AND disabled_at IS NULL
		FOR UPDATE`,
		userID,
	).Scan(&role)
	return role, err
}
