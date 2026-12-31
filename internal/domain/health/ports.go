package health

import (
	"context"
)

type Postgres interface {
	Health(ctx context.Context) error
}
