package postgres

import (
	"context"
	"time"
)

func (r *UserRepository) RecordLastSeen(ctx context.Context, userID uint, lastSeenAt time.Time) error {
	_, err := r.pool.Exec(
		ctx,
		`UPDATE users
		SET last_seen_at = $2
		WHERE id = $1 AND (last_seen_at IS NULL OR last_seen_at < $2)`,
		userID,
		lastSeenAt,
	)
	return classifyPostgresError(err)
}
