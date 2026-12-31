package postgres

import (
	"context"
	"errors"
	"io"
	"net"

	"skipper-backend/internal/domain"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/puddle/v2"
)

func classifyPostgresError(err error) error {
	if errors.Is(err, context.Canceled) {
		return err
	}

	var serverError *pgconn.PgError
	if errors.As(err, &serverError) {
		switch serverError.Code {
		case "08000", "08001", "08003", "08004", "08006", "08007",
			"53300", "57P01", "57P02", "57P03":
			return errors.Join(domain.ErrServiceUnavailable, err)
		}
		return err
	}

	var connectError *pgconn.ConnectError
	var networkError net.Error
	if errors.As(err, &connectError) || errors.As(err, &networkError) ||
		errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, pgconn.ErrConnClosed) || errors.Is(err, puddle.ErrClosedPool) ||
		errors.Is(err, context.DeadlineExceeded) {
		return errors.Join(domain.ErrServiceUnavailable, err)
	}

	return err
}
