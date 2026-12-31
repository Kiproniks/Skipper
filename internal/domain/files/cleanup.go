package files

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"skipper-backend/internal/domain"

	"github.com/google/uuid"
)

func (s *Service) Expire(ctx context.Context, id uuid.UUID) (*time.Time, error) {
	return s.files.Expire(ctx, id)
}

func (s *Service) Repair(ctx context.Context) error {
	return s.files.Repair(ctx)
}

func (s *Service) Delete(ctx context.Context, id uint, version int64) error {
	file, err := s.files.DeletionFile(ctx, id, version)
	if err != nil || file == nil {
		return err
	}
	ioCtx, cancel := context.WithTimeout(ctx, s.cfg.IOTimeout)
	defer cancel()
	err = s.storage.DeleteFile(ioCtx, file.Bucket, file.ObjectKey)
	if err == nil {
		_, err = s.storage.HeadFile(ioCtx, file.Bucket, file.ObjectKey)
		if errors.Is(err, domain.ErrNotFound) {
			return s.files.CompleteDeletion(ctx, id, version)
		}
		if err == nil {
			err = domain.ErrFileStillExists
		}
	}
	s.recordError(ctx, id, version, err)
	return err
}

func (s *Service) Reconcile(ctx context.Context, id uint, version int64) error {
	file, err := s.files.ReconcileFile(ctx, id, version)
	if err != nil || file == nil {
		return err
	}
	ioCtx, cancel := context.WithTimeout(ctx, s.cfg.IOTimeout)
	defer cancel()
	_, err = s.storage.HeadFile(ioCtx, file.Bucket, file.ObjectKey)
	if err == nil {
		return s.files.RequeueDeletion(ctx, id, version)
	}
	if errors.Is(err, domain.ErrNotFound) {
		return s.files.DeferReconcile(ctx, id, version)
	}
	s.recordError(ctx, id, version, err)
	return err
}

func (s *Service) recordError(ctx context.Context, id uint, version int64, err error) {
	if err == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	recordErr := s.files.RecordError(ctx, id, version, err.Error())
	if recordErr != nil {
		slog.Error("record file processing error", "file_id", id, "error", recordErr)
	}
}
