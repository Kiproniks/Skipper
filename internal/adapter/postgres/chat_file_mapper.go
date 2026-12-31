package postgres

import "skipper-backend/internal/domain"

func chatFileAttachment(file domain.StoredFile) domain.FileAttachment {
	return domain.FileAttachment{
		ID:          file.ID,
		Filename:    file.Filename,
		ContentType: file.ContentType,
		SizeBytes:   file.SizeBytes,
	}
}
