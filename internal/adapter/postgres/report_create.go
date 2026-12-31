package postgres

import (
	"context"
	"errors"
	"fmt"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

func (r *ReportRepository) Create(ctx context.Context, item domain.Report) (*domain.Report, error) {
	var created *domain.Report
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		err := lockReportActor(ctx, tx, item.ReporterID)
		if err != nil {
			return err
		}
		ownerID, err := lockReportTarget(ctx, tx, item)
		if err != nil {
			return err
		}
		query := `INSERT INTO reports (reporter_id, target_type, target_id, target_owner_id, reason)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (reporter_id, target_type, target_id) WHERE status IN ('new', 'in_review') DO NOTHING
			RETURNING ` + reportColumns
		created, err = scanReport(tx.QueryRow(ctx, query, item.ReporterID, item.TargetType, item.TargetID, ownerID, item.Reason))
		if errors.Is(err, domain.ErrReportNotFound) {
			return domain.ErrReportAlreadyOpen
		}
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("create report: %w", classifyPostgresError(err))
	}
	return created, nil
}

func lockReportActor(ctx context.Context, tx pgx.Tx, userID uint) error {
	var id uint
	err := tx.QueryRow(
		ctx,
		`SELECT id FROM users
		WHERE id = $1 AND disabled_at IS NULL
		FOR KEY SHARE`,
		userID,
	).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrUnauthorized
	}
	return err
}

func lockReportTarget(ctx context.Context, tx pgx.Tx, item domain.Report) (uint, error) {
	var ownerID uint
	if item.TargetType == domain.ReportProfile {
		err := tx.QueryRow(
			ctx,
			`SELECT u.id FROM users u
			WHERE u.id = $1 AND u.disabled_at IS NULL
			  AND (u.role <> 'mentor' OR EXISTS (
			      SELECT 1 FROM mentor_profiles p WHERE p.user_id = u.id
			  ))
			FOR SHARE OF u`,
			item.TargetID,
		).Scan(&ownerID)
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, domain.ErrNotFound
		}
		return ownerID, err
	}

	var mentorID uint
	err := tx.QueryRow(
		ctx,
		`SELECT r.author_id, r.mentor_id
		FROM reviews r
		JOIN users u ON u.id = r.mentor_id
		JOIN mentor_profiles p ON p.user_id = r.mentor_id
		WHERE r.id = $1 AND r.deleted_at IS NULL
		  AND u.disabled_at IS NULL AND u.role = 'mentor'
		FOR SHARE OF r`,
		item.TargetID,
	).Scan(
		&ownerID,
		&mentorID,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, domain.ErrNotFound
	}
	if err != nil {
		return 0, err
	}
	err = domain.CheckReviewReportAccess(item.ReporterID, ownerID, mentorID)
	return ownerID, err
}
