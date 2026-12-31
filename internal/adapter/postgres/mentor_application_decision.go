package postgres

import (
	"context"
	"errors"
	"fmt"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

func (r *MentorApplicationRepository) StartReview(ctx context.Context, id uint, reviewerID uint) (*domain.MentorApplication, error) {
	var application *domain.MentorApplication
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		locked, err := lockActiveMentorApplication(ctx, tx, id)
		if err != nil {
			return err
		}

		if locked.Status != domain.MentorApplicationNew && locked.Status != domain.MentorApplicationPending {
			return domain.ErrInvalidState
		}
		if locked.Status == domain.MentorApplicationNew {
			_, err = tx.Exec(
				ctx,
				`UPDATE mentor_applications
				SET status = 'pending', reviewer_id = $2
				WHERE id = $1`,
				id,
				reviewerID,
			)
			if err != nil {
				return fmt.Errorf("assign mentor application reviewer: %w", err)
			}
		}

		application, err = readMentorApplication(ctx, tx, id)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("start mentor application review: %w", classifyPostgresError(err))
	}

	return application, nil
}

func (r *MentorApplicationRepository) Decide(
	ctx context.Context, id uint, decision domain.MentorApplicationStatus, comment *string,
) (*domain.MentorApplication, error) {
	var application *domain.MentorApplication
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if decision == domain.MentorApplicationApproved {
			err := lockMentorApplicationAuthorForApproval(ctx, tx, id)
			if err != nil {
				return err
			}
		}

		locked, err := lockActiveMentorApplication(ctx, tx, id)
		if err != nil {
			return err
		}
		if locked.Status == decision {
			application, err = readMentorApplication(ctx, tx, id)
			return err
		}
		if locked.Status != domain.MentorApplicationPending {
			return domain.ErrInvalidState
		}

		if decision == domain.MentorApplicationApproved {
			err = checkApplicationBirthDate(ctx, tx, locked.UserID, locked.DateOfBirth)
			if err != nil {
				return err
			}
			if locked.IsRepeat {
				approved, err := hasApprovedApplication(ctx, tx, locked.UserID, locked.IndustryID)
				if err != nil {
					return err
				}
				if !approved {
					return domain.ErrInvalidState
				}
			}
		}

		_, err = tx.Exec(
			ctx,
			`UPDATE mentor_applications
			SET status = $2,
			reviewed_at = clock_timestamp(),
			comment = $3
			WHERE id = $1`,
			id,
			decision,
			comment,
		)
		if err != nil {
			return fmt.Errorf("save mentor application decision: %w", err)
		}

		if decision == domain.MentorApplicationApproved {
			err = applyMentorApplicationQualification(ctx, tx, id, locked)
			if err != nil {
				return err
			}
		}

		application, err = readMentorApplication(ctx, tx, id)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("decide mentor application: %w", classifyPostgresError(err))
	}

	return application, nil
}

func lockMentorApplicationAuthorForApproval(ctx context.Context, tx pgx.Tx, id uint) error {
	var authorID uint
	err := tx.QueryRow(
		ctx,
		`SELECT u.id
		FROM mentor_applications a
		JOIN users u ON u.id = a.user_id
		WHERE a.id = $1 AND a.archived_at IS NULL AND u.disabled_at IS NULL
		FOR UPDATE OF u`,
		id,
	).Scan(&authorID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("lock mentor application author: %w", err)
	}

	return nil
}
