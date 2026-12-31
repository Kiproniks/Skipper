package postgres

import (
	"context"
	"errors"
	"fmt"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (r *HelpRequestRepository) Create(ctx context.Context, item domain.HelpRequest) (*domain.HelpRequest, error) {
	var created *domain.HelpRequest
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		role, err := lockHelpRequestActor(ctx, tx, item.Author.ID)
		if err != nil {
			return err
		}
		err = domain.CheckHelpRequestCreate(role)
		if err != nil {
			return err
		}
		var industryID *uint
		if item.Industry != nil {
			industryID = &item.Industry.ID
		}
		var id uint
		err = tx.QueryRow(
			ctx,
			`INSERT INTO help_requests (author_id, title, description, budget, industry_id, deadline)
			VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
			item.Author.ID,
			item.Title,
			item.Description,
			item.Budget,
			industryID,
			item.Deadline,
		).Scan(&id)
		if err != nil {
			return fmt.Errorf("insert help request: %w", err)
		}
		created, err = readHelpRequest(ctx, tx, id)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("create help request transaction: %w", helpRequestWriteError(err))
	}
	return created, nil
}

func (r *HelpRequestRepository) Update(ctx context.Context, userID, id uint, changes domain.HelpRequestChanges) (*domain.HelpRequest, error) {
	var updated *domain.HelpRequest
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		_, err := lockHelpRequestActor(ctx, tx, userID)
		if err != nil {
			return err
		}
		authorID, err := lockHelpRequest(ctx, tx, id, false)
		if err != nil {
			return err
		}
		err = domain.CheckHelpRequestOwner(userID, authorID)
		if err != nil {
			return err
		}
		_, err = tx.Exec(
			ctx,
			`UPDATE help_requests
			SET title = COALESCE($2::text, title), description = COALESCE($3::text, description),
			budget = CASE WHEN $6::boolean THEN $4::integer ELSE budget END,
			industry_id = CASE WHEN $7::boolean THEN $8::bigint ELSE industry_id END,
			status = COALESCE($5::text, status),
			deadline = CASE WHEN $9::boolean THEN $10::date ELSE deadline END,
			updated_at = clock_timestamp()
			WHERE id = $1`,
			id,
			changes.Title,
			changes.Description,
			changes.Budget,
			changes.Status,
			changes.BudgetProvided,
			changes.IndustryProvided,
			changes.IndustryID,
			changes.DeadlineProvided,
			changes.Deadline,
		)
		if err != nil {
			return fmt.Errorf("update help request fields: %w", err)
		}
		updated, err = readHelpRequest(ctx, tx, id)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("update help request transaction: %w", helpRequestWriteError(err))
	}
	return updated, nil
}

func (r *HelpRequestRepository) Delete(ctx context.Context, userID, id uint) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		_, err := lockHelpRequestActor(ctx, tx, userID)
		if err != nil {
			return err
		}
		authorID, err := lockHelpRequest(ctx, tx, id, true)
		if err != nil {
			return err
		}
		err = domain.CheckHelpRequestOwner(userID, authorID)
		if err != nil {
			return err
		}
		_, err = tx.Exec(
			ctx,
			`UPDATE help_requests
			SET deleted_at = clock_timestamp(), updated_at = clock_timestamp()
			WHERE id = $1 AND deleted_at IS NULL`,
			id,
		)
		return err
	})
	if err != nil {
		return fmt.Errorf("delete help request transaction: %w", helpRequestWriteError(err))
	}
	return nil
}

func lockHelpRequestActor(ctx context.Context, tx pgx.Tx, userID uint) (string, error) {
	var role string
	err := tx.QueryRow(
		ctx,
		`SELECT role FROM users WHERE id = $1 AND disabled_at IS NULL FOR SHARE`,
		userID,
	).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrUnauthorized
	}
	if err != nil {
		return "", fmt.Errorf("lock help request actor: %w", err)
	}
	return role, nil
}

func lockHelpRequest(ctx context.Context, tx pgx.Tx, id uint, includeDeleted bool) (uint, error) {
	var authorID uint
	err := tx.QueryRow(
		ctx,
		`SELECT author_id FROM help_requests
		WHERE id = $1 AND ($2::boolean OR deleted_at IS NULL)
		FOR UPDATE`,
		id,
		includeDeleted,
	).Scan(&authorID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, domain.ErrNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("lock help request: %w", err)
	}
	return authorID, nil
}

func helpRequestWriteError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" && pgErr.ConstraintName == "fk_help_requests_industry" {
		return &domain.FieldError{
			Err: domain.ErrValidation,
			Fields: map[string]string{
				"industry_id": "unknown industry ID",
			},
		}
	}
	return classifyPostgresError(err)
}
