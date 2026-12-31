package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	FilePending       = "pending"
	FileUploaded      = "uploaded"
	FileActive        = "active"
	FileDeletePending = "delete_pending"
	FileDeleted       = "deleted"
	FilePublic        = "public"
	FilePrivate       = "private"
	FileApplication   = "application_attachment"
	FileChat          = "chat_attachment"
	FileArticle       = "article_attachment"
	FileAvatar        = "avatar"
)

type StoredFile struct {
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

type FileUpload struct {
	ID            uuid.UUID
	OwnerID       uint
	Purpose       string
	ExpectedFiles int
	ExpiresAt     time.Time
	Files         []StoredFile
}

type ApplicationFileChanges struct {
	UploadID  *uuid.UUID
	RemoveIDs []uint
}
