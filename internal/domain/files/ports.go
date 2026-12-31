package files

import (
	"context"
	"io"
	"time"

	"skipper-backend/internal/domain"

	"github.com/google/uuid"
)

type Repository interface {
	Register(context.Context, domain.FileUpload) (*domain.FileUpload, error)
	MarkUploaded(context.Context, uuid.UUID, uint) error
	Abort(context.Context, uuid.UUID) error
	Expire(context.Context, uuid.UUID) (*time.Time, error)
	DownloadFile(context.Context, uint, bool, uint) (*domain.StoredFile, error)
	DeletionFile(context.Context, uint, int64) (*domain.StoredFile, error)
	CompleteDeletion(context.Context, uint, int64) error
	RecordError(context.Context, uint, int64, string) error
	ReconcileFile(context.Context, uint, int64) (*domain.StoredFile, error)
	RequeueDeletion(context.Context, uint, int64) error
	DeferReconcile(context.Context, uint, int64) error
	Repair(context.Context) error
}

type Storage interface {
	PutFile(context.Context, domain.StoredFile, io.ReadSeeker) error
	HeadFile(context.Context, string, string) (*ObjectInfo, error)
	DeleteFile(context.Context, string, string) error
	PresignFile(context.Context, domain.StoredFile, time.Duration) (string, error)
}
