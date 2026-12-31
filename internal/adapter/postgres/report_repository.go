package postgres

import (
	"context"
	"errors"

	"skipper-backend/internal/domain"
	"skipper-backend/internal/domain/report"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const reportColumns = `id, reporter_id, target_type, target_id, target_owner_id, reason, status, admin_id,
	decision_action, decision_comment, decision_fields, decided_at, created_at`

type ReportRepository struct {
	pool         *pgxpool.Pool
	files        *StoredFileRepository
	avatarBucket string
}

func NewReportRepository(pool *pgxpool.Pool, files *StoredFileRepository, avatarBucket string) *ReportRepository {
	return &ReportRepository{
		pool:         pool,
		files:        files,
		avatarBucket: avatarBucket,
	}
}

func (r *ReportRepository) ListOwn(ctx context.Context, userID uint) ([]domain.Report, error) {
	query := `SELECT ` + reportColumns + `
		FROM reports
		WHERE reporter_id = $1
		ORDER BY created_at DESC, id DESC`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	return readReports(rows)
}

func (r *ReportRepository) ListAdmin(ctx context.Context, filter report.AdminFilter) ([]domain.Report, error) {
	query := `SELECT ` + reportColumns + `
		FROM reports
		WHERE ($1::text IS NULL OR status = $1)
		  AND ($2::text IS NULL OR target_type = $2)
		ORDER BY created_at, id`
	rows, err := r.pool.Query(ctx, query, filter.Status, filter.TargetType)
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	return readReports(rows)
}

func (r *ReportRepository) GetOwn(ctx context.Context, userID, id uint) (*domain.Report, error) {
	query := `SELECT ` + reportColumns + ` FROM reports WHERE id = $1 AND reporter_id = $2`
	return scanReport(r.pool.QueryRow(ctx, query, id, userID))
}

func (r *ReportRepository) GetAdmin(ctx context.Context, id uint) (*domain.Report, error) {
	query := `SELECT ` + reportColumns + ` FROM reports WHERE id = $1`
	return scanReport(r.pool.QueryRow(ctx, query, id))
}

func readReports(rows pgx.Rows) ([]domain.Report, error) {
	defer rows.Close()
	items := make([]domain.Report, 0)
	for rows.Next() {
		item, err := scanReport(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	return items, classifyPostgresError(rows.Err())
}

func scanReport(result pgx.Row) (*domain.Report, error) {
	var row reportRow
	err := result.Scan(
		&row.ID,
		&row.ReporterID,
		&row.TargetType,
		&row.TargetID,
		&row.TargetOwnerID,
		&row.Reason,
		&row.Status,
		&row.AdminID,
		&row.DecisionAction,
		&row.DecisionComment,
		&row.DecisionFields,
		&row.DecidedAt,
		&row.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrReportNotFound
	}
	if err != nil {
		return nil, classifyPostgresError(err)
	}
	item := reportToDomain(row)
	return &item, nil
}
