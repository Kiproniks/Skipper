package postgres

import (
	"context"
	"fmt"
	"slices"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

func (r *ReportRepository) Update(ctx context.Context, adminID, id uint, update domain.ReportUpdate) (*domain.ReportMutation, error) {
	var result domain.ReportMutation
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		err := lockReportActor(ctx, tx, adminID)
		if err != nil {
			return err
		}
		query := `SELECT ` + reportColumns + ` FROM reports WHERE id = $1 FOR UPDATE`
		item, err := scanReport(tx.QueryRow(ctx, query, id))
		if err != nil {
			return err
		}
		changed, err := domain.CheckReportUpdate(*item, adminID, update)
		if err != nil {
			return err
		}
		if !changed {
			result.Report = *item
			return nil
		}
		if update.Status == domain.ReportInReview {
			query = `UPDATE reports SET status = 'in_review', admin_id = $2
				WHERE id = $1 RETURNING ` + reportColumns
			claimed, err := scanReport(tx.QueryRow(ctx, query, id, adminID))
			if err != nil {
				return err
			}
			result.Report = *claimed
			return nil
		}

		decision := *update.Decision
		err = r.applyDecision(ctx, tx, *item, decision)
		if err != nil {
			return err
		}
		query = `UPDATE reports SET status = 'closed', decision_action = $2, decision_comment = $3,
			decision_fields = $4, decided_at = clock_timestamp()
			WHERE id = $1 RETURNING ` + reportColumns
		closed, err := scanReport(tx.QueryRow(ctx, query, id, decision.Action, decision.Comment, decision.Fields))
		if err != nil {
			return err
		}
		result.Report = *closed
		result.Notifications, err = insertReportNotifications(ctx, tx, *closed)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("update report: %w", classifyPostgresError(err))
	}
	return &result, nil
}

func (r *ReportRepository) applyDecision(ctx context.Context, tx pgx.Tx, item domain.Report, decision domain.ReportDecision) error {
	switch decision.Action {
	case domain.ReportDeleteReview:
		return markReviewDeleted(ctx, tx, item.TargetID)
	case domain.ReportResetProfileFields:
		return r.resetProfileFields(ctx, tx, item.TargetID, decision.Fields)
	default:
		return nil
	}
}

func (r *ReportRepository) resetProfileFields(ctx context.Context, tx pgx.Tx, userID uint, fields []string) error {
	if slices.Contains(fields, "avatar") {
		var avatarKey *string
		var avatarFileID *uint
		err := tx.QueryRow(
			ctx,
			`SELECT avatar_key, avatar_file_id FROM users WHERE id = $1 FOR NO KEY UPDATE`,
			userID,
		).Scan(
			&avatarKey,
			&avatarFileID,
		)
		if err != nil {
			return err
		}
		err = r.files.clearAvatar(ctx, tx, userID, r.avatarBucket, avatarKey, avatarFileID)
		if err != nil {
			return err
		}
	}
	if slices.Contains(fields, "name") {
		_, err := tx.Exec(
			ctx,
			`UPDATE users SET name = $2, last_name = $3 WHERE id = $1`,
			userID,
			"Имя",
			"Фамилия",
		)
		if err != nil {
			return err
		}
	}
	if slices.Contains(fields, "description") {
		tag, err := tx.Exec(
			ctx,
			`UPDATE mentor_profiles SET about = '', updated_at = clock_timestamp() WHERE user_id = $1`,
			userID,
		)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return domain.ProfileDescriptionUnavailable()
		}
	}
	return nil
}
