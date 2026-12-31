package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	Host            string
	Port            int
	User            string
	Password        string
	Database        string
	SSLMode         string
	MaxOpenConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

func Open(ctx context.Context, cfg Config) (*pgxpool.Pool, error) {
	connString := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s pool_max_conns=%d pool_max_conn_lifetime=%s pool_max_conn_idle_time=%s",
		cfg.Host,
		cfg.Port,
		cfg.User,
		cfg.Password,
		cfg.Database,
		cfg.SSLMode,
		cfg.MaxOpenConns,
		cfg.ConnMaxLifetime,
		cfg.ConnMaxIdleTime,
	)

	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, err
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, err
	}

	for i := 0; i < 3; i++ {
		err = ctx.Err()
		if err != nil {
			break
		}

		attempCtx, cancel := context.WithTimeout(
			ctx,
			1*time.Second,
		)

		err = pool.Ping(attempCtx)
		cancel()
		if err == nil {
			return pool, nil
		}

		if ctx.Err() != nil {
			err = ctx.Err()
			break
		}

		if i == 2 {
			break
		}

		timer := time.NewTimer(500 * time.Millisecond)
		select {
		case <-timer.C:
		case <-ctx.Done():
			timer.Stop()
			err = ctx.Err()
		}
	}

	pool.Close()
	return nil, fmt.Errorf("ping postgres: %w", err)
}
