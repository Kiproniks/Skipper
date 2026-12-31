package postgres

import (
	"time"

	"github.com/google/uuid"
)

type storedFileRow struct {
	ID                uint
	UploadID          uuid.UUID
	OwnerID           *uint
	Purpose           string
	StorageKind       string
	Bucket            string
	ObjectKey         string
	Filename          string
	ContentType       string
	SizeBytes         int64
	Checksum          []byte
	Status            string
	StateVersion      int64
	UploadOrder       int
	ReconcileRequired bool
	ReconcileAfter    *time.Time
}
