package postgres

import (
	"context"

	"skipper-backend/internal/domain"
	"skipper-backend/internal/domain/dispute"

	"github.com/jackc/pgx/v5"
)

func (r *DisputeRepository) Update(ctx context.Context, userID, id uint, input dispute.UpdateInput) (*domain.DisputeMutation, error) {
	var result domain.DisputeMutation
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		err := lockDisputeActor(ctx, tx, userID)
		if err != nil {
			return err
		}
		item, err := readDispute(ctx, tx, id)
		if err != nil {
			return err
		}
		if item.ConsultationID != nil {
			_, err = lockDisputeConsultation(ctx, tx, *item.ConsultationID)
			if err != nil {
				return err
			}
		}
		err = tx.QueryRow(
			ctx,
			`SELECT id FROM disputes WHERE id=$1 FOR UPDATE`,
			id,
		).Scan(&id)
		if err != nil {
			return err
		}
		item, err = readDispute(ctx, tx, id)
		if err != nil {
			return err
		}
		if input.Action == "claim" {
			err = domain.CheckDisputeClaim(*item, userID)
			if err != nil {
				return err
			}
			if item.AdminID == nil {
				_, err = tx.Exec(
					ctx,
					`UPDATE disputes SET admin_id=$2 WHERE id=$1`,
					id,
					userID,
				)
				if err != nil {
					return err
				}
				result.Changed = true
			}
		} else {
			err = domain.CheckDisputeClose(*item, userID, input.Decision, input.Comment)
			if err != nil {
				return err
			}
			if item.Status != domain.DisputeClosed {
				_, err = tx.Exec(
					ctx,
					`UPDATE disputes SET status='closed',closed_at=clock_timestamp(),decision=$2,decision_comment=$3 WHERE id=$1`,
					id,
					input.Decision,
					input.Comment,
				)
				if err != nil {
					return err
				}
				if item.ConsultationID != nil {
					_, err = tx.Exec(
						ctx,
						`UPDATE consultations SET status='completed',completed_at=COALESCE(completed_at,clock_timestamp()) WHERE id=$1`,
						item.ConsultationID,
					)
					if err != nil {
						return err
					}
				}
				if item.ReviewID != nil && input.Decision != nil && *input.Decision == domain.DisputeUpheld {
					err = markReviewDeleted(ctx, tx, *item.ReviewID)
					if err != nil {
						return err
					}
				}
				result.Changed = true
			}
		}
		updated, err := readDispute(ctx, tx, id)
		if err != nil {
			return err
		}
		result.Dispute = *updated
		return nil
	})
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	return &result, nil
}
