package postgres

import "skipper-backend/internal/domain"

func storedFileToDomain(row storedFileRow) domain.StoredFile {
	return domain.StoredFile{
		ID:                row.ID,
		UploadID:          row.UploadID,
		OwnerID:           row.OwnerID,
		Purpose:           row.Purpose,
		StorageKind:       row.StorageKind,
		Bucket:            row.Bucket,
		ObjectKey:         row.ObjectKey,
		Filename:          row.Filename,
		ContentType:       row.ContentType,
		SizeBytes:         row.SizeBytes,
		Checksum:          row.Checksum,
		Status:            row.Status,
		StateVersion:      row.StateVersion,
		UploadOrder:       row.UploadOrder,
		ReconcileRequired: row.ReconcileRequired,
		ReconcileAfter:    row.ReconcileAfter}
}
