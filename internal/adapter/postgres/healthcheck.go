package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type HealthChecker struct {
	db *pgxpool.Pool
}

func NewHealthChecker(db *pgxpool.Pool) *HealthChecker {
	return &HealthChecker{db: db}
}

func (checker *HealthChecker) Health(ctx context.Context) error {
	return checker.db.Ping(ctx)
}
