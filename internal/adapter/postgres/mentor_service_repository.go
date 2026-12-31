package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MentorServiceRepository struct {
	pool *pgxpool.Pool
}

func NewMentorServiceRepository(pool *pgxpool.Pool) *MentorServiceRepository {
	return &MentorServiceRepository{pool: pool}
}

const mentorServiceColumns = `id, user_id, title, description, sessions_count,
	session_duration_minutes, price_amount, currency, is_active, archived_at, created_at, updated_at`

func (r *MentorServiceRepository) Create(ctx context.Context, service domain.MentorService) (*domain.MentorService, error) {
	row := mentorServiceToRow(service)

	rows, err := r.pool.Query(
		ctx,
		`INSERT INTO mentor_services
		(user_id, title, description, sessions_count, session_duration_minutes, price_amount, currency, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING `+mentorServiceColumns,
		row.UserID, row.Title,
		row.Description, row.SessionsCount,
		row.SessionDurationMinutes, row.PriceAmount,
		row.Currency, row.IsActive,
	)
	if err != nil {
		return nil, fmt.Errorf("create mentor service: %w", err)
	}
	createdRow, err := pgx.CollectOneRow(rows, pgx.RowToStructByPos[mentorServiceRow])
	if err != nil {
		return nil, fmt.Errorf("read created mentor service: %w", err)
	}

	created := mentorServiceToDomain(createdRow)

	return &created, nil
}

func (r *MentorServiceRepository) GetByID(ctx context.Context, id int32) (*domain.MentorService, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT `+mentorServiceColumns+`
		FROM mentor_services 
		WHERE id = $1 
		AND is_active = TRUE 
		AND archived_at IS NULL
		AND EXISTS (SELECT 1 FROM users WHERE users.id = mentor_services.user_id AND users.disabled_at IS NULL)`,
		id,
	)
	if err != nil {
		return nil, fmt.Errorf("get public mentor service: %w", err)
	}

	row, err := pgx.CollectOneRow(rows, pgx.RowToStructByPos[mentorServiceRow])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read public mentor service: %w", err)
	}

	service := mentorServiceToDomain(row)

	return &service, nil
}

func (r *MentorServiceRepository) ListByUserID(ctx context.Context, userID uint) ([]domain.MentorService, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT u.role, s.*
		FROM users u
		LEFT JOIN (
			SELECT `+mentorServiceColumns+`
			FROM mentor_services
			WHERE archived_at IS NULL
		) s ON s.user_id = u.id AND u.role = 'mentor'
		WHERE u.id = $1 AND u.disabled_at IS NULL
		ORDER BY s.id`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list mentor services: %w", classifyPostgresError(err))
	}
	defer rows.Close()

	var role *string
	services := make([]domain.MentorService, 0)
	for rows.Next() {
		if rows.RawValues()[1] == nil {
			targets := make([]any, len(rows.FieldDescriptions()))
			targets[0] = &role
			err := rows.Scan(targets...)
			if err != nil {
				return nil, fmt.Errorf("read mentor account: %w", classifyPostgresError(err))
			}
			continue
		}

		item, err := pgx.RowToStructByPos[mentorServiceListRow](rows)
		if err != nil {
			return nil, fmt.Errorf("read mentor service: %w", classifyPostgresError(err))
		}
		role = &item.Role
		services = append(services, mentorServiceToDomain(item.mentorServiceRow))
	}
	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("read mentor services: %w", classifyPostgresError(err))
	}
	if role == nil {
		return nil, domain.ErrUnauthorized
	}
	if *role != "mentor" {
		return nil, domain.ErrForbidden
	}

	return services, nil
}

func (r *MentorServiceRepository) ListActiveByUserID(ctx context.Context, userID uint) ([]domain.MentorService, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT `+mentorServiceColumns+`
		FROM mentor_services
		WHERE user_id = $1 
		AND is_active = TRUE 
		AND archived_at IS NULL 
		AND EXISTS (SELECT 1 FROM users WHERE users.id = mentor_services.user_id AND users.disabled_at IS NULL)
		ORDER BY id`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list active mentor services: %w", err)
	}

	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[mentorServiceRow])
	if err != nil {
		return nil, fmt.Errorf("read active mentor services: %w", err)
	}

	services := make([]domain.MentorService, len(items))
	for i, row := range items {
		services[i] = mentorServiceToDomain(row)
	}

	return services, nil
}

func (r *MentorServiceRepository) Update(
	ctx context.Context,
	userID uint,
	id int32,
	changes domain.MentorServiceChanges,
) (*domain.MentorService, error) {
	row := mentorServiceChangesToRow(changes)
	args := []any{id, userID}
	assignments := make([]string, 0, 8)
	addChange := func(column string, value any) {
		args = append(args, value)
		assignments = append(assignments, fmt.Sprintf("%s = $%d", column, len(args)))
	}

	if changes.Title != nil {
		addChange("title", row.Title)
	}
	if changes.Description != nil {
		addChange("description", row.Description)
	}
	if changes.SessionsCount != nil {
		addChange("sessions_count", row.SessionsCount)
	}
	if changes.SessionDurationMinutes != nil {
		addChange("session_duration_minutes", row.SessionDurationMinutes)
	}
	if changes.PriceAmount != nil {
		addChange("price_amount", row.PriceAmount)
	}
	if changes.Currency != nil {
		addChange("currency", row.Currency)
	}
	if changes.IsActive != nil {
		addChange("is_active", row.IsActive)
	}
	assignments = append(assignments, "updated_at = clock_timestamp()")
	var updatedRow mentorServiceRow
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		err := lockOwnedMentorService(ctx, tx, userID, id)
		if err != nil {
			return err
		}

		rows, err := tx.Query(
			ctx,
			`UPDATE mentor_services SET `+strings.Join(assignments, ", ")+`
			WHERE id = $1
			AND user_id = $2
			AND archived_at IS NULL
			RETURNING `+mentorServiceColumns,
			args...,
		)
		if err != nil {
			return fmt.Errorf("update mentor service: %w", err)
		}

		updatedRow, err = pgx.CollectOneRow(rows, pgx.RowToStructByPos[mentorServiceRow])
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("read updated mentor service: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("update mentor service transaction: %w", err)
	}

	updated := mentorServiceToDomain(updatedRow)

	return &updated, nil
}

func (r *MentorServiceRepository) Archive(ctx context.Context, userID uint, id int32) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		err := lockOwnedMentorService(ctx, tx, userID, id)
		if err != nil {
			return err
		}

		result, err := tx.Exec(
			ctx,
			`UPDATE mentor_services
			SET archived_at = clock_timestamp(),
			updated_at = clock_timestamp(),
			is_active = FALSE
			WHERE id = $1
			AND user_id = $2
			AND archived_at IS NULL`,
			id,
			userID,
		)
		if err != nil {
			return fmt.Errorf("archive mentor service: %w", err)
		}
		if result.RowsAffected() == 0 {
			return domain.ErrNotFound
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("archive mentor service transaction: %w", err)
	}

	return nil
}

func lockOwnedMentorService(ctx context.Context, tx pgx.Tx, userID uint, id int32) error {
	var ownerID uint
	err := tx.QueryRow(
		ctx,
		`SELECT user_id 
		FROM mentor_services
		WHERE id = $1 
		AND archived_at IS NULL
		FOR UPDATE`,
		id,
	).Scan(&ownerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("lock mentor service: %w", err)
	}
	return domain.CheckOwner(userID, ownerID)
}
