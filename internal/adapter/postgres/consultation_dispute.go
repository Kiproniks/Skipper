package postgres

import (
	"context"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

type consultationDisputeReader interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

func loadConsultationDisputes(ctx context.Context, reader consultationDisputeReader, items []domain.Consultation) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]uint, len(items))
	for i, item := range items {
		ids[i] = item.ID
	}
	rows, err := reader.Query(
		ctx,
		`SELECT `+disputeColumns+` FROM disputes d WHERE d.consultation_id=ANY($1::bigint[])`,
		ids,
	)
	if err != nil {
		return err
	}
	data, err := pgx.CollectRows(rows, pgx.RowToStructByPos[disputeRow])
	if err != nil {
		return err
	}
	byConsultation := make(map[uint]domain.Dispute, len(data))
	for _, row := range data {
		byConsultation[*row.ConsultationID] = disputeToDomain(row)
	}
	for i := range items {
		item, ok := byConsultation[items[i].ID]
		if ok {
			items[i].Dispute = &item
		}
	}
	return nil
}
