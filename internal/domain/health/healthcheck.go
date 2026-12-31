package health

import (
	"context"
	"time"
)

func Healthcheck(ctx context.Context, checker Postgres) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	return checker.Health(ctx)
}
